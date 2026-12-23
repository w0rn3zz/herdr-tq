package cli

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"go.asvdev.tech/herdr-tq/internal/app"
	"go.asvdev.tech/herdr-tq/internal/store"
)

func repoRoot(ctx context.Context, path string) (string, error) {
	out, err := exec.CommandContext(ctx, "git", "-C", path, "rev-parse", "--path-format=absolute", "--show-toplevel", "--git-common-dir").Output()
	if err != nil {
		return "", usageErr("not a Git working tree: %s", path)
	}
	root, common, _ := strings.Cut(strings.TrimSuffix(string(out), "\n"), "\n")
	if filepath.Base(common) == ".git" {
		root = filepath.Dir(common)
	}
	return filepath.EvalSymlinks(root)
}

func (r *runner) inferProject(ctx context.Context) (string, error) {
	ps, err := r.app.Projects(ctx)
	if err != nil {
		return "", err
	}
	if !slices.ContainsFunc(ps, func(p store.Project) bool { return !p.Archived && len(p.Repos) > 0 }) {
		return "", nil
	}
	root, err := repoRoot(ctx, ".")
	if err != nil {
		return "", nil
	}
	for _, p := range ps {
		if !p.Archived && slices.Contains(p.Repos, root) {
			return p.Key, nil
		}
	}
	return "", nil
}

func (r *runner) project(ctx context.Context, cmd command, args []string, all, none bool) error {
	op := strings.TrimPrefix(cmd.name, "project ")
	invalid := func() error { return usageErr("usage: %s", cmd.usage()) }
	if op == "move" {
		if none && len(args) == 1 {
			return r.task(r.app.MoveProject(ctx, args[0], ""))
		}
		if none || len(args) != 2 {
			return invalid()
		}
		return r.task(r.app.MoveProject(ctx, args[0], args[1]))
	}
	var ps []store.Project
	var p store.Project
	var err error
	switch op {
	case "list", "show":
		if len(args) != cmd.min {
			return invalid()
		}
		ps, err = r.app.Projects(ctx)
		if err != nil {
			return err
		}
		if op == "show" {
			p, err = app.ProjectByKey(ps, args[0])
		} else if !all {
			ps = slices.DeleteFunc(ps, func(p store.Project) bool { return p.Archived })
		}
	case "new":
		p, err = r.app.ChangeProject(ctx, op, "", strings.Join(args, " "))
	case "rename", "color":
		p, err = r.app.ChangeProject(ctx, op, args[0], strings.Join(args[1:], " "))
	case "archive", "restore":
		if len(args) != 1 {
			return invalid()
		}
		p, err = r.app.ChangeProject(ctx, op, args[0], "")
	case "repo":
		if len(args) != 3 || (args[0] != "add" && args[0] != "remove") {
			return invalid()
		}
		path, e := repoRoot(ctx, args[2])
		if e != nil && args[0] == "remove" {
			path, e = filepath.Abs(args[2])
		}
		if e != nil {
			return e
		}
		p, err = r.app.ChangeProject(ctx, args[0], args[1], path)
	}
	if err != nil {
		return err
	}
	if r.json {
		if op == "list" {
			r.print(ps)
		} else {
			r.print(p)
		}
		return nil
	}
	if op != "list" {
		ps = []store.Project{p}
	}
	for _, item := range ps {
		fmt.Fprintf(r.out, "%s  %s", item.Key, item.Name)
		if item.Archived {
			fmt.Fprint(r.out, "  [×]")
		}
		fmt.Fprintln(r.out)
		for _, repo := range item.Repos {
			fmt.Fprintln(r.out, "  "+repo)
		}
	}
	return nil
}
