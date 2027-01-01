package cli

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.asvdev.tech/herdr-tq/internal/agents"
)

func TestAnswerCLI(t *testing.T) {
	for _, mode := range []string{"background", "tab"} {
		t.Run(mode, func(t *testing.T) { answerWithoutSpace(t, mode) })
	}
}

func answerWithoutSpace(t *testing.T, mode string) {
	dir := setup(t)
	mustRun(t, "project", "new", "Demo")
	mustRun(t, "project", "new", "Other")
	mustRun(t, "new", "API", "--ticket", "PROJ-1", "--project", "demo")
	mustRun(t, "sub", "add", "PROJ-1", "a", "API", "--repo", clone(t))
	mustRun(t, "move", "PROJ-1/a", "Dev")
	addRequest(t, dir, "PROJ-1", "a")
	comments := fmt.Sprint(show(t, "PROJ-1").Requests[0].ID)
	db, err := sql.Open("sqlite", filepath.Join(dir, "tq.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`INSERT INTO runs (sub_id, stage, mode, agent, terminal, status, started_at)
		SELECT id, stage, ?, 'codex', 't7', 'running', '2026-12-03T10:00:00Z' FROM subtasks`, mode)
	if err != nil {
		t.Fatal(err)
	}
	ask := func(text string) int64 {
		t.Helper()
		var q struct{ Request int64 }
		if err := json.Unmarshal([]byte(mustRun(t, "ask", text, "--run", "1", "--json")), &q); err != nil {
			t.Fatal(err)
		}
		return q.Request
	}
	request := ask("Port?")
	id := fmt.Sprint(request)
	for _, args := range [][]string{
		{id, "--answer", "80"},
		{id, comments, "--project", "demo", "--answer", "80"},
		{id, "--project", "demo", "--answer", " "},
		{id, "--project", "other", "--answer", "80"},
		{comments, "--project", "demo", "--answer", "80"},
	} {
		if out, code := run(t, append([]string{"answer", "--json"}, args...)...); code != 2 || !strings.Contains(out, `"error"`) {
			t.Fatalf("%v: %s", args, out)
		}
	}
	if v := show(t, "PROJ-1"); len(v.Requests) != 2 {
		t.Fatal(v.Requests)
	}
	old := newExec
	newExec = func() agents.Executor { return agents.Herdr{} }
	t.Cleanup(func() { newExec = old })
	t.Setenv("PATH", dir)
	script := `#!/bin/sh
[ "$2" = t7 ] || exit 1
case "$1" in
get) echo '{"state":"live","foreground":{"name":"codex"},"labels":{"tq":"PROJ-1-a · API"}}' ;;
send) echo "$3" >> "$TQ_HOME/sent" ;;
*) exit 1 ;;
esac`
	writeHC := func(body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "hc"), []byte(body), 0755); err != nil {
			t.Fatal(err)
		}
	}
	writeHC(strings.Replace(script, "PROJ-1-a", "PROJ-1-b", 1))
	if out, code := run(t, "answer", id, "--project", "demo", "--answer", "80"); code == 0 {
		t.Fatalf("answered another terminal: %s", out)
	}
	writeHC(script)
	out := mustRun(t, "answer", id, "--project", "demo", "--answer", "443", "--json")
	type answerReceipt struct {
		Request int64
		Sent    bool
		Warning string
	}
	var receipt answerReceipt
	if json.Unmarshal([]byte(out), &receipt) != nil || !receipt.Sent || receipt.Request != request || receipt.Warning != "" {
		t.Fatal(out)
	}
	boardID := fmt.Sprint(ask("Host?"))
	mustRun(t, "resolve", boardID, "--answer", "example.com")
	sent, err := os.ReadFile(filepath.Join(dir, "sent"))
	if err != nil || !strings.Contains(string(sent), "#"+id+": 443") || !strings.Contains(string(sent), "#"+boardID+": example.com") {
		t.Fatalf("sent: %s, %v", sent, err)
	}
	if _, err := db.Exec(`UPDATE runs SET agent = ? WHERE id = 1`, "/opt/bin/gemini --quiet"); err != nil {
		t.Fatal(err)
	}
	customID := fmt.Sprint(ask("Protocol?"))
	for _, foreground := range []string{"codex", ""} {
		writeHC(strings.Replace(script, "codex", foreground, 1))
		if out, code := run(t, "answer", customID, "--project", "demo", "--answer", "https"); code == 0 {
			t.Fatalf("accepted foreground %q: %s", foreground, out)
		}
		if after, err := os.ReadFile(filepath.Join(dir, "sent")); err != nil || string(after) != string(sent) {
			t.Fatalf("sent to unverified foreground %q: %s, %v", foreground, after, err)
		}
	}
	writeHC(strings.Replace(script, "codex", "gemini", 1))
	mustRun(t, "answer", customID, "--project", "demo", "--answer", "https")
	if after, err := os.ReadFile(filepath.Join(dir, "sent")); err != nil || !strings.Contains(string(after), "#"+customID+": https") {
		t.Fatalf("missing answer for gemini: %s, %v", after, err)
	}
	mustRun(t, "resolve", comments)
	if v := show(t, "PROJ-1"); len(v.Requests) != 0 || v.Subtasks[0].Stage != "Dev" {
		t.Fatalf("after resolve: %+v", v)
	}

	t.Run("marker failure", func(t *testing.T) {
		jsonID, textID := ask("Timeout?"), ask("Retries?")
		// A directory fails writes even when tests run as root.
		marker := filepath.Join(dir, "changed")
		if err := os.Remove(marker); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(marker, 0755); err != nil {
			t.Fatal(err)
		}
		args := []string{"answer", fmt.Sprint(jsonID), "--project", "demo", "--answer", "30s", "--json"}
		out := mustRun(t, args...)
		var result answerReceipt
		if json.Unmarshal([]byte(out), &result) != nil || !result.Sent || result.Request != jsonID || !strings.Contains(result.Warning, "change marker file") {
			t.Fatal(out)
		}
		if out, code := run(t, args...); code == 0 || !strings.Contains(out, "already closed") {
			t.Fatalf("repeat answer: %s", out)
		}
		out = mustRun(t, "answer", fmt.Sprint(textID), "--project", "demo", "--answer", "3")
		if !strings.Contains(out, "answer sent") || !strings.Contains(out, "change marker file") {
			t.Fatal(out)
		}
		var status, answer string
		if err := db.QueryRow("SELECT status, answer FROM requests WHERE id = ?", jsonID).Scan(&status, &answer); err != nil || status != "answered" || answer != "30s" {
			t.Fatalf("saved answer: %s %q, %v", status, answer, err)
		}
		after, err := os.ReadFile(filepath.Join(dir, "sent"))
		if err != nil || strings.Count(string(after), fmt.Sprintf("#%d: 30s", jsonID)) != 1 {
			t.Fatalf("delivery count: %s, %v", after, err)
		}
	})
}
