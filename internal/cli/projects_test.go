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

func TestProjectFolderOwnership(t *testing.T) {
	setup(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(root, "nested")
	clone := filepath.Join(child, "service")
	if err := exec.Command("git", "init", "-q", clone).Run(); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)
	mustRun(t, "project", "new", "Parent", "--path", ".")
	mustRun(t, "new", "Root")
	mustRun(t, "project", "new", "Nested", "--path", child)
	if _, code := run(t, "project", "new", "Duplicate", "--path", child); code == 0 {
		t.Fatal("duplicate path")
	}
	mustRun(t, "project", "new", "Manual")
	t.Chdir(clone)
	mustRun(t, "new", "Nearest")
	mustRun(t, "project", "repo", "add", "manual", ".")
	mustRun(t, "new", "Linked")
	mustRun(t, "new", "Explicit", "--project", "parent")
	mustRun(t, "new", "Loose", "--no-project")
	if got := mustRun(t, "project", "repos", "nested"); got != "" {
		t.Fatalf("double ownership: %s", got)
	}
	mustRun(t, "project", "repo", "remove", "manual", ".")
	mustRun(t, "project", "path", "nested", "--clear")
	mustRun(t, "new", "Fallback")
	mustRun(t, "project", "path", "parent", "--clear")
	if got := mustRun(t, "project", "current", "--json"); got != "null\n" {
		t.Fatal(got)
	}
	for k, want := range map[string]string{"1": "parent", "2": "nested", "3": "manual", "4": "parent", "5": "", "6": "parent"} {
		if got := show(t, k).Project; got != want {
			t.Errorf("%s: got %q want %q", k, got, want)
		}
	}
}

func TestProjectDiscoveryAndShortNames(t *testing.T) {
	setup(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mustRun(t, "project", "new", "Demo")
	mustRun(t, "project", "path", "demo", root)
	mustRun(t, "new", "Task", "--project", "demo")
	initRepo := func(rel string) string {
		path := filepath.Join(root, rel)
		if err := exec.Command("git", "init", "-q", path).Run(); err != nil {
			t.Fatal(err)
		}
		return path
	}
	api := initRepo("services/api")
	web := initRepo("web")
	mustRun(t, "sub", "add", "1", "code", "Build", "--repo", "api")
	if got := show(t, "1").Subtasks[0].Repo; got != api {
		t.Fatal(got)
	}
	mustRun(t, "sub", "update", "1/code", "--repo", "web")
	if got := show(t, "1").Subtasks[0].Repo; got != web {
		t.Fatal(got)
	}
	initRepo("other/api")
	if _, code := run(t, "sub", "update", "1/code", "--repo", "api"); code == 0 {
		t.Fatal("ambiguous name")
	}
	if _, code := run(t, "sub", "add", "1", "missing", "Test", "--repo", "unknown"); code == 0 {
		t.Fatal("missing name")
	}
	var summary projectSummary
	if err := json.Unmarshal([]byte(mustRun(t, "project", "show", "demo", "--json")), &summary); err != nil || len(summary.Repos) != 3 || summary.Active != 1 || summary.Path != root {
		t.Fatalf("%+v %v", summary, err)
	}
	mustRun(t, "sub", "update", "1/code", "--repo", api)
}
