package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.asvdev.tech/herdr-tq/internal/agents"
	"go.asvdev.tech/herdr-tq/internal/app"
)

func TestProjectSessionCLI(t *testing.T) {
	dir := setup(t)
	old := newExec
	newExec = func() agents.Executor { return agents.Herdr{} }
	t.Cleanup(func() { newExec = old })
	mustRun(t, "project", "new", "Demo")
	t.Setenv("PATH", dir)
	script := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	session := func() app.ProjectSession {
		t.Helper()
		var s app.ProjectSession
		out := mustRun(t, "project", "session", "demo", "--json")
		if err := json.Unmarshal([]byte(out), &s); err != nil {
			t.Fatal(out)
		}
		return s
	}
	script("herdr-app", `echo '{"terminal":"t0"}'`)
	script("hc", `echo '{"address":"background"}'`)
	if _, code := run(t, "project", "session", "demo"); code == 0 {
		t.Fatal("accepted a terminal without a Space")
	}
	script("herdr-app", `[ "$2" = space.new ] || exit 1
 echo '{"terminal":"t1","space":"s1"}'`)
	if s := session(); s.Project != "demo" || s.Terminal != "t1" || s.Space != "s1" || s.Reused {
		t.Fatalf("first: %+v", s)
	}
	script("herdr-app", "exit 1")
	script("hc", `echo '{"state":"live","labels":{"herdr.space":"s1"}}'`)
	if s := session(); !s.Reused || s.Terminal != "t1" {
		t.Fatalf("reuse: %+v", s)
	}
	script("hc", `echo '{"error":{"kind":"not_found"}}' >&2
 exit 1`)
	script("herdr-app", `echo '{"terminal":"t2","space":"s2"}'`)
	if s := session(); s.Reused || s.Space != "s2" || s.Terminal != "t2" {
		t.Fatalf("after close: %+v", s)
	}
	script("hc", `echo '{"error":{"kind":"unavailable"}}' >&2
 exit 1`)
	if _, code := run(t, "project", "session", "demo"); code == 0 {
		t.Fatal("started during outage")
	}
}

func TestConcurrentProjectSessionsShareClaudeConfig(t *testing.T) {
	if key := os.Getenv("TQ_TEST_SESSION_PROJECT"); key != "" {
		newExec = func() agents.Executor { return agents.Herdr{} }
		mustRun(t, "project", "session", key, "--json")
		return
	}
	dir := setup(t)
	keys := []string{"alpha", "beta"}
	for _, key := range keys {
		mustRun(t, "project", "new", key)
	}
	config := filepath.Join(os.Getenv("CLAUDE_CONFIG_DIR"), ".claude.json")
	// Keep the read-modify-write window wide enough for both processes to overlap.
	data := `{"notes":"` + strings.Repeat("x", 1<<20) + `"}`
	if err := os.WriteFile(config, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	script := `#!/bin/sh
printf '{"terminal":"t-%s","space":"s-%s"}' "$TQ_TEST_SESSION_PROJECT" "$TQ_TEST_SESSION_PROJECT"
`
	if err := os.WriteFile(filepath.Join(dir, "herdr-app"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	done := make(chan error, len(keys))
	for _, key := range keys {
		go func() {
			cmd := exec.Command(exe, "-test.run=^"+t.Name()+"$")
			cmd.Env = append(os.Environ(), "TQ_TEST_SESSION_PROJECT="+key)
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			done <- cmd.Run()
		}()
	}
	for range keys {
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	for _, key := range keys {
		if !agents.TrustedIn(config, filepath.Join(dir, ".herdr", "tq", "projects", key)) {
			t.Errorf("missing trust for %s", key)
		}
	}
}
