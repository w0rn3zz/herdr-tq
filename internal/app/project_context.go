package app

import (
	"bufio"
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
	Path    string `json:"path"`
	Warning string `json:"warning,omitempty"`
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
	for _, doc := range []struct {
		name  string
		limit int
	}{{".tq/CONTEXT.md", 100}, {".tq/rules.md", 50}, {"AGENTS.md", 0}, {"CLAUDE.md", 0}} {
		info, err := root.Stat(doc.name)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		file := ContextFile{Path: filepath.Join(dir, doc.name)}
		if doc.limit > 0 {
			f, err := root.Open(doc.name)
			if err != nil {
				return nil, err
			}
			scan := bufio.NewScanner(f)
			for n := 1; scan.Scan(); n++ {
				if n > doc.limit {
					file.Warning = i18n.T("%s exceeds the suggested %d lines", doc.name, doc.limit)
					break
				}
			}
			f.Close()
			if scan.Err() != nil {
				file.Warning = scan.Err().Error()
			}
		}
		files = append(files, file)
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
	if skills := filepath.Join(dir, ".tq", "skills"); dirExists(skills) {
		fmt.Fprintln(b, i18n.T("Project skills, consult as needed: %s", skills))
	}
	for _, f := range files {
		fmt.Fprintln(b, "- "+f.Path)
		if f.Warning != "" {
			fmt.Fprintln(b, f.Warning)
		}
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
