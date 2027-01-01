package app

import (
	"context"
	"os"
	"path/filepath"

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

func (a *App) StartProjectSession(ctx context.Context, key string) (ProjectSession, error) {
	if a.Runtime == nil || a.Runtime.Exec == nil {
		return ProjectSession{}, errNoRuntime
	}
	var p store.Project
	read := func(tx *store.Tx) error {
		var err error
		p, err = activeProject(tx, key)
		return err
	}
	if err := a.store.Read(ctx, read); err != nil {
		return ProjectSession{}, err
	}
	key = p.Key
	lock, err := a.lockSession("project-" + key)
	if err != nil {
		return ProjectSession{}, err
	}
	defer lock.Close()
	if err := a.store.Read(ctx, read); err != nil {
		return ProjectSession{}, err
	}
	if live, err := a.sessionLive(ctx, p.SessionTerminal, p.SessionSpace); err != nil {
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
	if p.Path == "" && agents.IsClaude(agent) {
		if err := a.trustFolder(dir); err != nil {
			return ProjectSession{}, i18n.Errorf("mark %s as trusted: %w", dir, err)
		}
	}
	argv, _ := a.launchArgv(agent, profile, key, "", false)
	brief := i18n.T("You are the orchestrator for project %s (%s).", p.Name, key) + " " +
		i18n.T("Follow skill %s. Use the project key for each JSON query. Restore context even without chat history. Check project details, repositories and root instructions. Show saved decisions alongside current tasks, stages, blockers and open questions. Flag gaps and where I am needed. During recovery do not start a Planner or agents, change stages or relay answers.", a.skillRef(profile, "tq/orchestrator"))
	if lang := a.cfg.AgentLanguage; lang != "" {
		brief += "\n" + i18n.T("Answer in this language: %s.", lang)
	}
	h, err := a.Runtime.Exec.Start(ctx, agents.Spec{
		Name: i18n.T("%s · orchestrator", key), Folder: dir, Argv: argv, RequireSpace: true,
		Task: brief,
	})
	if err != nil {
		return ProjectSession{}, err
	}
	if h.Terminal == "" || h.Space == "" {
		return ProjectSession{}, i18n.Errorf("Herdr did not return a terminal and Space ID")
	}
	err = a.store.Write(context.WithoutCancel(ctx), func(tx *store.Tx) error {
		return tx.SetProjectSession(key, h.Terminal, h.Space)
	})
	return ProjectSession{Project: key, Terminal: h.Terminal, Space: h.Space}, err
}
