package app

import (
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"go.asvdev.tech/herdr-tq/internal/config"
	"go.asvdev.tech/herdr-tq/internal/store"
)

func checkQueue(t *testing.T, a *App, project string, want ...string) {
	t.Helper()
	var got []string
	for _, item := range must(a.ProjectQueue(t.Context(), project))(t) {
		got = append(got, item.Key+"/"+item.Priority)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%s queue = %v, want %v", project, got, want)
	}
}

func TestQueueOrder(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "queue.db")
	cfg := must(config.Load(filepath.Join("testdata", "config.toml")))(t)
	a := New(cfg, must(store.Open(path, ""))(t), "me")
	must(a.ChangeProject(ctx, "new", "", "Alpha"))(t)
	for _, key := range []string{"EX-1", "EX-2", "EX-3", "EX-4", "EX-5", "EX-6"} {
		must(a.NewProjectTask(ctx, key, key, "", "alpha", ""))(t)
	}
	must(a.AddSub(ctx, "EX-1", SubSpec{Suffix: "a", Title: "A", Route: "quick", Repo: gitRepo(t)}))(t)
	before := must(a.Board(ctx, false))(t).Tasks
	checkQueue(t, a, "alpha")
	must0(a.EnqueueTask(ctx, "EX-1", ""))(t)
	must0(a.EnqueueTask(ctx, "EX-2", "low"))(t)
	must0(a.EnqueueTask(ctx, "EX-3", "high"))(t)
	must0(a.EnqueueTask(ctx, "EX-4", "normal"))(t)
	must0(a.EnqueueTask(ctx, "EX-5", ""))(t)
	must0(a.EnqueueTask(ctx, "EX-6", "high"))(t)
	checkQueue(t, a, "alpha", "EX-3/high", "EX-6/high", "EX-1/normal", "EX-4/normal", "EX-5/normal", "EX-2/low")
	must0(a.MoveQueueBefore(ctx, "EX-5", "EX-1"))(t)
	checkQueue(t, a, "alpha", "EX-3/high", "EX-6/high", "EX-5/normal", "EX-1/normal", "EX-4/normal", "EX-2/low")
	must0(a.MoveQueueBefore(ctx, "EX-5", "EX-4"))(t)
	must0(a.SetQueuePriority(ctx, "EX-3", "normal"))(t)
	must0(a.SetQueuePriority(ctx, "EX-1", "normal"))(t)
	must0(a.store.Close())(t)
	a = New(cfg, must(store.Open(path, ""))(t), "me")
	defer a.store.Close()
	checkQueue(t, a, "alpha", "EX-6/high", "EX-1/normal", "EX-5/normal", "EX-4/normal", "EX-3/normal", "EX-2/low")
	must0(a.DequeueTask(ctx, "EX-1"))(t)
	checkQueue(t, a, "alpha", "EX-6/high", "EX-5/normal", "EX-4/normal", "EX-3/normal", "EX-2/low")
	if after := must(a.Board(ctx, false))(t).Tasks; !reflect.DeepEqual(before, after) {
		t.Fatal("queue operations changed board order or task state")
	}
}

func TestQueueIsolationAndErrors(t *testing.T) {
	ctx, a := t.Context(), newApp(t)
	must(a.ChangeProject(ctx, "new", "", "Alpha"))(t)
	must(a.ChangeProject(ctx, "new", "", "Beta"))(t)
	for key, project := range map[string]string{"EX-1": "alpha", "EX-2": "alpha", "EX-3": "beta", "EX-4": "alpha", "EX-5": ""} {
		must(a.NewProjectTask(ctx, key, key, "", project, ""))(t)
	}
	must0(a.EnqueueTask(ctx, "EX-1", ""))(t)
	must0(a.EnqueueTask(ctx, "EX-2", "high"))(t)
	must0(a.EnqueueTask(ctx, "EX-3", ""))(t)
	for name, err := range map[string]error{
		"duplicate":        a.EnqueueTask(ctx, "EX-1", "low"),
		"invalid priority": a.SetQueuePriority(ctx, "EX-1", "urgent"),
		"missing task":     a.EnqueueTask(ctx, "EX-99", ""),
		"no project":       a.EnqueueTask(ctx, "EX-5", ""),
		"not queued":       a.SetQueuePriority(ctx, "EX-4", "low"),
		"remove absent":    a.DequeueTask(ctx, "EX-4"),
		"self":             a.MoveQueueBefore(ctx, "EX-1", "EX-1"),
		"absent target":    a.MoveQueueBefore(ctx, "EX-1", "EX-4"),
		"priority":         a.MoveQueueBefore(ctx, "EX-1", "EX-2"),
		"project":          a.MoveQueueBefore(ctx, "EX-1", "EX-3"),
	} {
		if err == nil {
			t.Errorf("%s unexpectedly succeeded", name)
		}
	}
	checkQueue(t, a, "alpha", "EX-2/high", "EX-1/normal")
	checkQueue(t, a, "beta", "EX-3/normal")
}

func TestQueueLifecycle(t *testing.T) {
	ctx, a := t.Context(), newApp(t)
	must(a.ChangeProject(ctx, "new", "", "Alpha"))(t)
	must(a.ChangeProject(ctx, "new", "", "Beta"))(t)
	for _, key := range []string{"EX-1", "EX-2", "EX-3", "EX-4"} {
		must(a.NewProjectTask(ctx, key, key, "", "alpha", ""))(t)
		must0(a.EnqueueTask(ctx, key, ""))(t)
	}
	must(a.StartTask(ctx, "EX-1"))(t)
	must(a.CloseTask(ctx, "EX-2", "cancelled"))(t)
	must(a.MoveProject(ctx, "EX-3", "beta"))(t)
	must(a.AddSub(ctx, "EX-4", SubSpec{Suffix: "a", Title: "A", Route: "quick", Repo: gitRepo(t)}))(t)
	checkQueue(t, a, "alpha", "EX-4/normal")
	checkQueue(t, a, "beta")
	must(a.MoveSub(ctx, "EX-4", "a", "Dev", ""))(t)
	for _, key := range []string{"EX-1", "EX-2"} {
		if err := a.EnqueueTask(ctx, key, ""); err == nil {
			t.Errorf("queued %s outside backlog", key)
		}
	}
	must(a.ReopenTask(ctx, "EX-2"))(t)
	checkQueue(t, a, "alpha")
	must0(a.EnqueueTask(ctx, "EX-3", ""))(t)
	must(a.MoveProject(ctx, "EX-3", ""))(t)
	checkQueue(t, a, "beta")
}
