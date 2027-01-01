package app

import (
	"context"
	"strings"

	"go.asvdev.tech/herdr-tq/internal/store"
)

func (a *App) SetTaskDependency(ctx context.Context, taskRef, predecessorRef string, add bool) (TaskView, error) {
	return a.mutateTask(ctx, taskRef, func(tx *store.Tx, t *store.Task, _ TaskView) (string, map[string]any, error) {
		p, err := tx.TaskByRef(predecessorRef)
		if err != nil {
			return "", nil, err
		}
		if t.ID == p.ID {
			return "", nil, usage("task %s cannot depend on itself", t.Key())
		}
		event := "task.dependency_removed"
		if add {
			cycle, err := tx.TaskReaches(p.ID, t.ID)
			if err != nil {
				return "", nil, err
			}
			if cycle {
				return "", nil, usage("making %s depend on %s would create a cycle", t.Key(), p.Key())
			}
			event = "task.dependency_added"
		}
		changed, err := tx.SetTaskDependency(t.ID, p.ID, add)
		if err != nil || !changed {
			return "", nil, err
		}
		return event, map[string]any{"predecessor": p.Key()}, nil
	})
}

func checkTaskStart(key string, blockedBy []string) error {
	if len(blockedBy) > 0 {
		return usage("cannot start %s until these tasks are done: %s", key, strings.Join(blockedBy, ", "))
	}
	return nil
}
