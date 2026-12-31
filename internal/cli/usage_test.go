package cli

import (
	"bytes"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.asvdev.tech/herdr-tq/internal/usage"
)

const limitReply = `{"id":2,"result":{"accountId":"secret","rateLimits":{"limitId":"secret","primary":{"windowDurationMins":300,"usedPercent":100,"resetsAt":1},"secondary":{"windowDurationMins":10080,"usedPercent":20}}}}`
const usageReply = `{"id":3,"result":{"dailyUsageBuckets":[{"startDate":"2026-03-01","tokens":0},{"startDate":"2026-03-03","tokens":23}]}}`
const counts = `{"input":5,"output":0,"reasoning":3,"cache":{"read":1,"write":2}}`
const statsReply = `{"range":{"from":1000,"to":2000},"steps":1,"tokens":` + counts + `,"models":[{"model":{"providerID":"secret"},"steps":1,"tokens":` + counts + `}]}`

func usageTools(t *testing.T) string {
	t.Helper()
	var logs bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logs)
	t.Cleanup(func() {
		log.SetOutput(previous)
		if strings.Contains(logs.String(), "secret") {
			t.Error("unsafe usage log")
		}
	})
	dir := t.TempDir()
	t.Setenv("TQ_CONFIG", filepath.Join(dir, "missing"))
	t.Setenv("PATH", dir)
	t.Setenv("SYNC", "")
	t.Setenv("CALLS", filepath.Join(dir, "calls"))
	t.Setenv("LIMITS", limitReply)
	t.Setenv("TOKENS", usageReply)
	t.Setenv("STATS", statsReply)
	for name, script := range map[string]string{
		"codex": `
echo codex >> "$CALLS"
if [ -n "${SYNC:-}" ]; then
 : > "$CALLS.codex"
 while [ ! -f "$CALLS.opencode" ]; do /bin/sleep 0.01; done
fi
while IFS= read -r line; do
 case "$line" in
 *'"initialize"'*) echo '{"id":1,"result":{}}' ;;
 *account/read*) echo owner >> "$CALLS" ;;
 *account/rateLimits/read*) echo limits >> "$CALLS"; echo "$LIMITS" ;;
 *account/usage/read*) echo tokens >> "$CALLS"; echo "$TOKENS" ;;
 esac
done`,
		"opencode": `
echo "$*" >> "$CALLS"
if [ -n "${SYNC:-}" ]; then
 : > "$CALLS.opencode"
 while [ ! -f "$CALLS.codex" ]; do /bin/sleep 0.01; done
fi
echo "$STATS"`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nset -eu\necho secret >&2\n"+script), 0700); err != nil {
			t.Fatal(err)
		}
	}
	return os.Getenv("CALLS")
}

func readReport(t *testing.T, args ...string) usage.Report {
	t.Helper()
	out := mustRun(t, append([]string{"usage", "--json"}, args...)...)
	var r usage.Report
	if strings.Contains(out, "secret") || json.Unmarshal([]byte(out), &r) != nil || r.Limits == nil || r.Usage == nil {
		t.Fatal("unsafe or malformed report")
	}
	return r
}

func TestUsageReport(t *testing.T) {
	calls := usageTools(t)
	t.Setenv("SYNC", "1")
	r := readReport(t)
	if len(r.Limits) != 1 || len(r.Usage) != 2 {
		t.Fatal(r)
	}
	l, c, o := r.Limits[0], r.Usage[0], r.Usage[1]
	for _, v := range []usage.Result{l, c, o} {
		if v.Error != "" || v.Partial || v.CheckedAt.IsZero() {
			t.Fatal(v)
		}
	}
	if len(l.Metrics) != 2 || *l.Metrics[0].Value != 0 || !l.Metrics[0].Stale || l.Metrics[1].Stale || *l.Metrics[1].Value != 80 {
		t.Fatal(l)
	}
	if c.Source != "codex" || len(c.Metrics) != 2 || *c.Metrics[0].Value != 0 || c.Metrics[1].Period.Date != "2026-03-03" || *c.Metrics[1].Value != 23 {
		t.Fatal(c)
	}
	if o.Source != "opencode" || len(o.Metrics) != 5 || *o.Metrics[0].Value != 5 || !o.Metrics[1].UnconfirmedZero || o.Metrics[1].Value != nil || o.Period.To.Unix() != 2 {
		t.Fatal(o)
	}
	data, err := os.ReadFile(calls)
	if err != nil || !strings.Contains(string(data), "--days 0 --standalone") {
		t.Fatal(string(data), err)
	}
}

