package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"

	"go.asvdev.tech/herdr-tq/internal/app"
	"go.asvdev.tech/herdr-tq/internal/store"
)

func (r *runner) projectSeed(template string) (map[string][]byte, *store.ProjectDefaults, error) {
	seed, err := templateFiles(filepath.Dir(r.paths.Config), template)
	if err != nil {
		return nil, nil, err
	}
	var defaults *store.ProjectDefaults
	if body, ok := seed["template.toml"]; ok {
		delete(seed, "template.toml")
		defaults = &store.ProjectDefaults{}
		meta, err := toml.Decode(string(body), defaults)
		if err != nil {
			return nil, nil, err
		}
		if len(meta.Undecoded()) > 0 {
			return nil, nil, usageErr("invalid project template %q", template)
		}
	} else if template == "university" {
		if _, ok := r.cfg.Routes["documents"]; ok {
			defaults = &store.ProjectDefaults{Route: "documents"}
		}
	}

	return seed, defaults, nil
}

func validTemplateName(name string) bool {
	return filepath.IsLocal(name) && filepath.Base(name) == name && !strings.HasPrefix(name, ".")
}

func templateFiles(base, name string) (map[string][]byte, error) {
	switch name {
	case "", "default", "university", "fullstack":
		return nil, nil
	}
	files := map[string][]byte{}
	if !validTemplateName(name) {
		return nil, usageErr("invalid project template %q", name)
	}
	dir := filepath.Join(base, "templates", name)
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		switch rel {
		case "CONTEXT.md", "rules.md", "skills":
			return usageErr("legacy template entry %s: move instructions to files/AGENTS.md or files/CLAUDE.md and skills to the profile", rel)
		}
		if strings.EqualFold(d.Name(), ".tq") || strings.EqualFold(d.Name(), ".git") || strings.HasPrefix(d.Name(), ".env") {
			return usageErr("invalid template file %s", path)
		}
		if d.IsDir() {
			return nil
		}
		dest, starter := strings.CutPrefix(rel, "files/")
		if !d.Type().IsRegular() || (starter && dest == "template.toml") || (!starter && rel != "template.toml") {
			return usageErr("invalid template file %s", path)
		}
		files[dest], err = os.ReadFile(path)
		return err
	})
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, usageErr("invalid project template %q", name)
	}
	return files, nil
}

func installSeed(dir string, files map[string][]byte) error {
	if len(files) == 0 {
		return nil
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	for name := range files {
		parent := "."
		for part := range strings.SplitSeq(filepath.Dir(name), "/") {
			parent = filepath.Join(parent, part)
			info, e := root.Lstat(parent)
			if errors.Is(e, fs.ErrNotExist) {
				break
			}
			if e != nil {
				return e
			}
			if !info.IsDir() {
				return usageErr("not a folder: %s", parent)
			}
		}
		info, e := root.Lstat(name)
		if e == nil && !info.Mode().IsRegular() {
			return usageErr("invalid template file %s", name)
		}
		if e != nil && !errors.Is(e, fs.ErrNotExist) {
			return e
		}
	}
	for name, body := range files {
		if err = root.MkdirAll(filepath.Dir(name), 0755); err != nil {
			return err
		}
		f, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if errors.Is(err, fs.ErrExist) {
			info, e := root.Lstat(name)
			if e == nil && info.Mode().IsRegular() {
				continue
			}
		}
		if err != nil {
			return err
		}
		_, err = f.Write(body)
		closeErr := f.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}

// Export an allowlist of settings, never the project's files or agent commands.
func (r *runner) saveTemplate(ctx context.Context, args []string) error {
	name := args[1]
	if len(args) != 2 || args[0] != "save" || !validTemplateName(name) || name == "default" || name == "fullstack" || name == "university" {
		return usageErr("invalid project template %q", name)
	}
	key, err := r.inferProject(ctx)
	if err != nil {
		return err
	}
	if key == "" {
		return usageErr("No project")
	}
	ps, err := r.app.Projects(ctx)
	if err != nil {
		return err
	}
	p, err := app.ProjectByKey(ps, key)
	if err != nil {
		return err
	}
	dir := filepath.Join(filepath.Dir(r.paths.Config), "templates", name)
	if err = os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
		return err
	}
	if err = os.Mkdir(dir, 0755); err != nil {
		return err
	}
	var body strings.Builder
	if err = toml.NewEncoder(&body).Encode(p.ProjectDefaults); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(dir, "template.toml"), []byte(body.String()), 0600); err != nil {
		return err
	}
	if r.json {
		r.print(dir)
	} else {
		fmt.Fprintln(r.out, dir)
	}
	return nil
}
