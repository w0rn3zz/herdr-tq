package app

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"go.asvdev.tech/herdr-tq/internal/model"
)

func TestTaskDependencyCycles(t *testing.T) {
	ctx, a := t.Context(), newApp(t)
	keys := []string{"EX-1", "EX-2", "EX-3", "EX-4"}
	for _, key := range keys {
		must(a.NewTask(ctx, key, key, ""))(t)
	}
	local := must(a.Show(ctx, "EX-1"))(t).LocalKey
	if _, err := a.SetTaskDependency(ctx, "EX-1", local, true); err == nil {
		t.Fatal("accepted self-reference through a local key")
	}
	for i, key := range keys[1:] {
		must(a.SetTaskDependency(ctx, keys[i], key, true))(t)
		if _, err := a.SetTaskDependency(ctx, key, local, true); err == nil {
			t.Fatalf("accepted cycle of length %d", i+2)
		}
		if v := must(a.Show(ctx, key))(t); len(v.Predecessors) != 0 {
			t.Fatalf("rejected edge persisted: %v", v.Predecessors)
		}
	}
	must(a.SetTaskDependency(ctx, "EX-2", "EX-3", false))(t)
	must(a.SetTaskDependency(ctx, "EX-4", local, true))(t)
}

func TestTaskDependenciesAndSubtaskMoves(t *testing.T) {
	ctx, a := t.Context(), newApp(t)
	for _, key := range []string{"EX-1", "EX-2", "EX-3"} {
		must(a.NewTask(ctx, key, key, ""))(t)
	}
	repo := gitRepo(t)
	must(a.AddSub(ctx, "EX-1", SubSpec{Suffix: "a", Title: "A", Route: "quick", Repo: repo}))(t)
	must(a.AddSub(ctx, "EX-1", SubSpec{Suffix: "b", Title: "B", Route: "quick", Repo: repo, After: []string{"a:Done"}}))(t)
	must(a.SetTaskDependency(ctx, "EX-1", "EX-2", true))(t)
	must(a.SetTaskDependency(ctx, "EX-1", "EX-3", true))(t)
	must(a.CloseTask(ctx, "EX-2", "finished"))(t)
	if _, err := a.StartTask(ctx, "EX-1"); err == nil || !strings.Contains(err.Error(), "EX-3") {
		t.Fatalf("start with one predecessor left: %v", err)
	}
	for _, reason := range []string{"", "override"} {
		if _, err := a.MoveSub(ctx, "EX-1", "a", "Dev", reason); err == nil || !strings.Contains(err.Error(), "EX-3") {
			t.Fatalf("move with reason %q: %v", reason, err)
		}
	}
	must(a.CloseTask(ctx, "EX-3", "finished"))(t)
	v := must(a.Show(ctx, "EX-1"))(t)
	if v.Status != model.TaskBacklog || len(v.BlockedBy) != 0 || v.Subtasks[0].Stage != "Todo" || events(t, a, "EX-1", "task.started") != 0 {
		t.Fatalf("unexpected start or blocked move persisted: %+v", v)
	}
	must(a.ReopenTask(ctx, "EX-2"))(t)
	if _, err := a.StartTask(ctx, "EX-1"); err == nil {
		t.Fatal("reopened predecessor should block start")
	}
	v = must(a.SetTaskDependency(ctx, "EX-1", "EX-2", false))(t)
	if v.Status != model.TaskBacklog || len(v.BlockedBy) != 0 || !slices.Equal(v.Predecessors, []string{"EX-3"}) {
		t.Fatalf("removing the blocker: %+v", v)
	}
	var needsReason *model.NeedsReasonError
	if _, err := a.MoveSub(ctx, "EX-1", "b", "Dev", ""); !errors.As(err, &needsReason) {
		t.Fatalf("subtask dependency lost: %v", err)
	}
	if !must(a.MoveSub(ctx, "EX-1", "a", "Dev", ""))(t).TaskStarted {
		t.Fatal("unblocked move did not start task")
	}
	must(a.SetTaskDependency(ctx, "EX-1", "EX-2", true))(t)
	must(a.ReopenTask(ctx, "EX-3"))(t)
	v = must(a.Show(ctx, "EX-1"))(t)
	if v.Status != model.TaskInProgress || v.Subtasks[0].Stage != "Dev" || !slices.Equal(v.BlockedBy, []string{"EX-2", "EX-3"}) {
		t.Fatalf("started task after dependencies changed: %+v", v)
	}
	must(a.MoveSub(ctx, "EX-1", "b", "Dev", "work in parallel"))(t)
}
