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
	if _, code := run(t, "project", "session", "demo"); code == 0 {
		t.Fatal("retried an uncertain launch")
	}
	mustRun(t, "project", "session", "demo", "clear-pending")
	if s := session(); s.Project != "demo" || s.Terminal != "t1" || s.Space != "s1" || s.Reused {
		t.Fatalf("first: %+v", s)
	}
	script("herdr-app", "exit 1")
	script("hc", `echo '{"state":"live","foreground":{"name":"claude"},"labels":{"herdr.space":"s1"}}'`)
	if s := session(); !s.Reused || s.Terminal != "t1" {
		t.Fatalf("reuse: %+v", s)
	}
	script("hc", `if [ "$2" = t2 ]; then
 echo '{"state":"live","turn":1,"foreground":{"name":"claude"},"labels":{"herdr.space":"s2"}}'
 exit 0
 fi
 echo '{"error":{"kind":"not_found"}}' >&2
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

func setupCodexResume(t *testing.T) (func(string) string, string) {
	t.Helper()
	dir := setup(t)
	old := newExec
	newExec = func() agents.Executor { return agents.Herdr{} }
	t.Cleanup(func() { newExec = old })
	config := os.Getenv("TQ_CONFIG")
	data, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config, []byte(strings.ReplaceAll(string(data), `agent = "claude"`, `agent = "codex"`)), 0600); err != nil {
		t.Fatal(err)
	}
	mustRun(t, "project", "new", "Demo")
	t.Setenv("PATH", dir)
	t.Setenv("FAIL_ONCE", "")
	t.Setenv("TQ_TEST_T2_ERROR", "")
	t.Setenv("TQ_TEST_READ_MISSING", "")
	t.Setenv("CODEX_THREAD_ID", "01a00000-0000-7000-8000-000000000001")
	for name, script := range map[string]string{
		"herdr-app": `
 for i in 1 2 3; do
   [ -f "$TQ_HOME/start$i" ] && continue
   printf '%s\n' "$@" > "$TQ_HOME/start$i"
   printf '{"terminal":"t%s","space":"s%s"}' "$i" "$i"
   exit 0
 done
 exit 1`,
		"hc": `
 if [ "$2" = t2 ] && [ "$1" = "$FAIL_ONCE" ] && [ ! -f "$TQ_HOME/failed" ]; then
   : > "$TQ_HOME/failed"
   echo unavailable >&2
   exit 1
 fi
 case "$1 $2" in
 "get t1") echo '{"error":{"kind":"not_found"}}' >&2; exit 1 ;;
 "get t2")
   if [ -n "$TQ_TEST_T2_ERROR" ]; then
     printf '{"error":{"kind":"%s"}}' "$TQ_TEST_T2_ERROR" >&2
     exit 1
   fi
   if [ "$FAIL_ONCE" = get ]; then
     if [ "$CONFIRMED" = yes ]; then turn=1
     elif [ -f "$TQ_HOME/polled" ]; then echo unavailable >&2; exit 1
     else : > "$TQ_HOME/polled"; turn=0
     fi
     printf '{"state":"live","turn":%s,"foreground":{"name":"codex"},"labels":{"herdr.space":"s2"}}' "$turn"
     exit 0
   fi
   echo '{"state":"live","turn":0,"foreground":{"name":"zsh"},"labels":{"herdr.space":"s2"}}' ;;
 "read t2")
   if [ "$TQ_TEST_READ_MISSING" = yes ]; then echo '{"error":{"kind":"not_found"}}' >&2; exit 1; fi
   printf '{"text":"ERROR: No saved session found with ID %s. Run codex resume without an ID"}' "$CODEX_THREAD_ID" ;;
 "get t3") echo '{"state":"live","turn":1,"foreground":{"name":"codex"},"labels":{"herdr.space":"s3"}}' ;;
 *) exit 1 ;;
 esac`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script), 0755); err != nil {
			t.Fatal(err)
		}
	}
	start := func(n string) string {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(dir, "start"+n))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	mustRun(t, "project", "session", "demo")
	_, tail, ok := strings.Cut(start("1"), "session demo bind ")
	if !ok {
		t.Fatal("missing registration")
	}
	nonce, _, _ := strings.Cut(tail, "`")
	mustRun(t, "project", "session", "demo", "bind", nonce)
	return start, nonce
}

