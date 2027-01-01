package skills

import (
	"os/exec"
	"strings"
	"testing"
)

func orchestratorFilter(t *testing.T, command string) string {
	t.Helper()
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq is unavailable")
	}
	doc, err := FS.ReadFile("tq/references/orchestrator.md")
	if err != nil {
		t.Fatal(err)
	}
	_, tail, found := strings.Cut(string(doc), command+" '")
	filter, _, closed := strings.Cut(tail, "'")
	if !found || !closed {
		t.Fatalf("missing filter for %s", command)
	}
	return filter
}

const activeCommand = `tq list --project "$key" --json | jq -e --arg p "$key"`

func TestOrchestratorHiddenBlockers(t *testing.T) {
	filter := orchestratorFilter(t, activeCommand)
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

func TestOrchestratorSummary(t *testing.T) {
	active := orchestratorFilter(t, activeCommand)
	show := orchestratorFilter(t, `tq show "$task" --json | jq -e --arg p "$key" --arg t "$task"`)
	done := orchestratorFilter(t, `tq list --project "$key" --all --json | jq -e --arg p "$key" --argjson start "$offset"`)
	defs := `
		def active: ` + active + `;
		def detail: ` + show + `;
		def done($start): ` + done + `;
		def task: {project:$p, key:$t, archived:false, status:"in_progress",
			requests:[{id:42,sub:"api",kind:"question",text:"Port?"},{id:43,kind:"result",text:"Ready?"}],
			subtasks:[{suffix:"api",stage:"Dev",handler:"agent",start_blocked:true,
				prs:[{url:"https://example.com/1"}],deps:[{on:"db",until:"Done",satisfied:false},{satisfied:true}]}]};
	`
	for name, check := range map[string]string{
		"scope": `
			[task, (task | .project = "other")] as $mixed
			| [$mixed | active, done(0)] == []
			  and [$mixed[1] | detail] == []
			  and [task | .key = "OTHER-1" | detail] == []`,
		"refresh": `
			([task] | active) as $open
			| (task | del(.requests[0])) as $closed
			| $open.questions == 1 and $open.tasks[0].requests[0].id == 42
			  and ($closed | detail | .requests | map(.id)) == [43]
			  and ([$closed] | active | .questions == 0 and .needs_me == 1)`,
		"dependency": `
			[task] | active | .blocked == 1 and .gaps == 0
			  and (.tasks[0].subtasks[0] | .handler == "agent" and .links == ["https://example.com/1"]
			    and (.waiting_for | map(.on)) == ["db"])`,
		"incomplete": `
			[task | del(.requests,.subtasks[0].deps)] | active
			| .gaps == 1 and .tasks[0].requests == null and .tasks[0].subtasks[0].waiting_for == null`,
		"more": `
			[task, (range(1;7) as $n | task | .status="done" | .last_activity="2026-01-0\($n)T00:00:00Z" | .key=$n)]
			| (done(0) | .completed == 6 and (.tasks | map(.key)) == [6,5,4,3,2])
			  and (done(5) | .tasks | map(.key)) == [1]`,
	} {
		t.Run(name, func(t *testing.T) {
			if out, err := exec.Command("jq", "-ne", "--arg", "p", "demo", "--arg", "t", "TASK-1", defs+check).CombinedOutput(); err != nil {
				t.Fatalf("summary check failed: %v\n%s", err, out)
			}
		})
	}
}
