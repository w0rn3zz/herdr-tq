package app

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.asvdev.tech/herdr-tq/internal/store"
)

// Task session: a second click leads to the open tab; "Close agent" closes its workspace and cleans up after
// closed subtasks, leaving agents of active subtasks alone.
func TestTaskSessionReusedAndStopped(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	ctx, a, fx := h.ctx, h.a, h.fx
	fx.dead = map[string]bool{}
	must(a.NewTask(ctx, "X", "PROJ-20", ""))(t)

	first := must(a.StartPlanner(ctx, "PROJ-20"))(t)
	if fx.started[0].Folder != filepath.Join(a.cfg.TasksDir, "PROJ-20") {
		t.Fatalf("the session runs in the task folder: %+v", fx.started[0])
	}
	again := must(a.StartPlanner(ctx, "PROJ-20"))(t)
	if !again.Reused || again.Terminal != first.Terminal || len(fx.started) != 1 {
		t.Fatalf("an open session is reused: %+v %+v", first, again)
	}
	if card := h.card("PROJ-20"); card.SessionTab != first.Terminal || card.SessionSpace != fx.spaceOf[first.Terminal] {
		t.Fatalf("unexpected planner tab %q or space %q", card.SessionTab, card.SessionSpace)
	}

	wt := map[string]string{}
	for _, s := range []string{"a", "b", "c"} {
		wt[s] = h.inDev("PROJ-20", SubSpec{Suffix: s, Route: "image"}).start().Worktree
	}
	fx.manual = map[string][]string{wt["a"]: {"ta"}, wt["b"]: {"tb"}, wt["c"]: {"tc"}}
	must(a.MoveSub(ctx, "PROJ-20", "a", "Done", "done"))(t)
	must(a.MoveSub(ctx, "PROJ-20", "c", "Done", "done"))(t)
	os.WriteFile(filepath.Join(wt["c"], "draft.txt"), []byte("x"), 0o644)

	res := must(a.StopTask(ctx, "PROJ-20"))(t)
	if !slices.Equal(fx.spaces, []string{first.Terminal}) || !slices.Contains(fx.closed, "ta") {
		t.Fatalf("the session workspace and the closed subtask's agent are closed: %v %v", fx.spaces, fx.closed)
	}
	if slices.Contains(fx.closed, "tb") || slices.Contains(fx.closed, "tc") {
		t.Fatalf("the active subtask's agent and the agent with unsaved work stay: %v", fx.closed)
	}
	if !slices.Equal(res.Worktrees, []string{wt["a"]}) || dirExists(wt["a"]) || !dirExists(wt["b"]) || !dirExists(wt["c"]) {
		t.Fatalf("only the clean worktree of the closed subtask is removed: %+v", res)
	}
	if len(res.Kept) != 1 || !strings.HasPrefix(res.Kept[0], "c: ") {
		t.Fatalf("unsaved work is reported: %v", res.Kept)
	}
	if card := h.card("PROJ-20"); card.SessionTab != "" || card.SessionSpace != "" {
		t.Fatalf("closed planner still linked to tab %q or space %q", card.SessionTab, card.SessionSpace)
	}

	current := must(a.StartPlanner(ctx, "PROJ-20"))(t)
	fx.dead[current.Terminal] = true
	next := must(a.StartPlanner(ctx, "PROJ-20"))(t)
	if next.Reused || next.Terminal == current.Terminal {
		t.Fatalf("a closed session is not reused: %+v", next)
	}
	fx.spaceOf[next.Terminal] = "foreign"
	if again := must(a.StartPlanner(ctx, "PROJ-20"))(t); again.Reused || again.Terminal == next.Terminal {
		t.Fatalf("a foreign tab took the terminal address, so it is no longer the task session: %+v", again)
	}
}

func TestPlannerWithoutSavedSpace(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	ctx, a, fx := h.ctx, h.a, h.fx
	const key = "PROJ-20"
	must(a.NewTask(ctx, "X", key, ""))(t)
	id := h.taskID(key)
	first := must(a.StartPlanner(ctx, key))(t)
	// Older Planner versions could fall back to hc run --bg without a Space.
	must0(a.store.Write(ctx, func(tx *store.Tx) error {
		return tx.SetTaskSession(id, first.Terminal, "")
	}))(t)

	checkBlocked := func() {
		t.Helper()
		if got, err := a.StartPlanner(ctx, key); err == nil || len(fx.started) != 1 {
			t.Fatalf("unexpected launch: %+v, err=%v, starts=%d", got, err, len(fx.started))
		}
		must0(a.store.Read(ctx, func(tx *store.Tx) error {
			task, err := tx.TaskByID(id)
			if err == nil && (task.SessionTerminal != first.Terminal || task.SessionSpace != "") {
				t.Errorf("session changed: %q, %q", task.SessionTerminal, task.SessionSpace)
			}
			return err
		}))(t)
	}
	checkBlocked()
	fx.spaceOf[first.Terminal] = ""
	checkBlocked()
	delete(fx.spaceOf, first.Terminal)
	checkBlocked()

	fx.spaceOf[first.Terminal] = ""
	fx.dead = map[string]bool{first.Terminal: true}
	next := must(a.StartPlanner(ctx, key))(t)
	if next.Reused || next.Terminal == first.Terminal || len(fx.started) != 2 {
		t.Fatalf("expected a new session after exit: %+v", next)
	}
}

// The session gets the profile's session_dirs and subtask clones outside them; session_dirs and --trust clones are trusted.
func TestSessionDirs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newApp(t)
	root := t.TempDir()
	inside, outside, trustedRepo := filepath.Join(root, "code", "svc"), filepath.Join(root, "other"), filepath.Join(root, "trusted")
	p := a.cfg.Profiles["work"]
	p.SessionDirs = []string{filepath.Join(root, "code")}
	a.cfg.Profiles["work"] = p
	must(a.NewTask(ctx, "X", "PROJ-21", "work"))(t)
	v := must(a.Show(ctx, "PROJ-21"))(t)
	a.store.Write(ctx, func(tx *store.Tx) error { return tx.TrustRepo(trustedRepo) })
	subs := []SubView{{Repo: inside}, {Repo: outside}, {Repo: trustedRepo}, {Repo: outside}}
	dirs, trusted := a.sessionDirs(ctx, v.Profile, subs)
	if !slices.Equal(dirs, []string{filepath.Join(root, "code"), outside, trustedRepo}) {
		t.Fatalf("session dirs: %v", dirs)
	}
	if !slices.Equal(trusted, []string{filepath.Join(root, "code"), trustedRepo}) {
		t.Fatalf("trusted: %v", trusted)
	}
}
