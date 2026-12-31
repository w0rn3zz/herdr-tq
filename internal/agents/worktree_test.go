package agents

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func sh(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v: %v\n%s", args, err, out)
	}
}

func TestWorktree(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	origin := filepath.Join(root, "origin")
	sh(t, root, "git", "init", "-q", "-b", "master", origin)
	sh(t, origin, "git", "commit", "-q", "--allow-empty", "-m", "init")
	repo := filepath.Join(root, "backend")
	sh(t, root, "git", "clone", "-q", origin, repo)

	dir := filepath.Join(root, "worktrees")
	path, err := Worktree(ctx, repo, dir, "PROJ-1-a")
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(dir, "backend", "PROJ-1-a") {
		t.Fatalf("path: %s", path)
	}
	out, _ := exec.Command("git", "-C", path, "branch", "--show-current").Output()
	if string(out) != "PROJ-1-a\n" {
		t.Fatalf("branch: %q", out)
	}
	if again, err := Worktree(ctx, repo, dir, "PROJ-1-a"); err != nil || again != path {
		t.Fatalf("a repeat must return the same worktree: %s %v", again, err)
	}
	if _, err := Worktree(ctx, root, dir, "x"); err == nil {
		t.Error("a non-git dir must give an error")
	}
}

func TestLocalWorktree(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	repo := filepath.Join(dir, "local")
	sh(t, dir, "git", "init", "-q", repo)
	sh(t, repo, "git", "commit", "-q", "--allow-empty", "-m", "init")
	root := filepath.Join(dir, "trees")
	path, err := Worktree(ctx, repo, root, "local-task")
	if err != nil {
		t.Fatal(err)
	}
	sh(t, path, "git", "switch", "-q", "-c", "other")
	if _, err = Worktree(ctx, repo, root, "local-task"); err == nil {
		t.Fatal("reused the wrong branch")
	}
}

func TestUnsavedRemoteError(t *testing.T) {
	dir := t.TempDir()
	sh(t, dir, "git", "init", "-q", "-b", "task")
	sh(t, dir, "git", "commit", "-q", "--allow-empty", "-m", "init")
	bin := t.TempDir()
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("REAL_GIT", realGit)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	script := "#!/bin/sh\nif [ \"$1\" = remote ]; then exit 128; fi\nexec \"$REAL_GIT\" \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Unsaved(t.Context(), dir, "task"); err == nil {
		t.Fatal("git remote failed with empty output")
	}
}