func TestUsageSelection(t *testing.T) {
	for _, tc := range []struct {
		name, calls    string
		limits, tokens int
	}{
		{"codex-limits", "codex\nlimits\n", 1, 0},
		{"codex-usage", "codex\ntokens\n", 0, 1},
		{"opencode-usage", "stats --json --models --days 7 --standalone\n", 0, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := usageTools(t)
			r := readReport(t, "--only", tc.name, "--days", "7")
			data, err := os.ReadFile(calls)
			if err != nil || string(data) != tc.calls || len(r.Limits) != tc.limits || len(r.Usage) != tc.tokens {
				t.Fatal(string(data), err, r)
			}
		})
	}
}

func TestUsagePartialFailure(t *testing.T) {
	usageTools(t)
	t.Setenv("TOKENS", `{"id":3,"error":{"code":429,"message":"secret"}}`)
	t.Setenv("STATS", strings.ReplaceAll(statsReply, `"reasoning":3`, `"reasoning":null`))
	r := readReport(t)
	c, o := r.Usage[0], r.Usage[1]
	if c.Error != usage.ErrRateLimited || !c.CheckedAt.IsZero() || len(c.Metrics) != 0 || len(r.Limits[0].Metrics) != 2 ||
		!o.Partial || o.Metrics[2].Value != nil || o.Metrics[2].UnconfirmedZero || *o.Metrics[0].Value != 5 {
		t.Fatal(r)
	}
	t.Setenv("STATS", "secret")
	t.Setenv("TOKENS", usageReply)
	r = readReport(t, "--only", "codex-usage", "--only", "opencode-usage")
	if len(r.Limits) != 0 || len(r.Usage) != 2 || len(r.Usage[0].Metrics) != 2 || r.Usage[1].Error != usage.ErrInvalid {
		t.Fatal(r)
	}
}

func TestUsageAccountChange(t *testing.T) {
	usageTools(t)
	t.Setenv("TOKENS", `{"method":"account/updated","params":{"reason":"secret"}}`)
	r := readReport(t)
	for _, v := range []usage.Result{r.Limits[0], r.Usage[0]} {
		if v.Error != usage.ErrAuth || len(v.Metrics) != 0 || !v.CheckedAt.IsZero() {
			t.Fatal(v)
		}
	}
	if len(r.Usage[1].Metrics) != 5 {
		t.Fatal(r)
	}
}

func TestUsageAge(t *testing.T) {
	usageTools(t)
	var out, stderr bytes.Buffer
	now := func() time.Time { return time.Now().Add(11 * time.Minute) }
	code := runUsage(t.Context(), []string{"--json"}, &out, &stderr, now)
	var r usage.Report
	if code != 0 || stderr.Len() != 0 || json.Unmarshal(out.Bytes(), &r) != nil ||
		!r.Limits[0].Metrics[1].Stale || r.Usage[0].Metrics[0].Stale || !r.Usage[1].Metrics[0].Stale {
		t.Fatal("wrong freshness by request")
	}
}

func TestUsageInvalid(t *testing.T) {
	calls := usageTools(t)
	for _, args := range []string{"usage", "usage --json --only secret", "usage --json --days 1", "usage --json --days secret", "usage --json secret"} {
		if out, code := run(t, strings.Fields(args)...); code != 2 || strings.Contains(out, "secret") {
			t.Fatal("expected safe usage error")
		}
	}
	if _, err := os.Stat(calls); !os.IsNotExist(err) {
		t.Fatal("unexpected source call")
	}
}

func TestUsageUnavailable(t *testing.T) {
	usageTools(t)
	t.Setenv("PATH", t.TempDir())
	r := readReport(t)
	for _, v := range []usage.Result{r.Limits[0], r.Usage[0], r.Usage[1]} {
		if v.Error != usage.ErrUnavailable || len(v.Metrics) != 0 || !v.CheckedAt.IsZero() {
			t.Fatal(v)
		}
	}
}

func TestBoardUsage(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("PATH", dir)
	server := `#!/bin/sh
set -eu
read -r init
echo '{"id":1,"result":{}}'
read -r initialized
read -r account
echo '{"id":4,"result":{"userId":"secret","account":{}}}'
echo secret >&2
while read -r line; do
 case "$line" in
  *rateLimits/read*) echo '{"id":2,"result":{"rateLimits":{"primary":{"usedPercent":100,"windowDurationMins":300}}}}' ;;
  *usage/read*) echo '{"id":3,"error":{"code":403,"message":"secret"}}' ;;
 esac
done
`
	if err := os.WriteFile(filepath.Join(dir, "codex"), []byte(server), 0700); err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{"owner", "limits", "codex", "both"} {
		var out, stderr bytes.Buffer
		if Run(t.Context(), []string{"board-usage", source}, &out, &stderr) != 0 || stderr.Len() != 0 || strings.Contains(out.String(), "secret") {
			t.Fatal("failed or unsafe output", source)
		}
		var result struct {
			usage.Report
			AccountSince string `json:"account_since"`
		}
		if json.Unmarshal(out.Bytes(), &result) != nil || result.AccountSince == "" {
			t.Fatal("missing account check")
		}
		if (len(result.Limits) == 1) != (source == "limits" || source == "both") || (len(result.Usage) == 1) != (source == "codex" || source == "both") {
			t.Fatal("wrong sources", source)
		}
		if len(result.Limits) > 0 && (result.Limits[0].Error != "" || *result.Limits[0].Metrics[0].Value != 0) {
			t.Fatal("lost exhausted window")
		}
		if len(result.Usage) > 0 && result.Usage[0].Error != usage.ErrAuth {
			t.Fatal("missing error")
		}
	}
}

