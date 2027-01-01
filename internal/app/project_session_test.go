package app

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestProjectSessionIsolation(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	a, ctx, fx := h.a, h.ctx, h.fx
	dir := must(filepath.EvalSymlinks(t.TempDir()))(t)
	must(a.EditProject(ctx, "new", "", "Alpha", &dir, nil))(t)
	must(a.ChangeProject(ctx, "new", "", "Beta"))(t)
	must(a.NewProjectTask(ctx, "Plan", "PROJ-9", "", "alpha", ""))(t)
	fx.manual = map[string][]string{dir: {"manual"}}
	must(a.Board(ctx, false))(t)
	if len(fx.started) != 0 {
		t.Fatal("board started a session")
	}
	planner := must(a.StartPlanner(ctx, "PROJ-9"))(t)
	alpha := must(a.StartProjectSession(ctx, "alpha"))(t)
	beta := must(a.StartProjectSession(ctx, "beta"))(t)
	if alpha.Terminal == planner.Terminal || alpha.Space == beta.Space || alpha.Reused || beta.Reused || len(fx.started) != 3 {
		t.Fatalf("unexpected sessions: %+v %+v %+v", planner, alpha, beta)
	}
	if s := fx.started[1]; s.Folder != dir || !s.RequireSpace || !slices.Contains(s.Argv, "claude") {
		t.Fatalf("unexpected project launch: %+v", s)
	}
	if s := fx.started[2]; s.Folder != filepath.Join(a.cfg.TasksDir, "projects", "beta") || !dirExists(s.Folder) {
		t.Fatalf("unexpected fallback: %+v", s)
	}
	checkBrief := func(brief, key, other string) {
		t.Helper()
		if !strings.Contains(brief, "("+key+")") || !strings.Contains(brief, "references/orchestrator.md") ||
			!strings.Contains(brief, "without chat history") || !strings.Contains(brief, "saved decisions") ||
			!strings.Contains(brief, "Flag gaps") || !strings.Contains(brief, "do not start") ||
			strings.Contains(brief, other) || strings.Contains(brief, "PROJ-9") {
			t.Fatalf("unexpected %s brief: %s", key, brief)
		}
	}
	checkBrief(fx.started[1].Task, "alpha", "beta")
	checkBrief(fx.started[2].Task, "beta", "alpha")
	if again := must(a.StartProjectSession(ctx, "Alpha"))(t); !again.Reused || again.Terminal != alpha.Terminal || len(fx.started) != 3 || len(fx.sent) != 0 {
		t.Fatal("reopening the project should focus the live session without another brief")
	}
	board := must(a.Board(ctx, false))(t)
	if board.Projects[0].SessionTab != alpha.Terminal || board.Projects[1].SessionSpace != beta.Space || board.Tasks[0].SessionTab != planner.Terminal {
		t.Fatalf("incorrect bindings: %+v", board.Projects)
	}
	fx.spaceOf[alpha.Terminal] = "foreign"
	if p := must(a.Board(ctx, false))(t).Projects[0]; p.SessionTab != "" {
		t.Fatalf("foreign tab: %+v", p)
	}
	if next := must(a.StartProjectSession(ctx, "alpha"))(t); next.Reused || next.Space == alpha.Space {
		t.Fatalf("foreign session reused: %+v", next)
	}
	fx.dead = map[string]bool{beta.Terminal: true}
	if next := must(a.StartProjectSession(ctx, "beta"))(t); next.Reused || next.Space == beta.Space {
		t.Fatalf("dead session reused: %+v", next)
	}
	if again := must(a.StartPlanner(ctx, "PROJ-9"))(t); !again.Reused || again.Terminal != planner.Terminal || len(fx.closed)+len(fx.spaces)+len(fx.sent) != 0 {
		t.Fatal("other sessions disturbed")
	}
}

func TestConcurrentProjectSession(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	must(h.a.ChangeProject(h.ctx, "new", "", "My Project"))(t)
	type result struct {
		session ProjectSession
		err     error
	}
	results := make(chan result, 8)
	for i := range cap(results) {
		go func() {
			s, err := h.a.StartProjectSession(h.ctx, []string{"my-project", "My Project"}[i%2])
			results <- result{s, err}
		}()
	}
	fresh := 0
	for range cap(results) {
		r := <-results
		if r.err != nil || r.session.Terminal != "t1" || r.session.Space != "space-1" {
			t.Errorf("unexpected launch: %+v", r)
		}
		if !r.session.Reused {
			fresh++
		}
	}
	if fresh != 1 || len(h.fx.started) != 1 {
		t.Fatalf("fresh=%d launches=%d", fresh, len(h.fx.started))
	}
}
