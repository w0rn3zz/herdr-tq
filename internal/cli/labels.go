package cli

import (
	"context"
	"fmt"
	"strings"

	"go.asvdev.tech/herdr-tq/internal/store"
)

func (r *runner) label(ctx context.Context, cmd command, args []string, color string) error {
	if len(args) != cmd.min {
		return usageErr("usage: %s", cmd.usage())
	}
	op := strings.TrimPrefix(cmd.name, "label ")
	printTag := func(tag store.Tag) { fmt.Fprintf(r.out, "%s\t%s\n", tag.Name, tag.Color) }
	switch op {
	case "list":
		tags, err := r.app.Tags(ctx)
		if err != nil {
			return err
		}
		if r.json {
			r.print(tags)
		} else {
			for _, tag := range tags {
				printTag(tag)
			}
		}
		return nil
	case "add", "remove":
		return r.task(r.app.SetTaskTag(ctx, args[0], args[1], op == "add"))
	}
	value := color
	if len(args) == 2 {
		value = args[1]
	}
	tag, err := r.app.ChangeTag(ctx, op, args[0], value)
	if err != nil {
		return err
	}
	if r.json {
		r.print(tag)
	} else {
		printTag(tag)
	}
	return nil
}
