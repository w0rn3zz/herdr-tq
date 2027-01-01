package cli

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

func TestQueueCommands(t *testing.T) {
	setup(t)
	mustRun(t, "project", "new", "Alpha")
	for _, title := range []string{"First", "Second", "Third"} {
		mustRun(t, "new", title, "--project", "alpha")
	}
	mustRun(t, "sub", "add", "TASK-1", "api", "API", "--repo", clone(t))
	before := mustRun(t, "list", "--json")
	list := func() string {
		t.Helper()
		return mustRun(t, "queue", "list", "--project", "alpha", "--json")
	}
	if got := strings.TrimSpace(list()); got != "[]" {
		t.Fatal(got)
	}
	change := func(op, task string, args ...string) {
		t.Helper()
		out := mustRun(t, append([]string{"queue", op, task, "--json"}, args...)...)
		var receipt struct {
			Task   string
			Queued *bool
		}
		if json.Unmarshal([]byte(out), &receipt) != nil || receipt.Task != task || receipt.Queued == nil || *receipt.Queued != (op != "remove") {
			t.Fatalf("%s: %s", op, out)
		}
	}
	change("add", "TASK-1")
	change("add", "TASK-2", "--priority", "low")
	change("add", "TASK-3", "--priority", "high")
	if got := mustRun(t, "queue", "list", "--project", "alpha"); got != "1\thigh\tTASK-3\tThird\n2\tnormal\tTASK-1\tFirst\n3\tlow\tTASK-2\tSecond\n" {
		t.Fatal(got)
	}
	change("priority", "TASK-2", "normal")
	change("move", "TASK-2", "--before", "TASK-1")
	change("remove", "TASK-3")
	var rows []struct {
		Position             int
		TaskID               int64 `json:"task_id"`
		Key, Title, Priority string
	}
	out := list()
	if json.Unmarshal([]byte(out), &rows) != nil || len(rows) != 2 {
		t.Fatal(out)
	}
	for i, key := range []string{"TASK-2", "TASK-1"} {
		row := rows[i]
		if row.Position != i+1 || row.Key != key || row.Priority != "normal" || show(t, strconv.FormatInt(row.TaskID, 10)).Key != key || row.Title != show(t, key).Title {
			t.Fatal(out)
		}
	}
	if after := mustRun(t, "list", "--json"); after != before {
		t.Fatalf("queue changed task state:\n%s", after)
	}
}

func TestQueueErrors(t *testing.T) {
	setup(t)
	for _, project := range []string{"alpha", "beta"} {
		mustRun(t, "project", "new", project)
	}
	for i, project := range []string{"alpha", "alpha", "beta", "alpha"} {
		mustRun(t, "new", "Example "+strconv.Itoa(i), "--project", project)
	}
	mustRun(t, "queue", "add", "TASK-1")
	mustRun(t, "queue", "add", "TASK-2", "--priority", "high")
	mustRun(t, "queue", "add", "TASK-3")
	for _, tc := range []struct{ args, message string }{
		{"list", "usage: tq queue list --project KEY"},
		{"move TASK-1", "usage: tq queue move <task> --before OTHER"},
		{"move TASK-1 --before TASK-1", "before itself"},
		{"move TASK-1 --before TASK-2", "same project and priority"},
		{"move TASK-1 --before TASK-3", "same project and priority"},
		{"move TASK-1 --before TASK-4", "TASK-4 is not queued"},
		{"priority TASK-1 urgent", "expected high, normal or low"},
		{"remove TASK-1 extra", "usage: tq queue remove"},
	} {
		out, code := run(t, strings.Fields("queue "+tc.args+" --json")...)
		var reply struct {
			Error struct{ Code, Message string }
		}
		if code != 2 || json.Unmarshal([]byte(out), &reply) != nil || reply.Error.Code != "usage" || !strings.Contains(reply.Error.Message, tc.message) {
			t.Errorf("%s: exit %d, %s", tc.args, code, out)
		}
	}
}
