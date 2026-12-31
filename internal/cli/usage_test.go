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
