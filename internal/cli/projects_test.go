package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"go.asvdev.tech/herdr-tq/internal/app"
)

func TestProjectsAndLooseTasks(t *testing.T) {
	setup(t)
	mustRun(t, "project", "new", "First Project", "--json")
	mustRun(t, "new", "Fix", "--no-project")
	mustRun(t, "new", "Fix", "--project", "first-project")
	mustRun(t, "new", "Fix", "--project", "First Project")
	mustRun(t, "project", "rename", "first-project", "Next")
	mustRun(t, "project", "color", "first-project", "#0987ab")
	if _, code := run(t, "project", "move", "L-1", "first-project"); code == 0 {
		t.Fatal("duplicate move succeeded")
	}
	for _, args := range [][]string{{"--project", "Next"}, {"--no-project"}} {
		var tasks []app.TaskView
		if err := json.Unmarshal([]byte(mustRun(t, append([]string{"list", "--json"}, args...)...)), &tasks); err != nil || len(tasks) != 1 {
			t.Fatalf("filter %v: %v %v", args, tasks, err)
		}
	}
	mustRun(t, "rename", "L-1", "Other")
	before := show(t, "L-1")
	mustRun(t, "project", "move", "L-1", "Next")
	mustRun(t, "project", "archive", "first-project")
	after := show(t, "L-1")
	if before.Profile != after.Profile || after.Project != "first-project" {
		t.Fatal(after)
	}
	if _, code := run(t, "new", "Other", "--project", "Next"); code == 0 {
		t.Fatal("assigned archived project")
	}
	mustRun(t, "project", "restore", "first-project")
	mustRun(t, "project", "move", "L-1", "--no-project")
	if show(t, "L-1").Project != "" {
		t.Fatal("expected a loose task")
	}
}

func TestProjectInference(t *testing.T) {
	setup(t)
	dir := t.TempDir()
	if err := exec.Command("git", "init", "-q", dir).Run(); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "pkg")
	if err := os.Mkdir(sub, 0755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(sub)
	mustRun(t, "project", "new", "One")
	mustRun(t, "project", "new", "Two")
	mustRun(t, "project", "repo", "add", "one", dir)
	if _, code := run(t, "project", "repo", "add", "two", sub); code == 0 {
		t.Fatal("ambiguous repository")
	}
	mustRun(t, "new", "Auto")
	mustRun(t, "new", "Explicit", "--project", "two")
	mustRun(t, "new", "Loose", "--no-project")
	mustRun(t, "project", "repo", "remove", "one", dir)
	mustRun(t, "new", "Detached")
	for ref, want := range map[string]string{"1": "one", "2": "two", "3": "", "4": ""} {
		if got := show(t, ref).Project; got != want {
			t.Errorf("%s: got %q want %q", ref, got, want)
		}
	}
}
