package skills

import (
	"os/exec"
	"strings"
	"testing"
)

func TestOrchestratorHiddenBlockers(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq is unavailable")
	}
	doc, err := FS.ReadFile("tq/references/orchestrator.md")
	if err != nil {
		t.Fatal(err)
	}
	_, tail, found := strings.Cut(string(doc), `tq list --project "$key" --json | jq -e --arg p "$key" '`)
	filter, _, closed := strings.Cut(tail, "'")
	if !found || !closed {
		t.Fatal("missing startup task filter")
	}
	check := `
		def summary: ` + filter + `;
		[range(1;13) | {project:$p, key:tostring, requests:[{text:"Ready?"}], subtasks:[]}]
		+ [{project:$p, key:"13", requests:[], subtasks:[{needs_me:false, start_blocked:true}]}]
		| summary as $blocked
		| (.[12].subtasks[0].start_blocked = false | summary) as $clear
		| $blocked.active == 13 and $blocked.needs_me == 12
		  and ($blocked.tasks | length) == 12 and $blocked.tasks == $clear.tasks
		  and $blocked.hidden_blocked == 1 and $clear.hidden_blocked == 0`
	if out, err := exec.Command("jq", "-ne", "--arg", "p", "demo", check).CombinedOutput(); err != nil {
		t.Fatalf("hidden blocker check failed: %v\n%s", err, out)
	}
}
