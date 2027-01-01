package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"go.asvdev.tech/herdr-tq/internal/agents"
	"go.asvdev.tech/herdr-tq/internal/i18n"
)

// Serialize CLI processes without holding SQLite's writer lock during Herdr calls.
func (a *App) lockSession(name string) (*os.File, error) {
	if err := os.MkdirAll(a.Runtime.RunsDir, 0755); err != nil {
		return nil, err
	}
	lock, err := os.OpenFile(filepath.Join(a.Runtime.RunsDir, name+".lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		lock.Close()
		return nil, err
	}
	return lock, nil
}

// Terminal addresses can be reassigned to another Space.
func (a *App) sessionLive(ctx context.Context, terminal, space string) (bool, error) {
	if terminal == "" {
		return false, nil
	}
	st, err := a.Runtime.Exec.State(ctx, terminal)
	if agents.TerminalMissing(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !st.Live {
		return false, nil
	}
	if strings.TrimSpace(space) == "" {
		return false, i18n.Errorf("No Space ID saved for live terminal %s", terminal)
	}
	if strings.TrimSpace(st.Space) == "" {
		return false, i18n.Errorf("Herdr did not return a Space ID for live terminal %s", terminal)
	}
	return st.Space == space, nil
}
