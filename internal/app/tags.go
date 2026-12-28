package app

import (
	"context"
	"errors"
	"strings"
	"unicode"

	"go.asvdev.tech/herdr-tq/internal/store"
)

func (a *App) Tags(ctx context.Context) ([]store.Tag, error) {
	var tags []store.Tag
	err := a.store.Read(ctx, func(tx *store.Tx) error {
		var err error
		tags, err = tx.Tags()
		return err
	})
	return tags, err
}

func findTag(tx *store.Tx, name string) (store.Tag, error) {
	tag, err := tx.TagByName(name)
	if errors.Is(err, store.ErrNotFound) {
		return tag, usage("unknown label %q", name)
	}
	return tag, err
}

func (a *App) ChangeTag(ctx context.Context, op, name, value string) (store.Tag, error) {
	var tag store.Tag
	err := a.store.Write(ctx, func(tx *store.Tx) error {
		var err error
		if op != "new" {
			tag, err = findTag(tx, name)
			if err != nil {
				return err
			}
		}
		switch op {
		case "delete":
			return tx.DeleteTag(tag.ID)
		case "rename":
			tag.Name = value
		case "new":
			tag.Name = name
			tag.Color = value
		case "color":
			tag.Color = value
		default:
			return usage("unknown label operation %q", op)
		}
		if tag.Name == "" || strings.TrimSpace(tag.Name) != tag.Name || strings.IndexFunc(tag.Name, unicode.IsControl) >= 0 {
			return usage("enter a non-empty label without control characters or surrounding spaces")
		}
		if !hexColor.MatchString(tag.Color) {
			return usage("expected a color like #3478FF")
		}
		if tag.ID == 0 || tag.Name != name {
			_, err = tx.TagByName(tag.Name)
			if err == nil {
				return usage("label %q already exists", tag.Name)
			}
			if !errors.Is(err, store.ErrNotFound) {
				return err
			}
		}
		tag, err = tx.SaveTag(tag)
		return err
	})
	return tag, err
}

func (a *App) SetTaskTag(ctx context.Context, ref, name string, add bool) (TaskView, error) {
	var view TaskView
	err := a.store.Write(ctx, func(tx *store.Tx) error {
		task, err := tx.TaskByRef(ref)
		if err != nil {
			return err
		}
		tag, err := findTag(tx, name)
		if err != nil {
			return err
		}
		if err = tx.SetTaskTag(task.ID, tag.ID, add); err != nil {
			return err
		}
		view, err = a.taskView(tx, task)
		return err
	})
	return view, err
}
