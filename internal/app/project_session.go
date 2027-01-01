package app

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"go.asvdev.tech/herdr-tq/internal/agents"
	"go.asvdev.tech/herdr-tq/internal/config"
	"go.asvdev.tech/herdr-tq/internal/i18n"
	"go.asvdev.tech/herdr-tq/internal/model"
	"go.asvdev.tech/herdr-tq/internal/store"
)

type ProjectSession struct {
	Project  string `json:"project"`
	Terminal string `json:"terminal"`
	Space    string `json:"space"`
	Reused   bool   `json:"reused"`
}

func (a *App) lockProjectSession(ctx context.Context, key string) (store.Project, func(), error) {
	if a.Runtime == nil || a.Runtime.Exec == nil {
		return store.Project{}, nil, errNoRuntime
	}
	var p store.Project
	read := func(tx *store.Tx) error {
		var err error
		p, err = activeProject(tx, key)
		return err
	}
	if err := a.store.Read(ctx, read); err != nil {
		return store.Project{}, nil, err
	}
	key = p.Key
	lock, err := a.lockSession("project-" + key)
	if err != nil {
		return store.Project{}, nil, err
	}
	if err := a.store.Read(ctx, read); err != nil {
		lock.Close()
		return store.Project{}, nil, err
	}
	return p, func() { lock.Close() }, nil
}

func (a *App) StartProjectSession(ctx context.Context, key string) (ProjectSession, error) {
	p, unlock, err := a.lockProjectSession(ctx, key)
	if err != nil {
		return ProjectSession{}, err
	}
	defer unlock()
	key = p.Key
	if p.SessionPending {
		return ProjectSession{}, i18n.Errorf("Herdr did not confirm the launch. Verify that no orchestrator is running before using tq project session %s clear-pending", key)
	}
	if live, err := a.projectSessionLive(ctx, p); agents.TerminalMissing(err) {
		// A vanished terminal says nothing about the saved conversation.
		p.SessionVerifying = false
	} else if err != nil {
		return ProjectSession{}, err
	} else if live {
		return ProjectSession{Project: key, Terminal: p.SessionTerminal, Space: p.SessionSpace, Reused: true}, nil
	}

	dir := p.Path
	if dir == "" {
		dir = filepath.Join(config.Expand(a.cfg.TasksDir), "projects", key)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return ProjectSession{}, err
		}
	} else if _, err := checkedProjectFolder(dir); err != nil {
		return ProjectSession{}, err
	}
	profile := a.cfg.DefaultProfile
	agent := a.cfg.AgentFor(profile, model.Stage{})
	kind, err := orchestratorAgent(agent)
	if err != nil {
		return ProjectSession{}, err
	}
	if p.Path == "" && kind == "claude" {
		if err := a.trustFolder(dir); err != nil {
			return ProjectSession{}, i18n.Errorf("mark %s as trusted: %w", dir, err)
		}
	}
	resume := ""
	if !p.SessionVerifying && kind != "" && p.SessionAgent == kind && p.SessionFolder == dir && sessionUUID.MatchString(p.SessionID) {
		resume = p.SessionID
	}
	previous := p.SessionTerminal != ""
	for {
		argv, id := a.launchArgv(agent, profile, key, resume, false)
		nonce := ""
		brief := a.projectBrief(p, profile)
		if kind == "codex" {
			if resume != "" {
				argv = append(append([]string{}, argv...), "resume", resume)
				id = resume
			} else {
				nonce = newSessionID()
				brief += "\n" + i18n.T("First run `tq project session %s bind %s` in this Codex thread to save its ID. If this fails, report the gap and continue recovery.", key, nonce)
			}
		}
		if resume == "" && previous {
			brief += "\n" + i18n.T("Previous chat history is unavailable or incompatible. Say so and identify what cannot be recovered from tq.")
		}
		p.SessionPending = true
		if err := a.saveProjectSession(ctx, p); err != nil {
			return ProjectSession{}, err
		}
		h, err := a.Runtime.Exec.Start(ctx, agents.Spec{
			Name: i18n.T("%s · orchestrator", key), Folder: dir, Argv: argv, RequireSpace: true, Task: brief,
		})
		if err != nil {
			return ProjectSession{}, err
		}
		if strings.TrimSpace(h.Terminal) == "" || strings.TrimSpace(h.Space) == "" {
			return ProjectSession{}, i18n.Errorf("Herdr did not return a terminal and Space ID")
		}
		p.SessionTerminal, p.SessionSpace = h.Terminal, h.Space
		p.SessionAgent, p.SessionFolder, p.SessionID, p.SessionNonce = kind, dir, id, nonce
		p.SessionPending = false
		p.SessionVerifying = resume != ""
		if err := a.saveProjectSession(context.WithoutCancel(ctx), p); err != nil {
			return ProjectSession{}, err
		}
		if p.SessionVerifying {
			confirmed, err := a.verifyProjectResume(ctx, p)
			if err != nil {
				return ProjectSession{}, err
			}
			if !confirmed {
				resume = ""
				continue
			}
		}
		return ProjectSession{Project: key, Terminal: h.Terminal, Space: h.Space}, nil
	}
}

