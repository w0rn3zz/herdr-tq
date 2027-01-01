package cli

import (
	"context"
	"fmt"

	"go.asvdev.tech/herdr-tq/internal/i18n"
)

func (r *runner) queue(ctx context.Context, cmd command, args []string, project, priority, before string) error {
	if len(args) != cmd.min {
		return usageErr("usage: %s", cmd.usage())
	}
	var err error
	switch cmd.name {
	case "queue list":
		return r.listQueue(ctx, project)
	case "queue add":
		err = r.app.EnqueueTask(ctx, args[0], priority)
	case "queue priority":
		err = r.app.SetQueuePriority(ctx, args[0], args[1])
	case "queue move":
		err = r.app.MoveQueueBefore(ctx, args[0], before)
	case "queue remove":
		err = r.app.DequeueTask(ctx, args[0])
	}
	if err != nil {
		return err
	}
	if r.json {
		r.print(map[string]any{"task": args[0], "queued": cmd.name != "queue remove"})
	} else {
		fmt.Fprintln(r.out, i18n.T("queue updated for %s", args[0]))
	}
	return nil
}

func (r *runner) listQueue(ctx context.Context, project string) error {
	items, err := r.app.ProjectQueue(ctx, project)
	if err != nil {
		return err
	}
	if r.json {
		type row struct {
			Position int    `json:"position"`
			TaskID   int64  `json:"task_id"`
			Key      string `json:"key"`
			Title    string `json:"title"`
			Priority string `json:"priority"`
		}
		rows := make([]row, len(items))
		for i, item := range items {
			rows[i] = row{i + 1, item.TaskID, item.Key, item.Title, item.Priority}
		}
		r.print(rows)
		return nil
	}
	if len(items) == 0 {
		fmt.Fprintln(r.out, i18n.T("queue is empty"))
	}
	for i, item := range items {
		fmt.Fprintf(r.out, "%d\t%s\t%s\t%s\n", i+1, item.Priority, item.Key, item.Title)
	}
	return nil
}
