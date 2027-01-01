package app

import (
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.asvdev.tech/herdr-tq/internal/model"
	"go.asvdev.tech/herdr-tq/internal/store"
)

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
var separators = regexp.MustCompile(`[^\pL\pN_-]+`)

func ProjectByKey(projects []store.Project, key string) (store.Project, error) {
	for _, p := range projects {
		if strings.EqualFold(p.Key, key) || strings.EqualFold(p.Name, key) {
			return p, nil
		}
	}
	return store.Project{}, usage("unknown project %q", key)
}

func activeProject(tx *store.Tx, key string) (store.Project, error) {
	ps, err := tx.Projects()
	if err != nil {
		return store.Project{}, err
	}
	p, err := ProjectByKey(ps, key)
	if p.Archived {
		return p, usage("project %q is archived", key)
	}
	return p, err
}

func (a *App) Projects(ctx context.Context) ([]store.Project, error) {
	var ps []store.Project
	err := a.store.Read(ctx, func(tx *store.Tx) error {
		var err error
		ps, err = tx.Projects()
		return err
	})
	return ps, err
}

func (a *App) ChangeProject(ctx context.Context, op, key, value string) (store.Project, error) {
	return a.EditProject(ctx, op, key, value, nil, nil)
}

// Apply name and folder changes in the same transaction.
func (a *App) EditProject(ctx context.Context, op, key, value string, path, prefix *string) (store.Project, error) {
	return a.editProject(ctx, op, key, value, path, prefix, nil)
}

// Publish the binding only once the project files have been created.
func (a *App) InitProject(ctx context.Context, name, dir string, prefix *string, defaults *store.ProjectDefaults, prepare func() error) (store.Project, error) {
	if defaults != nil {
		if _, ok := a.cfg.Profiles[defaults.Profile]; defaults.Profile != "" && !ok {
			return store.Project{}, usage("no profile %q in the config", defaults.Profile)
		}
		if _, ok := a.cfg.Routes[defaults.Route]; defaults.Route != "" && !ok {
			return store.Project{}, usage("no route %q in the config", defaults.Route)
		}
	}
	return a.editProject(ctx, "init", "", name, &dir, prefix, func(p *store.Project) error {
		if defaults != nil {
			p.ProjectDefaults = *defaults
		}
		return prepare()
	})
}

func (a *App) editProject(ctx context.Context, op, key, value string, path, prefix *string, prepare func(*store.Project) error) (store.Project, error) {
	var p store.Project
	err := a.store.Write(ctx, func(tx *store.Tx) error {
		ps, err := tx.Projects()
		if err != nil {
			return err
		}
		if op == "init" {
			op = "new"
			for _, item := range ps {
				if item.Path == *path {
					if value != "" && item.Name != value {
						return usage("folder already belongs to project %q", item.Key)
					}
					key, op = item.Key, "path"
					break
				}
			}
			if value == "" {
				value = filepath.Base(*path)
			}
			if op == "new" {
				if existing, e := ProjectByKey(ps, value); e == nil && existing.Path == "" {
					key, op = existing.Key, "path"
				}
			}
		}
		if op != "new" {
			p, err = ProjectByKey(ps, key)
			if err != nil {
				return err
			}
		}
		if prefix != nil {
			p.TaskPrefix = ""
			if *prefix != "" {
				p.TaskPrefix, err = model.TaskPrefix(*prefix)
				if err != nil {
					return &UsageError{err.Error()}
				}
			}
		}
		if path != nil {
			if *path != "" {
				for _, other := range ps {
					if other.Key != p.Key && other.Path == *path {
						return usage("folder already belongs to project %q", other.Key)
					}
				}
			}
			p.Path = *path
		}
		switch op {
		case "detach":
			for _, repo := range p.Repos {
				if err := tx.LinkRepo(p.Key, repo, false); err != nil {
					return err
				}
			}
			p.Path, p.Repos = "", []string{}
		case "path", "prefix":
		case "new", "rename":
			name := strings.TrimSpace(value)
			slug := strings.Trim(separators.ReplaceAllString(strings.ToLower(name), "-"), "-_")
			if slug == "" || utf8.RuneCountInString(name) > 80 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
				return usage("enter a project name of 1 to 80 characters containing a letter or number")
			}
			for _, other := range ps {
				if other.Key != p.Key && (strings.EqualFold(other.Name, name) || strings.EqualFold(other.Key, name) || op == "new" && (strings.EqualFold(other.Key, slug) || strings.EqualFold(other.Name, slug))) {
					return usage("project %q already exists", other.Key)
				}
			}
			if op == "new" {
				p.Key = slug
				p.Repos = []string{}
			}
			p.Name = name
		case "color":
			if !hexColor.MatchString(value) {
				return usage("expected a color like #3478FF")
			}
			p.Color = value
		case "archive", "restore":
			p.Archived = op == "archive"
		case "add", "remove":
			if op == "add" {
				if p.Archived {
					return usage("project %q is archived", key)
				}
				for _, other := range ps {
					if slices.Contains(other.Repos, value) {
						if other.Key == p.Key {
							return nil
						}
						return usage("repository already belongs to %q", other.Key)
					}
				}
				p.Repos = append(p.Repos, value)
			} else {
				if !slices.Contains(p.Repos, value) {
					return usage("repository is not linked to %q", key)
				}
				p.Repos = slices.DeleteFunc(p.Repos, func(path string) bool { return path == value })
			}
			return tx.LinkRepo(p.Key, value, op == "add")
		default:
			return usage("unknown project action %q", op)
		}
		if prepare != nil {
			if p.Archived {
				return usage("project %q is archived", p.Key)
			}
			if err := prepare(&p); err != nil {
				return err
			}
		}
		return tx.SaveProject(p)
	})
	return p, err
}

