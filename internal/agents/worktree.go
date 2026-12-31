package agents

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.asvdev.tech/herdr-tq/internal/i18n"
	"go.asvdev.tech/herdr-tq/internal/xexec"
)

// Worktree prepares <dir>/<repo>/<branch> from a fresh default branch. An existing one is left as is:
// the agent may have left work there.
func Worktree(ctx context.Context, repo, dir, branch string) (string, error) {
	return GitCLI{}.WorktreeAt(ctx, repo, LegacyPath(dir, repo, branch), branch)
}

func LegacyPath(dir, repo, branch string) string {
	return filepath.Join(dir, filepath.Base(repo), strings.ReplaceAll(branch, "/", "-"))
}

func (GitCLI) WorktreeAt(ctx context.Context, repo, path, branch string) (string, error) {
	repo = strings.TrimRight(repo, "/")
	if _, err := os.Stat(filepath.Join(repo, ".git")); err != nil {
		return "", i18n.Errorf("%s is not a git repository", repo)
	}

	if _, err := os.Lstat(path); err == nil {
		common, err := xexec.Git(ctx, path, "rev-parse", "--path-format=absolute", "--git-common-dir")
		if err != nil {
			return "", err
		}
		if !samePath(common, filepath.Join(repo, ".git")) {
			return "", i18n.Errorf("%s is taken by a worktree of another repository: %s", path, filepath.Dir(common))
		}
		top, err := xexec.Git(ctx, path, "rev-parse", "--show-toplevel")
		if err != nil {
			return "", err
		}
		current, err := xexec.Git(ctx, path, "branch", "--show-current")
		if err != nil {
			return "", err
		}
		if !samePath(top, path) || current != branch || samePath(repo, path) {
			return "", i18n.Errorf("expected a worktree on branch %s at %s", branch, path)
		}
		return path, nil
	} else if !os.IsNotExist(err) {
		return "", err
	}
	remotes, err := xexec.Git(ctx, repo, "remote")
	if err != nil {
		return "", err
	}
	base := "HEAD"
	if slices.Contains(strings.Split(remotes, "\n"), "origin") {
		base, err = xexec.Git(ctx, repo, "symbolic-ref", "--short", "refs/remotes/origin/HEAD")
		if err != nil {
			base = "origin/master"
		}
		if _, err = xexec.Git(ctx, repo, "fetch", "--quiet", "origin", strings.TrimPrefix(base, "origin/")); err != nil {
			return "", err
		}
	} else if _, err = xexec.Git(ctx, repo, "rev-parse", "--verify", "HEAD"); err != nil {
		return "", i18n.Errorf("create the first commit in %s before starting a worktree", repo)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	args := []string{"worktree", "add", "--quiet", path}
	if _, err := xexec.Git(ctx, repo, "rev-parse", "--verify", "--quiet", "refs/heads/"+branch); err == nil {
		args = append(args, branch)
	} else if _, err := xexec.Git(ctx, repo, "rev-parse", "--verify", "--quiet", "refs/remotes/origin/"+branch); err == nil {
		args = append(args, "-b", branch, "origin/"+branch)
	} else {
		args = append(args, "-b", branch, base)
	}
	if _, err := xexec.Git(ctx, repo, args...); err != nil {
		return "", err
	}
	return path, nil
}

// completedBranch is empty unless the subtask reached Done.
func Unsaved(ctx context.Context, path, completedBranch string) (string, error) {
	var left []string
	status, err := xexec.Git(ctx, path, "status", "--porcelain", "--untracked-files=normal")
	if err != nil {
		return "", err
	}
	if status != "" {
		left = append(left, i18n.T("uncommitted files: %d", len(strings.Split(status, "\n"))))
	}
	remotes, err := xexec.Git(ctx, path, "remote")
	if err != nil {
		return "", err
	}
	if remotes == "" {
		if completedBranch == "" {
			return i18n.T("local commits require a completed subtask with a known branch"), nil
		}
		branch, err := xexec.Git(ctx, path, "branch", "--show-current")
		if err != nil {
			return "", err
		}
		if branch != completedBranch {
			return i18n.T("expected a worktree on branch %s at %s", completedBranch, path), nil
		}
		if _, err := xexec.Git(ctx, path, "rev-parse", "--verify", "refs/heads/"+completedBranch+"^{commit}"); err != nil {
			return "", err
		}
		return strings.Join(left, ", "), nil
	}
	commits, err := xexec.Git(ctx, path, "log", "--oneline", "HEAD", "--not", "--remotes")
	if err != nil {
		return "", err
	}
	if commits != "" {
		left = append(left, i18n.T("unpushed commits: %d", len(strings.Split(commits, "\n"))))
	}
	return strings.Join(left, ", "), nil
}

// RemoveWorktree keeps the branch, so the worktree can be recreated from it.
func RemoveWorktree(ctx context.Context, repo, path string) error {
	_, err := xexec.Git(ctx, repo, "worktree", "remove", path)
	return err
}

func samePath(a, b string) bool {
	ra, errA := filepath.EvalSymlinks(a)
	rb, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && ra == rb
}

// Pushed checks that sha (empty — a clean HEAD) of worktree path reached origin's default branch;
// an error means it did not.
func Pushed(ctx context.Context, path, sha string) (repo, commit, branch string, err error) {
	if sha == "" {
		if status, err := xexec.Git(ctx, path, "status", "--porcelain", "--untracked-files=no"); err != nil || status != "" {
			return "", "", "", cmpErr(err, i18n.Errorf("%s has uncommitted changes — commit and push", path))
		}
		sha = "HEAD"
	}
	if repo, err = xexec.Git(ctx, path, "remote", "get-url", "origin"); err != nil {
		return "", "", "", err
	}
	base, err := xexec.Git(ctx, path, "symbolic-ref", "--short", "refs/remotes/origin/HEAD")
	if err != nil {
		base = "origin/master"
	}
	branch = strings.TrimPrefix(base, "origin/")
	if _, err := xexec.Git(ctx, path, "fetch", "--quiet", "origin", branch); err != nil {
		return "", "", "", err
	}
	if commit, err = xexec.Git(ctx, path, "rev-parse", "--verify", sha+"^{commit}"); err != nil {
		return "", "", "", i18n.Errorf("commit %s is not in %s", sha, path)
	}
	if _, err := xexec.Git(ctx, path, "merge-base", "--is-ancestor", commit, "FETCH_HEAD"); err != nil {
		return "", "", "", i18n.Errorf("commit %s from %s is not in origin/%s — push it: git push origin %s:%s", commit[:9], path, branch, sha, branch)
	}
	return repo, commit, branch, nil
}

func cmpErr(err, fallback error) error {
	if err != nil {
		return err
	}
	return fallback
}

// Git — git operations on the subtask's clone and worktrees; the app depends on this, not on the git binary.
type Git interface {
	WorktreeAt(ctx context.Context, repo, path, branch string) (string, error)
	Unsaved(ctx context.Context, path, completedBranch string) (string, error)
	RemoveWorktree(ctx context.Context, repo, path string) error
	Pushed(ctx context.Context, path, sha string) (repo, commit, branch string, err error)
}

// GitCLI is Git through the git binary.
type GitCLI struct{}

func (GitCLI) Unsaved(ctx context.Context, path, completedBranch string) (string, error) {
	return Unsaved(ctx, path, completedBranch)
}
func (GitCLI) RemoveWorktree(ctx context.Context, repo, path string) error {
	return RemoveWorktree(ctx, repo, path)
}
func (GitCLI) Pushed(ctx context.Context, path, sha string) (string, string, string, error) {
	return Pushed(ctx, path, sha)
}
