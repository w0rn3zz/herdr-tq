package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"go.asvdev.tech/herdr-tq/internal/app"
	"go.asvdev.tech/herdr-tq/internal/config"
)

func (r *runner) projectAction(ctx context.Context, op string, args []string, edit bool) error {
	if len(args) > 1 {
		return usageErr("expected at most one project or folder")
	}
	key := ""
	if len(args) == 1 {
		key = args[0]
	} else {
		var err error
		key, err = r.inferProject(ctx)
		if err != nil {
			return err
		}
	}
	if key == "" {
		return usageErr("No project")
	}
	if op == "project detach" {
		p, err := r.app.ChangeProject(ctx, "detach", key, "")
		if err != nil {
			return err
		}
		if r.json {
			r.print(p)
		} else {
			fmt.Fprintln(r.out, p.Key, p.Name)
		}
		return nil
	}
	ps, err := r.app.Projects(ctx)
	if err != nil {
		return err
	}
	p, err := app.ProjectByKey(ps, key)
	if err != nil {
		return err
	}
	if p.Path == "" {
		return usageErr("project %q has no folder", p.Key)
	}
	dir, err := canonicalFolder(p.Path)
	if err != nil {
		return err
	}
	if dir != p.Path {
		return usageErr("project folder changed: %s", p.Path)
	}
	if op == "project open" {
		return r.openProject(dir, "")
	}
	files, err := app.ProjectContext(dir)
	if err != nil {
		return err
	}
	if edit {
		if len(files) == 0 {
			return usageErr("no AGENTS.md or CLAUDE.md in the project root")
		}
		return r.openProject(dir, files[0].Path)
	}
	if r.json {
		r.print(files)
	} else {
		for _, f := range files {
			fmt.Fprintln(r.out, f.Path)
		}
	}
	return nil
}

func (r *runner) openProject(dir, file string) error {
	opened, err := r.app.OpenFile(dir, file)
	if err == nil && r.json {
		r.print(opened)
	}
	return err
}

func (r *runner) initProject(ctx context.Context, args []string, name, template string, prefix *string) error {
	if len(args) > 1 {
		return usageErr("expected at most one project or folder")
	}
	dir := "."
	if len(args) == 1 {
		dir = config.Expand(args[0])
	}
	seed, defaults, err := r.projectSeed(template)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	dir, err = canonicalFolder(dir)
	if err != nil {
		return err
	}
	if err = checkProjectRoot(ctx, dir); err != nil {
		return err
	}
	p, err := r.app.InitProject(ctx, name, dir, prefix, defaults, func() error {
		if template == "fullstack" {
			if err := initEmptyRepo(ctx, dir); err != nil {
				return err
			}
		}
		return installSeed(dir, seed)
	})
	if err != nil {
		return err
	}
	ps, err := r.app.Projects(ctx)
	if err != nil {
		return err
	}
	return r.projectDetails(ctx, p, ps, false)
}

func checkProjectRoot(ctx context.Context, dir string) error {
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--path-format=absolute", "--git-dir", "--git-common-dir").Output()
	if err != nil {
		return ctx.Err()
	}
	gitDir, common, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	if gitDir != common {
		return usageErr("initialize the original project outside the linked worktree: %s", dir)
	}
	return nil
}

func initEmptyRepo(ctx context.Context, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		return err
	}
	if _, err := repoRoot(ctx, dir); err == nil {
		return nil
	}
	return exec.CommandContext(ctx, "git", "-C", dir, "init", "-q").Run()
}
