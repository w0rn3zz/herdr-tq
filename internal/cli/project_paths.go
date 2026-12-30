package cli

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.asvdev.tech/herdr-tq/internal/app"
	"go.asvdev.tech/herdr-tq/internal/config"
	"go.asvdev.tech/herdr-tq/internal/i18n"
	"go.asvdev.tech/herdr-tq/internal/store"
)

func canonicalFolder(path string) (string, error) {
	path, err := filepath.Abs(config.Expand(path))
	if err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", usageErr("not a folder: %s", path)
	}
	return filepath.EvalSymlinks(path)
}

func owner(ps []store.Project, dir, clone string) string {
	var closest store.Project
	for _, p := range ps {
		if p.Archived {
			continue
		}
		if clone != "" && slices.Contains(p.Repos, clone) {
			return p.Key
		}
		if p.Path != "" && len(p.Path) > len(closest.Path) && (dir == p.Path || strings.HasPrefix(dir, strings.TrimSuffix(p.Path, "/")+"/")) {
			closest = p
		}
	}
	return closest.Key
}

func currentProject(ctx context.Context, ps []store.Project) (string, error) {
	if !slices.ContainsFunc(ps, func(p store.Project) bool { return !p.Archived && (p.Path != "" || len(p.Repos) > 0) }) {
		return "", nil
	}
	dir, err := canonicalFolder(".")
	if err != nil {
		return "", err
	}
	clone, _ := repoRoot(ctx, dir)
	if key := owner(ps, dir, clone); key != "" {
		return key, nil
	}
	return owner(ps, clone, clone), nil
}

func discoverRepos(ctx context.Context, p store.Project, ps []store.Project) ([]string, error) {
	repos := slices.Clone(p.Repos)
	if p.Path != "" {
		err := filepath.WalkDir(p.Path, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if !d.IsDir() {
				return nil
			}
			if path != p.Path && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules" || d.Name() == "vendor") {
				return filepath.SkipDir
			}
			if _, err := os.Lstat(filepath.Join(path, ".git")); os.IsNotExist(err) {
				return nil
			} else if err != nil {
				return err
			}
			root, err := repoRoot(ctx, path)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				return filepath.SkipDir
			}
			if root == path && (p.Archived || owner(ps, path, root) == p.Key) {
				repos = append(repos, path)
			}
			return filepath.SkipDir
		})
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(repos)
	return slices.Compact(repos), nil
}

func (r *runner) resolveRepo(ctx context.Context, ref, name string) (string, error) {
	task, err := r.app.Show(ctx, ref)
	if err != nil {
		return "", err
	}
	if task.Project == "" {
		return name, nil
	}
	ps, err := r.app.Projects(ctx)
	if err != nil {
		return "", err
	}
	p, err := app.ProjectByKey(ps, task.Project)
	if err != nil {
		return "", err
	}
	repos, err := discoverRepos(ctx, p, ps)
	if err != nil {
		return "", err
	}
	match := ""
	for _, path := range repos {
		if filepath.Base(path) != name {
			continue
		}
		if match != "" {
			return "", usageErr("multiple repositories named %q, use a full path", name)
		}
		match = path
	}
	if match == "" {
		return "", usageErr("repository %q not found in project %s, use a full path or ./path", name, p.Key)
	}
	return match, nil
}

type projectSummary struct {
	store.Project
	Active    int `json:"active_tasks"`
	Completed int `json:"completed_tasks"`
}

func (r *runner) projectDetails(ctx context.Context, p store.Project, ps []store.Project, onlyRepos bool) error {
	repos, err := discoverRepos(ctx, p, ps)
	if err != nil {
		return err
	}
	if onlyRepos {
		if r.json {
			r.print(repos)
		} else {
			for _, path := range repos {
				fmt.Fprintln(r.out, path)
			}
		}
		return nil
	}
	p.Repos = repos
	summary := projectSummary{Project: p}
	active, done, err := r.app.ProjectCounts(ctx, p.Key)
	if err != nil {
		return err
	}
	summary.Active, summary.Completed = active, done
	if r.json {
		r.print(summary)
		return nil
	}
	fmt.Fprintln(r.out, p.Name, "("+p.Key+")")
	if p.TaskPrefix != "" {
		fmt.Fprintln(r.out, i18n.T("Task prefix: %s", p.TaskPrefix))
	}
	if p.Path != "" {
		fmt.Fprintln(r.out, i18n.T("Folder: %s", p.Path))
	}
	fmt.Fprintln(r.out, i18n.T("Repositories: %d", len(repos)))
	fmt.Fprintln(r.out, i18n.T("Active tasks: %d", active))
	fmt.Fprintln(r.out, i18n.T("Completed tasks: %d", done))
	return nil
}