// Keep the verification outstanding until the resume is confirmed or a replacement terminal is saved.
func (a *App) verifyProjectResume(ctx context.Context, p store.Project) (bool, error) {
	h := agents.Handle{Terminal: p.SessionTerminal, Space: p.SessionSpace}
	missing, err := a.Runtime.Exec.ResumeMissing(ctx, h, p.SessionAgent, p.SessionID)
	if err != nil || missing {
		return false, err
	}
	p.SessionVerifying = false
	return true, a.saveProjectSession(context.WithoutCancel(ctx), p)
}

func (a *App) projectBrief(p store.Project, profile string) string {
	key := p.Key
	brief := i18n.T("You are the orchestrator for project %s (%s).", p.Name, key) + " " +
		i18n.T("Follow skill %s. Use the project key for each JSON query. Restore context even without chat history. Check project details, repositories and root instructions. Show saved decisions alongside current tasks, stages, blockers and open questions. Flag gaps and where I am needed. During recovery do not start a Planner or agents, change stages or relay answers.", a.skillRef(profile, "tq/orchestrator"))
	if lang := a.cfg.AgentLanguage; lang != "" {
		brief += "\n" + i18n.T("Answer in this language: %s.", lang)
	}
	return brief
}

var sessionUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func (a *App) saveProjectSession(ctx context.Context, p store.Project) error {
	return a.store.Write(ctx, func(tx *store.Tx) error { return tx.SetProjectSession(p) })
}

func (a *App) projectSessionLive(ctx context.Context, p store.Project) (bool, error) {
	if p.SessionVerifying {
		return a.verifyProjectResume(ctx, p)
	}
	if p.SessionTerminal == "" && p.SessionSpace == "" {
		return false, nil
	}
	if p.SessionTerminal != "" && p.SessionSpace != "" {
		st, err := a.Runtime.Exec.State(ctx, p.SessionTerminal)
		if err != nil {
			return false, err
		}
		if st.Space == p.SessionSpace && (!st.Live || p.SessionAgent == "" || st.Foreground == p.SessionAgent) {
			return st.Live, nil
		}
	}
	return false, i18n.Errorf("Cannot verify the orchestrator terminal for project %s", p.Key)
}

func (a *App) BindProjectSession(ctx context.Context, key, nonce, id string) error {
	return a.updateProjectSession(ctx, key, func(p *store.Project) error {
		if p.SessionPending || p.SessionAgent != "codex" || nonce == "" || p.SessionNonce != nonce || !sessionUUID.MatchString(id) {
			return i18n.Errorf("Cannot bind this Codex thread to project %s", key)
		}
		p.SessionID, p.SessionNonce = id, ""
		return nil
	})
}

func (a *App) ClearPendingSession(ctx context.Context, key string) error {
	return a.updateProjectSession(ctx, key, func(p *store.Project) error {
		p.SessionPending = false
		return nil
	})
}

func (a *App) updateProjectSession(ctx context.Context, key string, update func(*store.Project) error) error {
	p, unlock, err := a.lockProjectSession(ctx, key)
	if err != nil {
		return err
	}
	defer unlock()
	if err := update(&p); err != nil {
		return err
	}
	return a.saveProjectSession(ctx, p)
}

func orchestratorAgent(argv []string) (string, error) {
	var kind string
	switch {
	case agents.IsClaude(argv):
		kind = "claude"
	case agents.Uses(argv, "codex"):
		kind = "codex"
	default:
		return "", nil
	}
	for _, arg := range argv {
		flag, _, _ := strings.Cut(arg, "=")
		switch flag {
		case "--last", "resume", "--resume", "--session-id", "--continue":
		case "-c", "-r":
			if kind != "claude" {
				continue
			}
		default:
			continue
		}
		return "", i18n.Errorf("Remove %s from the orchestrator command. tq selects the session ID.", flag)
	}
	return kind, nil
}