func TestCodexProjectResumeCLI(t *testing.T) {
	start, nonce := setupCodexResume(t)
	mustRun(t, "project", "session", "demo")
	if !strings.Contains(start("2"), `"resume","`+os.Getenv("CODEX_THREAD_ID")+`"`) || !strings.Contains(start("3"), "history is unavailable") || strings.Contains(start("3"), os.Getenv("CODEX_THREAD_ID")) {
		t.Fatal("expected one exact resume followed by recovery")
	}
	if out := mustRun(t, "project", "session", "demo", "--json"); !strings.Contains(out, `"t3"`) {
		t.Fatal(out)
	}
	if _, code := run(t, "project", "session", "demo", "bind", nonce); code == 0 {
		t.Fatal("accepted a stale thread")
	}
}

func TestCodexResumeRetryRead(t *testing.T) {
	start, _ := setupCodexResume(t)
	t.Setenv("FAIL_ONCE", "read")
	if out, code := run(t, "project", "session", "demo"); code == 0 || !strings.Contains(out, "unavailable") {
		t.Fatal(out)
	}
	t.Setenv("TQ_TEST_READ_MISSING", "yes")
	if out, code := run(t, "project", "session", "demo"); code == 0 {
		t.Fatalf("assumed terminal loss from hc read: %s", out)
	}
	t.Setenv("TQ_TEST_READ_MISSING", "")
	for range 2 {
		if out := mustRun(t, "project", "session", "demo", "--json"); !strings.Contains(out, `"t3"`) {
			t.Fatal(out)
		}
	}
	if !strings.Contains(start("3"), "history is unavailable") || strings.Contains(start("3"), `"resume"`) {
		t.Fatal("expected a single fresh recovery")
	}
}

func TestCodexResumeRetryGet(t *testing.T) {
	setupCodexResume(t)
	t.Setenv("FAIL_ONCE", "get")
	t.Setenv("CONFIRMED", "no")
	for range 2 {
		if out, code := run(t, "project", "session", "demo"); code == 0 || !strings.Contains(out, "unavailable") {
			t.Fatalf("unverified resume: %s", out)
		}
	}
	t.Setenv("CONFIRMED", "yes")
	var result app.ProjectSession
	out := mustRun(t, "project", "session", "demo", "--json")
	if json.Unmarshal([]byte(out), &result) != nil || !result.Reused || result.Terminal != "t2" {
		t.Fatal(out)
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("TQ_HOME"), "start3")); !os.IsNotExist(err) {
		t.Fatal("unexpected launch")
	}
}

func TestCodexResumeTerminalDisappears(t *testing.T) {
	start, _ := setupCodexResume(t)
	t.Setenv("FAIL_ONCE", "get")
	t.Setenv("TQ_TEST_T2_ERROR", "unavailable")
	for range 2 {
		if out, code := run(t, "project", "session", "demo"); code == 0 || !strings.Contains(out, "unavailable") {
			t.Fatalf("expected outage: %s", out)
		}
	}
	if _, err := os.Stat(filepath.Join(os.Getenv("TQ_HOME"), "start3")); !os.IsNotExist(err) {
		t.Fatal("launched during outage")
	}
	t.Setenv("TQ_TEST_T2_ERROR", "not_found")
	for _, reused := range []bool{false, true} {
		var session app.ProjectSession
		out := mustRun(t, "project", "session", "demo", "--json")
		if json.Unmarshal([]byte(out), &session) != nil || session.Terminal != "t3" || session.Reused != reused {
			t.Fatal(out)
		}
	}
	for _, n := range []string{"2", "3"} {
		if !strings.Contains(start(n), `"resume","`+os.Getenv("CODEX_THREAD_ID")+`"`) || strings.Contains(start(n), "history is unavailable") {
			t.Fatalf("expected exact resume in t%s", n)
		}
	}
}