func TestBoardUsageRetryWithoutOwner(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	const limited = `{"id":2,"error":{"code":429,"data":{"headers":{"Retry-After":"1200"}}}}`
	const failed = `{"id":4,"error":{"code":-1,"message":"secret"}}`
	const tokens = `{"id":3,"result":{"dailyUsageBuckets":[{"startDate":"2026-01-03","tokens":91}]}}`
	const signedOut = `{"id":4,"result":{"account":null}}`
	for _, tc := range []struct {
		source, responses string
		invalidated       bool
	}{
		{"both", limited + "\n" + tokens + "\n" + failed, false},
		{"both", failed + "\n" + tokens + "\n" + limited, false},
		{"limits", signedOut + "\n" + limited, true},
		{"limits", limited + "\n" + signedOut, true},
	} {
		server := `#!/bin/sh
set -eu
read -r init
echo '{"id":1,"result":{}}'
for i in 1 2 3; do read -r line; done
echo '` + tc.responses + `'
`
		if err := os.WriteFile(filepath.Join(dir, "codex"), []byte(server), 0700); err != nil {
			t.Fatal(err)
		}
		var out, stderr bytes.Buffer
		before := time.Now()
		if Run(t.Context(), []string{"board-usage", tc.source}, &out, &stderr) != 0 || stderr.Len() != 0 || strings.Contains(out.String(), "secret") {
			t.Fatal("failed or unsafe output")
		}
		var report struct {
			usage.Report
			Invalidated bool `json:"account_invalidated"`
		}
		if json.Unmarshal(out.Bytes(), &report) != nil || len(report.Limits) != 1 || strings.Contains(out.String(), "account_since") {
			t.Fatal("invalid report")
		}
		if report.Invalidated != tc.invalidated {
			t.Errorf("account invalidation = %v, want %v", report.Invalidated, tc.invalidated)
		}
		limit := report.Limits[0]
		if limit.Error != usage.ErrRateLimited || limit.RetryAt.Before(before.Add(20*time.Minute)) {
			t.Error("lost retry deadline")
		}
		if tc.source == "limits" {
			if len(report.Usage) != 0 {
				t.Error("unexpected token reading")
			}
			continue
		}
		if len(report.Usage) != 1 {
			t.Fatal("missing usage error")
		}
		days := report.Usage[0]
		if days.Error != usage.ErrRead || len(days.Metrics) != 0 || !days.CheckedAt.IsZero() {
			t.Error("retained unverified data")
		}
	}
}

func TestBoardUsageAgents(t *testing.T) {
	dir := filepath.Dir(usageTools(t))
	path := filepath.Join(dir, "config.toml")
	t.Setenv("TQ_CONFIG", path)
	for _, tc := range []struct{ config, want string }{
		{"", "[]"},
		{`[agents]
codex = ["opencode", "--model", "claude"]
custom = ["my-codex"]
hidden = ["sh","-c","claude run"]`, `["opencode"]`},
		{`[agents]
fast = ["codex"]
deep = ["/bin/codex","--model","secret"]
chat = ["wrapper","claude","--"]`, `["codex","claude"]`},
		{"[broken", ""},
	} {
		if err := os.WriteFile(path, []byte(`default_profile = "test"
default_route = "test"
[profiles.test]
[routes]
test = [{stage="Todo", handler="human"}, {stage="Done", handler="terminal"}]
`+tc.config), 0600); err != nil {
			t.Fatal(err)
		}
		var out, stderr bytes.Buffer
		code := Run(t.Context(), []string{"board-usage", "agents"}, &out, &stderr)
		if (code == 0) != (tc.want != "") || strings.TrimSpace(out.String()) != tc.want || stderr.Len() != 0 {
			t.Fatalf("agents: %d %q %q", code, out.String(), stderr.String())
		}
	}
	if _, err := os.Stat(os.Getenv("CALLS")); !os.IsNotExist(err) {
		t.Fatal("agent discovery launched a command")
	}
}
