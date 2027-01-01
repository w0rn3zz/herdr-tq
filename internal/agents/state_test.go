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
