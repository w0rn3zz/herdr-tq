package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func localFinish(t *testing.T) (*subH, string, string, string) {
	t.Helper()
	h := newHarness(t)
	repo := h.repo()
	git(t, repo, "remote", "remove", "origin")
	s := h.inDev("PROJ-32", SubSpec{Route: "image", Repo: repo})
	wt := s.start().Worktree
	must0(os.WriteFile(filepath.Join(wt, "result"), []byte("saved"), 0o644))(t)
	git(t, wt, "add", "result")
	git(t, wt, "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "result")
	return s, repo, wt, git(t, wt, "rev-parse", "HEAD")
}

func TestLocalFinish(t *testing.T) {
	for _, scope := range []string{"agent", "task"} {
		t.Run(scope, func(t *testing.T) {
			t.Parallel()
			s, repo, wt, sha := localFinish(t)
			s.move("Done", "done")
			var removed []string
			if scope == "task" {
				removed = must(s.h.a.StopTask(s.h.ctx, s.key))(t).Worktrees
			} else {
				removed = s.stop().Worktrees
			}
			if !slices.Equal(removed, []string{wt}) || dirExists(wt) || len(s.view().Worktrees) != 0 {
				t.Fatalf("worktree not cleaned up: %v", removed)
			}
			if got := git(t, repo, "rev-parse", "--verify", "refs/heads/PROJ-32-a^{commit}"); got != sha {
				t.Fatalf("branch points to %s, want %s", got, sha)
			}
		})
	}
}

func TestLocalFinishProtection(t *testing.T) {
	for _, scenario := range []string{"modified", "new", "detached", "wrong branch", "other remote", "cancelled", "git error"} {
		t.Run(scenario, func(t *testing.T) {
			t.Parallel()
			s, _, wt, _ := localFinish(t)
			h := s.h
			if scenario == "cancelled" {
				must(h.a.CancelSub(h.ctx, s.key, s.suffix, "cancel"))(t)
			} else {
				s.move("Done", "done")
			}
			switch scenario {
			case "modified":
				must0(os.WriteFile(filepath.Join(wt, "result"), []byte("changed"), 0o644))(t)
			case "new":
				git(t, wt, "config", "status.showUntrackedFiles", "no")
				must0(os.WriteFile(filepath.Join(wt, "new"), []byte("draft"), 0o644))(t)
			case "detached":
				git(t, wt, "checkout", "--detach")
			case "wrong branch":
				git(t, wt, "checkout", "-b", "other")
			case "other remote":
				git(t, wt, "remote", "add", "backup", "https://example.com/repo.git")
			case "git error":
				must0(os.WriteFile(filepath.Join(wt, ".git"), []byte("invalid"), 0o644))(t)
			}
			_, err := h.a.StopAgents(h.ctx, s.key, s.suffix)
			if err == nil || !dirExists(wt) || len(h.fx.closed) != 0 || !slices.Contains(s.view().Worktrees, wt) {
				t.Fatalf("expected refusal before closing tab or removing worktree: %v %v", err, h.fx.closed)
			}
			if scenario == "other remote" && !strings.Contains(err.Error(), "unpushed commits") {
				t.Fatalf("lost remote protection: %v", err)
			}
		})
	}
}
