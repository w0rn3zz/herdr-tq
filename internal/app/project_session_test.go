package app

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.asvdev.tech/herdr-tq/internal/model"
	"go.asvdev.tech/herdr-tq/internal/store"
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
	if _, err := a.StartProjectSession(ctx, "alpha"); err == nil || len(fx.started) != 3 {
		t.Fatal("started or reused a foreign session")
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
	check := func(terminal, space string, launches int) {
		t.Helper()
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
			if r.err != nil || r.session.Terminal != terminal || r.session.Space != space {
				t.Errorf("unexpected launch: %+v", r)
			}
			if !r.session.Reused {
				fresh++
			}
		}
		if fresh != 1 || len(h.fx.started) != launches {
			t.Fatalf("fresh=%d launches=%d", fresh, len(h.fx.started))
		}
	}
	check("t1", "space-1", 1)
	h.fx.dead = map[string]bool{"t1": true}
	check("t2", "space-2", 2)
	if !slices.Contains(h.fx.started[1].Argv, "--resume") {
		t.Fatal("did not resume")
	}
}

func TestOrchestratorRecovery(t *testing.T) {
	for _, kind := range []string{"claude", "codex"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			h := newHarness(t)
			a, ctx, fx := h.a, h.ctx, h.fx
			profile := a.cfg.Profiles[a.cfg.DefaultProfile]
			profile.Agent = model.AgentRef{Name: kind}
			a.cfg.Profiles[a.cfg.DefaultProfile] = profile
			must(a.ChangeProject(ctx, "new", "", "Demo"))(t)
			first := must(a.StartProjectSession(ctx, "demo"))(t)
			project := func() store.Project { return must(a.Projects(ctx))(t)[0] }
			p := project()
			if p.SessionAgent != kind || p.SessionFolder != fx.started[0].Folder {
				t.Fatalf("binding: %+v", p)
			}
			id := p.SessionID
			if kind == "codex" {
				id = newSessionID()
				if p.SessionID != "" || p.SessionNonce == "" || !strings.Contains(fx.started[0].Task, "session demo bind "+p.SessionNonce) {
					t.Fatal("no thread registration")
				}
				for _, args := range [][2]string{{"wrong", id}, {p.SessionNonce, "--last"}} {
					if a.BindProjectSession(ctx, "demo", args[0], args[1]) == nil {
						t.Fatal("invalid binding accepted")
					}
				}
				if err := a.BindProjectSession(ctx, "demo", p.SessionNonce, id); err != nil {
					t.Fatal(err)
				}
				if a.BindProjectSession(ctx, "demo", p.SessionNonce, newSessionID()) == nil {
					t.Fatal("replayed registration")
				}
			} else if !slices.Contains(fx.started[0].Argv, id) || !sessionUUID.MatchString(id) {
				t.Fatal("wrong Claude id")
			}
			fx.dead = map[string]bool{first.Terminal: true}
			restarted := New(a.cfg, a.store, "me")
			restarted.Runtime, restarted.trustFolder = a.Runtime, a.trustFolder
			second := must(restarted.StartProjectSession(ctx, "demo"))(t)
			flag := "resume"
			if kind == "claude" {
				flag = "--resume"
			}
			spec := fx.started[1]
			pos := slices.Index(spec.Argv, flag)
			if pos < 0 || spec.Argv[pos+1] != id || slices.Contains(spec.Argv, "--last") || !strings.Contains(spec.Task, "saved decisions") || project().SessionID != id {
				t.Fatalf("wrong resume: %+v", spec)
			}
			fx.dead[second.Terminal] = true
			fx.missingHistory = true
			next := must(a.StartProjectSession(ctx, "demo"))(t)
			if len(fx.started) != 4 || slices.Contains(fx.started[3].Argv, flag) || project().SessionID == id || !strings.Contains(fx.started[3].Task, "history is unavailable") {
				t.Fatalf("fallback: %+v", fx.started)
			}
			if again := must(a.StartProjectSession(ctx, "demo"))(t); !again.Reused || again.Terminal != next.Terminal || len(fx.started) != 4 {
				t.Fatal("duplicate fallback")
			}
		})
	}
}

func TestOrchestratorCompatibility(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	a, ctx, fx := h.a, h.ctx, h.fx
	must(a.ChangeProject(ctx, "new", "", "Demo"))(t)
	first := must(a.StartProjectSession(ctx, "demo"))(t)
	fx.dead = map[string]bool{first.Terminal: true}
	dir := must(filepath.EvalSymlinks(t.TempDir()))(t)
	must(a.EditProject(ctx, "path", "demo", "", &dir, nil))(t)
	second := must(a.StartProjectSession(ctx, "demo"))(t)
	if fx.started[1].Folder != dir || slices.Contains(fx.started[1].Argv, "--resume") {
		t.Fatal("resumed across folders")
	}
	fx.dead[second.Terminal] = true
	fx.resumeErr = errors.New("offline")
	if _, err := a.StartProjectSession(ctx, "demo"); !errors.Is(err, fx.resumeErr) || len(fx.started) != 3 {
		t.Fatal("fallback during outage")
	}
	if _, err := a.StartProjectSession(ctx, "demo"); !errors.Is(err, fx.resumeErr) || len(fx.started) != 3 {
		t.Fatal("accepted an unverified resume")
	}
	fx.resumeErr = nil
	if again := must(a.StartProjectSession(ctx, "demo"))(t); !again.Reused || len(fx.started) != 3 {
		t.Fatal("lost the launched terminal")
	}
	if must(a.Projects(ctx))(t)[0].SessionVerifying {
		t.Fatal("confirmation was not persisted")
	}
	fx.dead["t3"] = true
	profile := a.cfg.Profiles[a.cfg.DefaultProfile]
	profile.Agent = model.AgentRef{Name: "codex"}
	a.cfg.Profiles[a.cfg.DefaultProfile] = profile
	must(a.StartProjectSession(ctx, "demo"))(t)
	if slices.Contains(fx.started[3].Argv, "resume") || !strings.Contains(fx.started[3].Task, "history is unavailable") {
		t.Fatal("resumed across agents")
	}
}

func TestProjectSessionRejectsImplicitResume(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	must(h.a.ChangeProject(h.ctx, "new", "", "Demo"))(t)
	profile := h.a.cfg.Profiles[h.a.cfg.DefaultProfile]
	for _, argv := range [][]string{{"codex", "resume", "--last"}, {"claude", "--continue"}} {
		profile.Agent = model.AgentRef{Argv: argv}
		h.a.cfg.Profiles[h.a.cfg.DefaultProfile] = profile
		if _, err := h.a.StartProjectSession(h.ctx, "demo"); err == nil || len(h.fx.started) != 0 {
			t.Fatal("accepted implicit resume")
		}
	}
}
