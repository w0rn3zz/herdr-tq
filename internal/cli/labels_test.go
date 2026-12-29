package cli

import (
	"encoding/json"
	"slices"
	"testing"

	"go.asvdev.tech/herdr-tq/internal/app"
	"go.asvdev.tech/herdr-tq/internal/store"
)

func TestGlobalLabels(t *testing.T) {
	setup(t)
	mustRun(t, "new", "Loose", "--no-project")
	mustRun(t, "project", "new", "First")
	mustRun(t, "project", "new", "Second")
	mustRun(t, "new", "Other", "--project", "first")
	mustRun(t, "new", "Plain", "--project", "first")
	mustRun(t, "label", "new", "epic:spaces", "--color", "#112233")
	mustRun(t, "label", "new", "feature")
	mustRun(t, "label", "new", "unused")
	for _, key := range []string{"TASK-1", "TASK-2", "TASK-1"} {
		mustRun(t, "label", "add", key, "epic:spaces")
	}
	mustRun(t, "label", "add", "TASK-1", "feature")
	tags := show(t, "TASK-1").Tags
	if len(tags) != 2 || tags[0].Name != "epic:spaces" || tags[0].Color != "#112233" || tags[0].ID == 0 || tags[1].Name != "feature" {
		t.Fatal(tags)
	}
	var board app.BoardView
	if err := json.Unmarshal([]byte(mustRun(t, "board")), &board); err != nil {
		t.Fatal(err)
	}
	var catalog []store.Tag
	if err := json.Unmarshal([]byte(mustRun(t, "label", "list", "--json")), &catalog); err != nil {
		t.Fatal(err)
	}
	if len(catalog) != 3 || catalog[2].Name != "unused" || !slices.Equal(catalog, board.Tags) {
		t.Fatal(catalog, board.Tags)
	}
	if !slices.ContainsFunc(board.Tasks, func(task app.TaskView) bool { return task.Key == "TASK-1" && slices.Equal(task.Tags, tags) }) {
		t.Fatal(board.Tasks)
	}

	check := func(want []string, args ...string) {
		t.Helper()
		var tasks []app.TaskView
		if err := json.Unmarshal([]byte(mustRun(t, append([]string{"list", "--json"}, args...)...)), &tasks); err != nil {
			t.Fatal(err)
		}
		var keys []string
		for _, task := range tasks {
			keys = append(keys, task.Key)
			if task.Tags == nil || task.Key == "TASK-1" && !slices.Equal(task.Tags, tags) {
				t.Fatal(task)
			}
		}
		slices.Sort(keys)
		if !slices.Equal(keys, want) {
			t.Fatalf("%v: got %v, want %v", args, keys, want)
		}
	}
	check([]string{"TASK-1", "TASK-2"}, "--label", "epic:spaces")
	check(nil, "--label", "epic")
	check(nil, "--label", "Epic:spaces")
	check([]string{"TASK-1"}, "--label", "feature", "--label", "epic:spaces")
	check([]string{"TASK-1"}, "--no-project", "--label", "epic:spaces")
	check([]string{"TASK-2"}, "--project", "first", "--label", "epic:spaces")
	check(nil, "--project", "first", "--label", "feature", "--label", "epic:spaces")
	mustRun(t, "project", "move", "TASK-1", "first")
	check([]string{"TASK-1"}, "--project", "first", "--label", "epic:spaces", "--label", "feature")
	check([]string{"TASK-1", "TASK-2", "TASK-3"}, "--project", "first")
	mustRun(t, "project", "move", "TASK-1", "second")
	check([]string{"TASK-1"}, "--project", "second", "--label", "feature", "--label", "epic:spaces")
	mustRun(t, "label", "rename", "epic:spaces", "epic:rooms")
	mustRun(t, "label", "color", "epic:rooms", "#AaBBcc")
	tags[0].Name = "epic:rooms"
	tags[0].Color = "#AaBBcc"
	check([]string{"TASK-1", "TASK-2"}, "--label", "epic:rooms")
	mustRun(t, "label", "remove", "TASK-1", "feature")
	if got := show(t, "TASK-1").Tags; !slices.Equal(got, tags[:1]) {
		t.Fatal(got)
	}
	mustRun(t, "label", "delete", "epic:rooms")
	for _, key := range []string{"TASK-1", "TASK-2"} {
		if got := show(t, key).Tags; got == nil || len(got) != 0 {
			t.Fatal(key, got)
		}
	}
	if err := json.Unmarshal([]byte(mustRun(t, "label", "list", "--json")), &catalog); err != nil || len(catalog) != 2 || catalog[0].Name != "feature" {
		t.Fatal(err, catalog)
	}
}

func TestLabelErrors(t *testing.T) {
	setup(t)
	mustRun(t, "new", "Parent")
	mustRun(t, "sub", "add", "TASK-1", "api", "API", "--route", "quick", "--repo", clone(t))
	mustRun(t, "label", "new", "one")
	mustRun(t, "label", "new", "two")
	for _, args := range [][]string{
		{"new", "one"}, {"rename", "two", "one"}, {"new", " "}, {"new", "bad", "--color", "blue"}, {"color", "one", "#zzzzzz"},
		{"add", "L-1/api", "one"}, {"add", "TASK-1", "missing"}, {"delete", "missing"}, {"remove", "TASK-1"},
	} {
		if _, code := run(t, append([]string{"label"}, args...)...); code == 0 {
			t.Errorf("accepted %v", args)
		}
	}
	if got := show(t, "TASK-1").Tags; len(got) != 0 {
		t.Fatal(got)
	}
}

func TestTaskLabelJSON(t *testing.T) {
	setup(t)
	mustRun(t, "new", "Task", "--no-project")
	mustRun(t, "sub", "add", "TASK-1", "api", "API", "--route", "quick", "--repo", clone(t))
	mustRun(t, "label", "new", "feature")
	mustRun(t, "label", "add", "TASK-1", "feature")
	var task struct {
		Labels   map[string]any   `json:"labels"`
		Tags     []map[string]any `json:"tags"`
		Subtasks []map[string]any `json:"subtasks"`
	}
	if err := json.Unmarshal([]byte(mustRun(t, "show", "TASK-1", "--json")), &task); err != nil {
		t.Fatal(err)
	}
	if task.Labels == nil || len(task.Tags) != 1 || task.Tags[0]["name"] != "feature" || task.Tags[0]["color"] != "#3478FF" || task.Tags[0]["id"] == nil || len(task.Subtasks) != 1 {
		t.Fatal(task)
	}
	if _, ok := task.Subtasks[0]["tags"]; ok {
		t.Fatal("unexpected subtask tags")
	}
}
