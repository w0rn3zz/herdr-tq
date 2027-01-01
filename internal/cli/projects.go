package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.asvdev.tech/herdr-tq/internal/app"
	"go.asvdev.tech/herdr-tq/internal/i18n"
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
	return currentProject(ctx, ps)
}

func (r *runner) project(ctx context.Context, cmd command, args []string, all, none bool, folder string, clear bool, prefix *string) error {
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
	if op == "prefix" {
		switch {
		case clear && len(args) == 1:
			prefix = new(string)
		case !clear && len(args) == 2 && args[1] != "":
			prefix = &args[1]
		default:
			return invalid()
		}
	}
	var path *string
	if op == "path" {
		if clear && len(args) == 1 {
			path = &folder
		} else if !clear && len(args) == 2 && args[1] != "" {
			folder = args[1]
		} else {
			return invalid()
		}
	}
	if clear && folder != "" {
		return invalid()
	}
	if clear && op != "prefix" {
		path = &folder
	}
	if folder != "" {
		resolved, err := canonicalFolder(folder)
		if err != nil {
			return err
		}
		if err := checkProjectRoot(ctx, resolved); err != nil {
			return err
		}
		path = &resolved
	}
	var ps []store.Project
	var p store.Project
	var err error
	switch op {
	case "decision":
		var decisions []store.ProjectDecision
		switch {
		case args[0] == "add" && len(args) == 3:
			d, err := r.app.AddProjectDecision(ctx, args[1], args[2])
			if err != nil {
				return err
			}
			if r.json {
				r.print(d)
				return nil
			}
			decisions = []store.ProjectDecision{d}
		case args[0] == "list" && len(args) == 2:
			decisions, err = r.app.ProjectDecisions(ctx, args[1])
			if err != nil {
				return err
			}
			if r.json {
				r.print(decisions)
				return nil
			}
		default:
			return invalid()
		}
		if len(decisions) == 0 {
			fmt.Fprintln(r.out, i18n.T("No saved decisions"))
		}
		for _, d := range decisions {
			fmt.Fprintln(r.out, d.CreatedAt.Format(time.RFC3339), d.Text)
		}
		return nil
	case "session":
		if len(args) == 3 && args[1] == "bind" {
			return r.app.BindProjectSession(ctx, args[0], args[2], os.Getenv("CODEX_THREAD_ID"))
		}
		if len(args) == 2 && args[1] == "clear-pending" {
			return r.app.ClearPendingSession(ctx, args[0])
		}
		if len(args) != 1 {
			return invalid()
		}
		result, err := r.app.StartProjectSession(ctx, args[0])
		if err != nil {
			return err
		}
		if r.json {
			r.print(result)
		} else {
			fmt.Fprintln(r.out, i18n.T("Project %s · terminal %s · Space %s", result.Project, result.Terminal, result.Space))
		}
		return nil
	case "list", "show", "repos", "current":
		if len(args) != cmd.min {
			return invalid()
		}
		ps, err = r.app.Projects(ctx)
		if err != nil {
			return err
		}
		if op == "current" {
			key, err := currentProject(ctx, ps)
			if err != nil {
				return err
			}
			if key == "" {
				if r.json {
					r.print(nil)
				} else {
					fmt.Fprintln(r.out, i18n.T("No project"))
				}
				return nil
			}
			p, err = app.ProjectByKey(ps, key)
			if err != nil {
				return err
			}
		} else if op == "show" || op == "repos" {
			p, err = app.ProjectByKey(ps, args[0])
			if err != nil {
				return err
			}
			return r.projectDetails(ctx, p, ps, op == "repos")
		} else if !all {
			ps = slices.DeleteFunc(ps, func(p store.Project) bool { return p.Archived })
		}
	case "new":
		p, err = r.app.EditProject(ctx, op, "", strings.Join(args, " "), path, prefix)
	case "path", "prefix":
		p, err = r.app.EditProject(ctx, op, args[0], "", path, prefix)
	case "rename", "color":
		p, err = r.app.EditProject(ctx, op, args[0], strings.Join(args[1:], " "), path, prefix)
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
		if item.TaskPrefix != "" {
			fmt.Fprintf(r.out, "  [%s]", item.TaskPrefix)
		}
		if item.Archived {
			fmt.Fprint(r.out, "  [×]")
		}
		fmt.Fprintln(r.out)
		if item.Path != "" {
			fmt.Fprintln(r.out, "  "+item.Path)
		}
		for _, repo := range item.Repos {
			fmt.Fprintln(r.out, "  "+repo)
		}
	}
	return nil
}