func (a *App) MoveProject(ctx context.Context, ref, key string) (TaskView, error) {
	return a.mutateTask(ctx, ref, func(tx *store.Tx, t *store.Task, _ TaskView) (string, map[string]any, error) {
		if key != "" {
			p, err := activeProject(tx, key)
			if err != nil {
				return "", nil, err
			}
			key = p.Key
		}
		if t.Project == key {
			return "", nil, nil
		}
		if t.Ticket == "" && t.Status != model.TaskDone {
			other, err := tx.ActiveTaskByTitle(t.Title, t.Profile, key)
			if err == nil {
				return "", nil, usage("title \"%s\" is already taken by %s", t.Title, other.Key())
			}
			if !errors.Is(err, store.ErrNotFound) {
				return "", nil, err
			}
		}
		old := t.Project
		t.Project = key
		return "task.project", map[string]any{"from": old, "to": key}, nil
	})
}

func (a *App) ProjectCounts(ctx context.Context, key string) (active, done int, err error) {
	err = a.store.Read(ctx, func(tx *store.Tx) error {
		var e error
		active, done, e = tx.ProjectCounts(key)
		return e
	})
	return
}

func (a *App) AddProjectDecision(ctx context.Context, key, text string) (store.ProjectDecision, error) {
	var d store.ProjectDecision
	text = strings.TrimSpace(text)
	if text == "" || !utf8.ValidString(text) || utf8.RuneCountInString(text) > 500 || strings.IndexFunc(text, unicode.IsControl) >= 0 || strings.ContainsAny(text, "\u2028\u2029") {
		return d, usage("enter a decision on one line (1 to 500 characters)")
	}
	err := a.store.Write(ctx, func(tx *store.Tx) error {
		p, err := activeProject(tx, key)
		if err != nil {
			return err
		}
		d, err = tx.AddProjectDecision(p.Key, text)
		return err
	})
	return d, err
}

func (a *App) ProjectDecisions(ctx context.Context, key string) ([]store.ProjectDecision, error) {
	var out []store.ProjectDecision
	err := a.store.Read(ctx, func(tx *store.Tx) error {
		ps, err := tx.Projects()
		if err != nil {
			return err
		}
		p, err := ProjectByKey(ps, key)
		if err != nil {
			return err
		}
		out, err = tx.ProjectDecisions(p.Key)
		return err
	})
	return out, err
}
