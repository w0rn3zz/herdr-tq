package app

import (
	"context"
	"strings"
	"time"

	"go.asvdev.tech/herdr-tq/internal/agents"
	"go.asvdev.tech/herdr-tq/internal/i18n"
	"go.asvdev.tech/herdr-tq/internal/model"
	"go.asvdev.tech/herdr-tq/internal/store"
)

// Send last under BEGIN IMMEDIATE so a second reply or run change cannot race delivery.
// A failed send rolls back both the answer and its event.
func (a *App) sendAnswer(ctx context.Context, tx *store.Tx, t store.Task, r store.RequestRef, answer string) error {
	unavailable := i18n.Errorf("the original agent session for question %d is unavailable", r.ID)
	if r.RunID == nil || r.SubID == nil || a.Runtime == nil || a.Runtime.Exec == nil {
		return unavailable
	}
	s, err := tx.SubByID(*r.SubID)
	if err != nil {
		return err
	}
	run, err := tx.RunByID(*r.RunID)
	if err != nil {
		return err
	}
	if s.TaskID != r.TaskID || s.Status != model.SubActive || run.SubID != s.ID || run.Stage != s.Stage ||
		run.Status != model.RunRunning || strings.TrimSpace(run.Terminal) == "" {
		return unavailable
	}
	owned, err := tx.OwnsTerminal(run)
	if err != nil {
		return err
	}
	if !owned {
		return unavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	state, err := a.Runtime.Exec.State(ctx, run.Terminal)
	if err != nil {
		return i18n.Errorf("cannot verify the terminal for question %d: %w", r.ID, err)
	}
	if !state.Live {
		return unavailable
	}
	// Herdr.Start falls back to hc run --bg even for a tab when the app is closed.
	if state.Space == "" {
		if !strings.HasPrefix(state.TQLabel, spacePrefix(t, s)) {
			return unavailable
		}
	} else if run.Mode == model.RunBackground || state.Space != s.Space {
		return unavailable
	}
	argv := strings.Fields(run.Agent)
	for _, name := range []string{"codex", "claude", "opencode"} {
		if agents.Uses(argv, name) && !strings.EqualFold(state.Foreground, name) {
			return unavailable
		}
	}
	text := i18n.T("The human's answer to your question #%d: %s", r.ID, answer)
	if err := a.Runtime.Exec.Send(ctx, run.Terminal, text); err != nil {
		return i18n.Errorf("could not send the answer to question %d: %w", r.ID, err)
	}
	return nil
}
