package agents

import "testing"

func TestParseState(t *testing.T) {
	cases := map[string]bool{
		`{"state":"live","turn":4,"foreground":{"name":"zsh"},"status":null}`:                    false,
		`{"state":"live","turn":0,"foreground":{"name":"zsh"},"status":null}`:                    true,
		`{"state":"live","turn":4,"foreground":{"name":"claude"},"status":{"state":"idle"}}`:     true,
		`{"state":"finished","turn":4,"foreground":{"name":"claude"},"status":{"state":"done"}}`: false,
	}
	for raw, live := range cases {
		st, err := parseState([]byte(raw))
		if err != nil || st.Live != live {
			t.Errorf("%s: live=%v, expected %v (%v)", raw, st.Live, live, err)
		}
	}
}

func TestMissingDiagnostic(t *testing.T) {
	const id = "00000000-0000-4000-8000-000000000000"
	for agent, screen := range map[string]string{
		"codex":  "ERROR: No saved session found with ID " + id[:12] + "\n" + id[12:] + ". Run codex resume",
		"claude": "No conversation found with session ID: " + id,
	} {
		if !missingDiagnostic(agent, id, screen) || missingDiagnostic(agent, "10000000-0000-4000-8000-000000000000", screen) || missingDiagnostic(agent, id, "permission denied "+id) {
			t.Errorf("wrong diagnosis for %s", agent)
		}
	}
}

func TestMatchesAgent(t *testing.T) {
	for _, tc := range []struct {
		command, foreground string
		want                bool
	}{
		{"gemini", "gemini", true},
		{"gemini", "codex", false},
		{"gemini", "", false},
		{"", "gemini", false},
		{"sh -c gemini", "sh", false},
		{"/opt/bin/gemini --model codex", "gemini", true},
		{"/opt/bin/gemini --model codex", "codex", false},
		{"wrapper ai /opt/bin/claude --quiet", "claude", true},
		{"wrapper ai /opt/bin/claude --quiet", "wrapper", false},
		{"codex --model claude", "claude", false},
		{"wrapper claude codex", "claude", false},
	} {
		st := State{Foreground: tc.foreground}
		if got := st.MatchesAgent(tc.command); got != tc.want {
			t.Errorf("command %q, foreground %q: got %t, want %t", tc.command, tc.foreground, got, tc.want)
		}
	}
}
