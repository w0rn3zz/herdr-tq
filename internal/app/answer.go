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
	run, err := questionRun(tx, t, s, *r.RunID)
	if err != nil {
		return err
	}
	if run.ID == 0 {
		return unavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	state, err := a.Runtime.Exec.State(ctx, run.Terminal)
	if err != nil {
		return i18n.Errorf("cannot verify the terminal for question %d: %w", r.ID, err)
	}
	if !matchesQuestionTerminal(t, s, run, state) {
		return unavailable
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	text := i18n.T("The human's answer to your question #%d: %s", r.ID, answer)
	if err := a.Runtime.Exec.Send(ctx, run.Terminal, text); err != nil {
		return i18n.Errorf("could not send the answer to question %d: %w", r.ID, err)
	}
	return nil
}

// A zero run means the original session can no longer be confirmed.
func questionRun(tx *store.Tx, t store.Task, s store.Subtask, id int64) (store.Run, error) {
	run, err := tx.RunByID(id)
	if err != nil {
		return store.Run{}, err
	}
	if s.TaskID != t.ID || s.Status != model.SubActive || run.SubID != s.ID || run.Stage != s.Stage ||
		run.Status != model.RunRunning || strings.TrimSpace(run.Terminal) == "" {
		return store.Run{}, nil
	}
	owned, err := tx.OwnsTerminal(run)
	if err != nil || !owned {
		return store.Run{}, err
	}
	return run, nil
}

func matchesQuestionTerminal(t store.Task, s store.Subtask, run store.Run, state agents.State) bool {
	if !state.Live || !state.MatchesAgent(run.Agent) {
		return false
	}
	switch {
	case run.Space != "":
		return state.Space == run.Space
	case run.TQLabel != "":
		return state.Space == "" && state.TQLabel == run.TQLabel
	// Runs created before terminal bindings were recorded only have the subtask identity.
	case state.Space == "":
		return strings.HasPrefix(state.TQLabel, spacePrefix(t, s))
	default:
		return run.Mode != model.RunBackground && state.Space == s.Space
	}
}
