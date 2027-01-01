package app

import (
	"context"

	"go.asvdev.tech/herdr-tq/internal/model"
	"go.asvdev.tech/herdr-tq/internal/store"
)

func (a *App) ProjectQueue(ctx context.Context, project string) ([]store.QueueItem, error) {
	var items []store.QueueItem
	err := a.store.Read(ctx, func(tx *store.Tx) error {
		p, err := activeProject(tx, project)
		if err != nil {
			return err
		}
		items, err = tx.ProjectQueue(p.Key)
		return err
	})
	return items, err
}

func (a *App) EnqueueTask(ctx context.Context, ref, priority string) error {
	if priority == "" {
		priority = "normal"
	}
	return a.setQueuePriority(ctx, ref, priority, true)
}

func (a *App) SetQueuePriority(ctx context.Context, ref, priority string) error {
	return a.setQueuePriority(ctx, ref, priority, false)
}

func (a *App) setQueuePriority(ctx context.Context, ref, priority string, enqueue bool) error {
	switch priority {
	case "high", "normal", "low":
	default:
		return usage("invalid queue priority %q: expected high, normal or low", priority)
	}
	return a.store.Write(ctx, func(tx *store.Tx) error {
		task, err := tx.TaskByRef(ref)
		if err != nil {
			return err
		}
		if task.Project == "" || task.Status != model.TaskBacklog {
			return usage("only project backlog tasks can be queued: %s", task.Key())
		}
		if _, err := activeProject(tx, task.Project); err != nil {
			return err
		}
		current, err := tx.QueuePriority(task.ID)
		if err != nil {
			return err
		}
		if enqueue && current != "" {
			return usage("task %s is already queued", task.Key())
		}
		if !enqueue && current == "" {
			return usage("task %s is not queued", task.Key())
		}
		return tx.AppendQueue(task, priority)
	})
}

func queuedTask(tx *store.Tx, ref string) (store.Task, string, error) {
	task, err := tx.TaskByRef(ref)
	if err != nil {
		return task, "", err
	}
	priority, err := tx.QueuePriority(task.ID)
	if err == nil && priority == "" {
		return task, "", usage("task %s is not queued", task.Key())
	}
	return task, priority, err
}

func (a *App) DequeueTask(ctx context.Context, ref string) error {
	return a.store.Write(ctx, func(tx *store.Tx) error {
		task, _, err := queuedTask(tx, ref)
		if err != nil {
			return err
		}
		return tx.RemoveQueue(task.ID)
	})
}

func (a *App) MoveQueueBefore(ctx context.Context, ref, before string) error {
	return a.store.Write(ctx, func(tx *store.Tx) error {
		task, priority, err := queuedTask(tx, ref)
		if err != nil {
			return err
		}
		target, other, err := queuedTask(tx, before)
		if err != nil {
			return err
		}
		if task.ID == target.ID {
			return usage("cannot move a task before itself")
		}
		if task.Project != target.Project || priority != other {
			return usage("queued tasks must have the same project and priority")
		}
		return tx.MoveQueueBefore(task, target.ID, priority)
	})
}
