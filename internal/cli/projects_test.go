package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.asvdev.tech/herdr-tq/internal/app"
	"go.asvdev.tech/herdr-tq/internal/store"
)

func TestProjectsAndLooseTasks(t *testing.T) {
	setup(t)
	mustRun(t, "project", "new", "First Project", "--json")
	mustRun(t, "new", "Fix", "--no-project")
	mustRun(t, "new", "Fix", "--project", "first-project")
	mustRun(t, "new", "Fix", "--project", "First Project")
	mustRun(t, "project", "rename", "first-project", "Next")
	mustRun(t, "project", "color", "first-project", "#0987ab")
	if _, code := run(t, "project", "move", "TASK-1", "first-project"); code == 0 {
		t.Fatal("duplicate move succeeded")
	}
	for _, args := range [][]string{{"--project", "Next"}, {"--no-project"}} {
		var tasks []app.TaskView
		if err := json.Unmarshal([]byte(mustRun(t, append([]string{"list", "--json"}, args...)...)), &tasks); err != nil || len(tasks) != 1 {
			t.Fatalf("filter %v: %v %v", args, tasks, err)
		}
	}
	mustRun(t, "rename", "TASK-1", "Other")
	before := show(t, "TASK-1")
	mustRun(t, "project", "move", "TASK-1", "Next")
	mustRun(t, "project", "archive", "first-project")
	after := show(t, "TASK-1")
	if before.Profile != after.Profile || after.Project != "first-project" {
		t.Fatal(after)
	}
	if _, code := run(t, "new", "Other", "--project", "Next"); code == 0 {
		t.Fatal("assigned archived project")
	}
	mustRun(t, "project", "restore", "first-project")
	mustRun(t, "project", "move", "TASK-1", "--no-project")
	if show(t, "TASK-1").Project != "" {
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

func TestInitProjectWithoutGit(t *testing.T) {
	setup(t)
	root := filepath.Join(t.TempDir(), "Course")
	mustRun(t, "project", "init", root, "--template", "university")
	t.Chdir(root)
	mustRun(t, "new", "Report")
	if show(t, "TASK-1").Project != "course" {
		t.Fatal("missing inferred project")
	}
	if _, err := os.Stat(".tq"); !os.IsNotExist(err) {
		t.Fatal("unexpected .tq")
	}
	path := filepath.Join(root, "AGENTS.md")
	if err := os.WriteFile(path, []byte("Keep me"), 0600); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "project", "init")
	mustRun(t, "project", "detach")
	if body, err := os.ReadFile(path); err != nil || string(body) != "Keep me" {
		t.Fatal(string(body), err)
	}
	if _, err := os.Stat(".git"); !os.IsNotExist(err) {
		t.Fatal("unexpected repository")
	}
	if show(t, "TASK-1").Project != "course" {
		t.Fatal("lost task history")
	}
}

func TestInitProjectRootGitAndContext(t *testing.T) {
	setup(t)
	root := filepath.Join(t.TempDir(), "Demo")
	mustRun(t, "project", "init", root, "--template", "fullstack")
	t.Chdir(root)
	if out, err := exec.Command("git", "status", "--porcelain").CombinedOutput(); err != nil || len(out) != 0 {
		t.Fatal(string(out), err)
	}
	if _, err := os.Stat(".tq"); !os.IsNotExist(err) {
		t.Fatal("unexpected .tq")
	}
	if body, err := os.ReadFile(".git/info/exclude"); err != nil || strings.Contains(string(body), ".tq") {
		t.Fatal(string(body), err)
	}
}

func TestProjectInstructions(t *testing.T) {
	for _, kind := range []string{"new", "existing"} {
		t.Run(kind, func(t *testing.T) {
			setup(t)
			root := filepath.Join(t.TempDir(), "Demo")
			if err := exec.Command("git", "init", "-q", root).Run(); err != nil {
				t.Fatal(err)
			}
			t.Chdir(root)
			original := map[string]string{".git/info/exclude": "local\n"}
			if kind == "existing" {
				mustRun(t, "project", "new", "Demo", "--path", root)
				if err := os.MkdirAll(".tq/skills", 0755); err != nil {
					t.Fatal(err)
				}
				original[".git/info/exclude"] += "/.tq/\n"
				original[".tq/CONTEXT.md"] = "old index"
				original[".tq/rules.md"] = "old rules"
				original[".tq/skills/example"] = "old skill"
			}
			for path, body := range original {
				if err := os.WriteFile(path, []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if kind == "new" {
				mustRun(t, "project", "init", "--name", "Demo", "--", root)
			}
			if got := strings.TrimSpace(mustRun(t, "project", "context", "--json")); got != "[]" {
				t.Fatal(got)
			}
			if out, code := run(t, "project", "context", "demo", "--edit"); code == 0 || !strings.Contains(out, "AGENTS.md or CLAUDE.md") {
				t.Fatal(out)
			}
			for _, name := range []string{"CLAUDE.md", "AGENTS.md"} {
				original[name] = "private"
				if err := os.WriteFile(name, []byte(original[name]), 0600); err != nil {
					t.Fatal(err)
				}
				var files []app.ContextFile
				out := mustRun(t, "project", "context", "--json")
				if err := json.Unmarshal([]byte(out), &files); err != nil || len(files) == 0 || filepath.Base(files[0].Path) != name || filepath.Base(files[len(files)-1].Path) != "CLAUDE.md" {
					t.Fatal(out, err)
				}
			}
			mustRun(t, "project", "init")
			for path, want := range original {
				if got, err := os.ReadFile(path); err != nil || string(got) != want {
					t.Fatal(path, string(got), err)
				}
			}
			if kind == "new" {
				if _, err := os.Stat(".tq"); !os.IsNotExist(err) {
					t.Fatal("unexpected .tq")
				}
			}
		})
	}
}

func TestRejectLegacyTemplate(t *testing.T) {
	for _, path := range []string{"CONTEXT.md", "rules.md", "skills/example", "files/.tq/rules.md", "files/sub/.TQ/example"} {
		t.Run(path, func(t *testing.T) {
			file := filepath.Join(setup(t), "templates", "old", path)
			if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte("legacy"), 0600); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(t.TempDir(), "Demo")
			out, code := run(t, "project", "init", target, "--template", "old")
			if code == 0 || (!strings.HasPrefix(path, "files/") && !strings.Contains(out, "skills to the profile")) {
				t.Fatal(out)
			}
			if _, err := os.Stat(target); !os.IsNotExist(err) {
				t.Fatal("created target before validating template")
			}
		})
	}
}

func TestInitProjectTemplate(t *testing.T) {
	cfg := setup(t)
	template := filepath.Join(cfg, "templates", "demo")
	if err := os.MkdirAll(filepath.Join(template, "files", "docs"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(template, "files", "docs", "intro.md"), []byte("intro"), 0600); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.Symlink(".", filepath.Join(root, "docs")); err != nil {
		t.Fatal(err)
	}
	if _, code := run(t, "project", "init", root, "--template", "demo"); code == 0 {
		t.Fatal("followed symlink")
	}
	if got := strings.TrimSpace(mustRun(t, "project", "list", "--json")); got != "[]" {
		t.Fatal(got)
	}
	target := filepath.Join(t.TempDir(), "Demo")
	mustRun(t, "project", "init", target, "--template", "demo")
	if _, err := os.Stat(filepath.Join(target, ".tq")); !os.IsNotExist(err) {
		t.Fatal("unexpected .tq")
	}
	if body, err := os.ReadFile(filepath.Join(target, "docs", "intro.md")); err != nil || string(body) != "intro" {
		t.Fatal(err, string(body))
	}
}

func TestInitRejectsDisposableWorktree(t *testing.T) {
	setup(t)
	root := filepath.Join(t.TempDir(), "Code")
	mustRun(t, "project", "init", root, "--template", "fullstack")
	linked := filepath.Join(t.TempDir(), "scratch")
	for _, args := range [][]string{{"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-q", "--allow-empty", "-m", "init"}, {"worktree", "add", "-q", "-b", "test", linked}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, args...)...).CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
	}
	t.Chdir(linked)
	if _, code := run(t, "project", "init"); code == 0 {
		t.Fatal("bound a disposable folder")
	}
	if _, err := os.Stat(".tq"); !os.IsNotExist(err) {
		t.Fatal("unexpected context in a worktree")
	}
	mustRun(t, "new", "Fix")
	if got := show(t, "TASK-1").Project; got != "code" {
		t.Fatal(got)
	}
}

func TestTemplateDefaultsAndExplicitOverrides(t *testing.T) {
	cfg := setup(t)
	template := filepath.Join(cfg, "templates", "reports")
	if err := os.MkdirAll(template, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(template, "template.toml"), []byte("profile = \"personal\"\nroute = \"notes\"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "Reports")
	mustRun(t, "project", "init", dir, "--template", "reports")
	t.Chdir(dir)
	mustRun(t, "project", "init")
	mustRun(t, "new", "Report")
	mustRun(t, "sub", "add", "TASK-1", "draft", "Draft")
	if got := show(t, "TASK-1"); got.Profile != "personal" || got.Subtasks[0].Route != "notes" {
		t.Fatal(got)
	}
	mustRun(t, "new", "Review", "--profile", "work")
	mustRun(t, "sub", "add", "TASK-2", "draft", "Review", "--route", "approval")
	if got := show(t, "TASK-2"); got.Profile != "work" || got.Subtasks[0].Route != "approval" {
		t.Fatal(got)
	}
	mustRun(t, "project", "template", "save", "copies")
	mustRun(t, "project", "init", filepath.Join(t.TempDir(), "Copy"), "--template", "copies")
	mustRun(t, "new", "Another", "--project", "copy")
	if got := show(t, "TASK-3"); got.Profile != "personal" {
		t.Fatal(got)
	}
}

func TestProjectDecisions(t *testing.T) {
	setup(t)
	mustRun(t, "project", "new", "Alpha Team")
	mustRun(t, "project", "new", "Beta")
	list := func(key string) string {
		t.Helper()
		return strings.TrimSpace(mustRun(t, "project", "decision", "list", key, "--json"))
	}
	if got := list("alpha-team"); got != "[]" {
		t.Fatal(got)
	}
	for _, args := range [][]string{
		{"add", "missing", "unknown"}, {"list", "missing"}, {"list"}, {"add", "alpha-team"},
		{"add", "alpha-team", " "}, {"add", "alpha-team", "user: one\nagent: two"},
		{"add", "alpha-team", strings.Repeat("x", 501)}, {"list", "alpha-team", "extra"},
	} {
		if _, code := run(t, append([]string{"project", "decision"}, args...)...); code == 0 {
			t.Fatalf("accepted %q", args)
		}
	}
	mustRun(t, "new", "Unplanned work", "--project", "alpha-team")
	before := mustRun(t, "list", "--project", "alpha-team", "--json")
	first := mustRun(t, "project", "decision", "add", "alpha-team", "  Keep SQLite  ", "--json")
	mustRun(t, "project", "decision", "add", "beta", "Separate release")
	mustRun(t, "project", "rename", "alpha-team", "Renamed")
	mustRun(t, "project", "decision", "add", "alpha-team", "Ship Friday")
	var saved store.ProjectDecision
	var got []store.ProjectDecision
	if json.Unmarshal([]byte(first), &saved) != nil || saved.Project != "alpha-team" || saved.Text != "Keep SQLite" || saved.CreatedAt.IsZero() {
		t.Fatal(first)
	}
	if err := json.Unmarshal([]byte(list("alpha-team")), &got); err != nil || len(got) != 2 || got[0] != saved || got[1].Text != "Ship Friday" {
		t.Fatalf("journal: %+v, %v", got, err)
	}
	if strings.Contains(list("beta"), "SQLite") || !strings.Contains(list("beta"), "Separate release") {
		t.Fatal("wrong project journal")
	}
	if after := mustRun(t, "list", "--project", "alpha-team", "--json"); before != after {
		t.Fatalf("tasks changed: %s", after)
	}
}
