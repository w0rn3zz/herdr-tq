package agents

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"go.asvdev.tech/herdr-tq/internal/i18n"
)

// space.new acknowledges the tab before the agent even parses its arguments.
func (a Herdr) ResumeMissing(ctx context.Context, h Handle, agent, id string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	for {
		st, err := a.State(ctx, h.Terminal)
		if err != nil {
			return false, err
		}
		if st.Space != h.Space || h.Space == "" {
			break
		}
		if st.Live && st.Turn > 0 && st.Foreground == agent {
			return false, nil
		}
		if !st.Live || shells[st.Foreground] {
			out, err := run(ctx, "hc", "read", h.Terminal, "--json", "--lines", "20")
			// Only hc get can confirm that the terminal itself disappeared.
			if TerminalMissing(err) {
				break
			}
			if err != nil {
				return false, err
			}
			var screen struct{ Text *string }
			if json.Unmarshal(out, &screen) != nil || screen.Text == nil {
				break
			}
			if missingDiagnostic(agent, id, *screen.Text) {
				return true, nil
			}
			if !st.Live {
				break
			}
		}
		select {
		case <-ctx.Done():
			return false, i18n.Errorf("Could not verify session resume in terminal %s", h.Terminal)
		case <-time.After(200 * time.Millisecond):
		}
	}
	return false, i18n.Errorf("Could not verify session resume in terminal %s", h.Terminal)
}

func missingDiagnostic(agent, id, screen string) bool {
	var diagnostic string
	switch agent {
	case "codex":
		diagnostic = "No saved session found with ID "
	case "claude":
		diagnostic = "No conversation found with session ID: "
	default:
		return false
	}
	compact := func(s string) string { return strings.Join(strings.Fields(s), "") }
	return id != "" && strings.Contains(compact(screen), compact(diagnostic+id))
}
