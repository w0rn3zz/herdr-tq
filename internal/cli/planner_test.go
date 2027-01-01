package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.asvdev.tech/herdr-tq/internal/agents"
)

func TestPlannerSessionCLI(t *testing.T) {
	old := newExec
	newExec = func() agents.Executor { return agents.Herdr{} }
	t.Cleanup(func() { newExec = old })
	session := func(ref string) bool {
		t.Helper()
		var s struct {
			Task, Terminal string
			Reused         *bool
		}
		out := mustRun(t, "session", ref, "--json")
		if err := json.Unmarshal([]byte(out), &s); err != nil || s.Task != "PROJ-20" || s.Terminal != "t1" || s.Reused == nil {
			t.Fatalf("invalid session: %s", out)
		}
		return *s.Reused
	}
	if ref := os.Getenv("TQ_TEST_PLANNER_REF"); ref != "" {
		fmt.Println("reused", session(ref))
		return
	}
	dir := setup(t)
	mustRun(t, "new", "Demo", "--ticket", "PROJ-20")
	local := show(t, "PROJ-20").LocalKey
	t.Setenv("PATH", dir)
	script := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	script("herdr-app", `echo start >> "$TQ_HOME/starts"
/bin/sleep 0.1
echo '{"terminal":"t1","space":"s1"}'`)
	const live = `echo '{"state":"live","labels":{"herdr.space":"s1"}}'`
	script("hc", live)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan string, 2)
	for _, ref := range []string{local, "PROJ-20"} {
		go func() {
			cmd := exec.Command(exe, "-test.run=^"+t.Name()+"$")
			cmd.Env = append(os.Environ(), "TQ_TEST_PLANNER_REF="+ref)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Errorf("%v: %s", err, out)
			}
			results <- string(out)
		}()
	}
	both := <-results + <-results
	if !strings.Contains(both, "reused false") || !strings.Contains(both, "reused true") {
		t.Fatalf("concurrent sessions: %s", both)
	}
	checkStarts := func(want int) {
		t.Helper()
		starts, err := os.ReadFile(filepath.Join(dir, "starts"))
		if err != nil || string(starts) != strings.Repeat("start\n", want) {
			t.Errorf("want %d launches, got %q, %v", want, starts, err)
		}
	}
	for _, response := range []string{
		`echo '{"error":{"kind":"unavailable"}}' >&2
exit 1`,
		`echo '{}'`,
		`echo '{"state":"unknown","labels":{"herdr.space":"s1"}}'`,
		`echo '{"state":"live"}'`,
	} {
		script("hc", response)
		if out, code := run(t, "session", local, "--json"); code == 0 {
			t.Errorf("accepted %s: %s", response, out)
		}
		checkStarts(1)
		script("hc", live)
		if !session(local) {
			t.Errorf("lost session after %s", response)
		}
	}
	script("hc", `echo '{"error":{"kind":"not_found"}}' >&2
exit 1`)
	if session(local) {
		t.Fatal("reused missing terminal")
	}
	checkStarts(2)
}
