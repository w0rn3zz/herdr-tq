package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.asvdev.tech/herdr-tq/internal/app"
)

func TestTaskArchive(t *testing.T) {
	setup(t)
	mustRun(t, "project", "new", "Example")
	for _, key := range []string{"PROJ-1", "PROJ-2", "PROJ-3", "PROJ-4"} {
		mustRun(t, "new", key, "--ticket", key, "--project", "example")
		if key != "PROJ-4" {
			mustRun(t, "close", key, "--reason", "finished")
		}
	}
	dir := strings.TrimSpace(mustRun(t, "dir", "show", "PROJ-1"))
	file := filepath.Join(dir, "note")
	if err := os.WriteFile(file, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	out := mustRun(t, "archive", "PROJ-1", "PROJ-2", "proj-1", "--json")
	var result struct {
		Keys     []string
		Archived bool
	}
	if err := json.Unmarshal([]byte(out), &result); err != nil || !result.Archived || strings.Join(result.Keys, ",") != "PROJ-1,PROJ-2" {
		t.Fatal(out)
	}
	checkBoard := func(flag string, want ...string) {
		t.Helper()
		var b app.BoardView
		if err := json.Unmarshal([]byte(mustRun(t, "board", flag)), &b); err != nil {
			t.Fatal(err)
		}
		if len(b.Tasks) != len(want) {
			t.Fatalf("%s: %+v", flag, b.Tasks)
		}
		for _, v := range b.Tasks {
			if v.Archived != (flag == "--archived") || v.Project != "example" || (v.Key != "PROJ-4" && v.Status != "done") || (v.Key == "PROJ-4" && v.Status != "backlog") {
				t.Fatalf("%s: %+v", flag, v)
			}
			if !slices.Contains(want, v.Key) {
				t.Fatalf("unexpected task %s", v.Key)
			}
		}
	}
	checkBoard("--all", "PROJ-3", "PROJ-4")
	checkBoard("--archived", "PROJ-1", "PROJ-2")
	if out := mustRun(t, "list", "--archived", "--project", "example"); !strings.Contains(out, "PROJ-1") || strings.Contains(out, "PROJ-3") {
		t.Fatal(out)
	}
	if _, code := run(t, "reopen", "PROJ-1"); code == 0 {
		t.Fatal("reopened archived task")
	}
	mustRun(t, "restore", "PROJ-1")
	checkBoard("--all", "PROJ-1", "PROJ-3", "PROJ-4")
	checkBoard("--archived", "PROJ-2")
	if data, err := os.ReadFile(file); err != nil || string(data) != "keep" {
		t.Fatalf("missing artifact: %v", err)
	}
	log := mustRun(t, "log", "PROJ-1", "--json")
	for _, event := range []string{"task.created", "task.closed", "task.archived", "task.restored"} {
		if strings.Count(log, event) != 1 {
			t.Fatal(log)
		}
	}
}

func TestArchiveRollback(t *testing.T) {
	setup(t)
	for _, key := range []string{"PROJ-1", "PROJ-2", "PROJ-3"} {
		mustRun(t, "new", key, "--ticket", key)
		mustRun(t, "close", key, "--reason", "finished")
	}
	mustRun(t, "board", "--all")
	mustRun(t, "reopen", "PROJ-2")
	mustRun(t, "archive", "PROJ-3")
	for _, key := range []string{"PROJ-2", "PROJ-3", "PROJ-99"} {
		out, code := run(t, "archive", "PROJ-1", key, "--json")
		if code == 0 || !strings.Contains(out, key) || !json.Valid([]byte(out)) {
			t.Fatal(out)
		}
		if show(t, "PROJ-1").Archived || strings.Contains(mustRun(t, "log", "PROJ-1", "--json"), "task.archived") {
			t.Fatal("partial archive")
		}
	}
	if _, code := run(t, "restore", "PROJ-3", "PROJ-1"); code == 0 || !show(t, "PROJ-3").Archived {
		t.Fatal("partial restore")
	}
	for _, args := range [][]string{{"archive"}, {"archive", "--all"}, {"archive", "1"}, {"restore"}, {"board", "--all", "--archived"}} {
		if _, code := run(t, args...); code == 0 {
			t.Fatalf("accepted %v", args)
		}
	}
}
