package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"go.asvdev.tech/herdr-tq/internal/app"
)

func TestTaskPrefixes(t *testing.T) {
	setup(t)
	create := func(want, title string, args ...string) {
		t.Helper()
		out := mustRun(t, append([]string{"new", title}, args...)...)
		if !strings.HasPrefix(out, want+" ") || show(t, strings.ToLower(want)).Title != title {
			t.Fatalf("want %s, got %s", want, out)
		}
	}
	create("TASK-1", "Default", "--no-project")
	path := os.Getenv("TQ_CONFIG")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	configure := func(prefix string) {
		if err := os.WriteFile(path, append([]byte("task_prefix = \""+prefix+"\"\n"), data...), 0600); err != nil {
			t.Fatal(err)
		}
	}
	configure("team_2")
	create("TEAM_2-1", "Global", "--no-project")
	mustRun(t, "project", "new", "First")
	mustRun(t, "project", "prefix", "first", "mcp")
	create("MCP-1", "Project", "--project", "first")
	create("TQ-1", "Override", "--project", "first", "--prefix", "tq")
	create("MCP-2", "Loose", "--no-project", "--prefix", "MCP")
	create("MCP-1", "Project", "--project", "first", "--prefix", "tq")
	mustRun(t, "project", "move", "MCP-1", "--no-project")
	mustRun(t, "project", "prefix", "first", "TQ")
	create("TQ-2", "Changed", "--project", "first")
	mustRun(t, "project", "prefix", "first", "--clear")
	create("TEAM_2-2", "Cleared", "--project", "first")
	if got := show(t, "MCP-1"); got.Project != "" || got.Key != "MCP-1" {
		t.Fatal(got)
	}
	if _, code := run(t, "show", "L-1"); code == 0 {
		t.Fatal("unexpected legacy alias")
	}
	for _, bad := range []string{"", "1abc", "a-b", "a/b", "a b", "a#", "_x"} {
		if _, code := run(t, "new", "Bad", "--prefix", bad); code != 2 {
			t.Fatalf("prefix %q: %d", bad, code)
		}
		if _, code := run(t, "project", "prefix", "first", bad); code != 2 {
			t.Fatalf("project prefix %q: %d", bad, code)
		}
	}
	for _, bad := range []string{"bad-key", strings.Repeat("A", 65)} {
		configure(bad)
		if _, code := run(t, "new", "Bad"); code == 0 {
			t.Fatalf("invalid task_prefix %q accepted", bad)
		}
	}
}

func TestTicketPrefixCollisions(t *testing.T) {
	setup(t)
	mustRun(t, "import", "mcp-1")
	mustRun(t, "project", "new", "Example", "--prefix", "mcp")
	mustRun(t, "new", "Local", "--project", "example")
	if got := show(t, "MCP-2"); got.Title != "Local" || got.Ticket != "" {
		t.Fatal(got)
	}
	mustRun(t, "import", "MCP-1")
	if got := show(t, "MCP-1"); got.Ticket != "MCP-1" || got.Key != "MCP-1" {
		t.Fatal(got)
	}
	for _, args := range [][]string{{"import", "mcp-2"}, {"new", "--ticket", "MCP-2"}, {"new", "--ticket", "MCP-3", "--prefix", "MCP"}} {
		if _, code := run(t, args...); code != 2 {
			t.Fatalf("%v: %d", args, code)
		}
	}
	mustRun(t, "new", "Next", "--prefix", "MCP")
	if got := show(t, "MCP-3"); got.Title != "Next" {
		t.Fatal(got)
	}
}

func TestBoardProjectPrefix(t *testing.T) {
	setup(t)
	dir := t.TempDir()
	mustRun(t, "project", "init", dir, "--name", "Demo", "--prefix", "mcp")
	mustRun(t, "project", "init", dir)
	mustRun(t, "new", "Example", "--project", "demo")
	var board app.BoardView
	if err := json.Unmarshal([]byte(mustRun(t, "board", "--json")), &board); err != nil {
		t.Fatal(err)
	}
	if len(board.Projects) != 1 || board.Projects[0].TaskPrefix != "MCP" || len(board.Tasks) != 1 || board.Tasks[0].Key != "MCP-1" {
		t.Fatal(board)
	}
	mustRun(t, "project", "rename", "demo", "--prefix", "", "--", "Renamed")
	mustRun(t, "new", "Next", "--project", "demo")
	if show(t, "TASK-1").Project != "demo" || !strings.Contains(mustRun(t, "project", "show", "demo"), dir) {
		t.Fatal("clearing prefix lost project binding")
	}
}

func TestTaskPrefixLength(t *testing.T) {
	setup(t)
	prefix := strings.Repeat("A", 64)
	mustRun(t, "project", "new", "Demo", "--prefix", prefix)
	for _, bad := range []string{prefix + "A", strings.Repeat("A", 254)} {
		for _, args := range [][]string{{"new", "Rejected", "--prefix", bad}, {"project", "prefix", "demo", bad}} {
			if out, code := run(t, args...); code != 2 || !strings.Contains(out, "64") {
				t.Errorf("%s with %d characters: exit %d, %s", args[0], len(bad), code, out)
			}
		}
	}
	mustRun(t, "new", "Boundary", "--project", "demo")
	key := prefix + "-1"
	dir := strings.TrimSpace(mustRun(t, "dir", "show", key))
	if info, err := os.Stat(dir); err != nil || !info.IsDir() || info.Name() != key {
		t.Fatalf("task directory %q: %v", dir, err)
	}
	if strings.Contains(mustRun(t, "list"), "Rejected") {
		t.Fatal("oversized prefix persisted")
	}
}
