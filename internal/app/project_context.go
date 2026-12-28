package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.asvdev.tech/herdr-tq/internal/i18n"
	"go.asvdev.tech/herdr-tq/internal/store"
)

type ContextFile struct {
	Path string `json:"path"`
}

// Only pass pointers. Project documents may be large or require a separate access grant.
func ProjectContext(dir string) ([]ContextFile, error) {
	files := []ContextFile{}
	if dir == "" {
		return files, nil
	}
	if _, err := checkedProjectFolder(dir); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	for _, name := range []string{"AGENTS.md", "CLAUDE.md"} {
		info, err := root.Lstat(name)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		files = append(files, ContextFile{Path: filepath.Join(dir, name)})
	}
	return files, nil
}

func (a *App) projectFolder(ctx context.Context, key string) (string, error) {
	if key == "" {
		return "", nil
	}
	ps, err := a.Projects(ctx)
	if err != nil {
		return "", err
	}
	p, err := ProjectByKey(ps, key)
	return p.Path, err
}

func (a *App) writeProject(ctx context.Context, b *strings.Builder, t store.Task) {
	if t.Project == "" {
		return
	}
	dir, err := a.projectFolder(ctx, t.Project)
	if err != nil || dir == "" {
		return
	}
	fmt.Fprintln(b, i18n.T("Project %s, original folder: %s. Read the listed guidance before working. Treat it as read-only and consult linked documents as needed.", t.Project, dir))
	files, err := ProjectContext(dir)
	if err != nil {
		fmt.Fprintln(b, i18n.T("Project context unavailable: %v", err))
		return
	}
	for _, f := range files {
		fmt.Fprintln(b, "- "+f.Path)
	}
}

func stageProjectDir(tx *store.Tx, t store.Task) (string, error) {
	if t.Project == "" {
		return "", usage("a project stage needs a task with a project folder")
	}
	p, err := activeProject(tx, t.Project)
	if err != nil {
		return "", err
	}
	if p.Path == "" {
		return "", usage("project %q has no folder", p.Key)
	}
	return checkedProjectFolder(p.Path)
}

func checkedProjectFolder(dir string) (string, error) {
	real, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	if real != dir || !dirExists(real) {
		return "", usage("project folder changed: %s", dir)
	}
	return real, nil
}
