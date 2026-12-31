package codex

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.asvdev.tech/herdr-tq/internal/usage"
)

func server(t *testing.T, replies string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	script := `#!/bin/sh
set -eu
[ "$*" = "app-server --stdio" ]
expect() {
 IFS= read -r line
 case "$line" in *"\"method\":\"$1\""*) ;; *) exit 1 ;; esac
}
expect initialize
echo '{"id":1,"result":{}}'
expect initialized
expect account/read
echo '{"id":4,"result":{"userId":"secret","account":{"email":"secret"}}}'
expect account/rateLimits/read
expect account/usage/read
echo secret >&2
cat <<'END'
` + replies + `
END
read -r extra
`
	if err := os.WriteFile(filepath.Join(dir, "codex"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
}

var both = Queries{Limits: true, Tokens: true}

const days = `{"id":3,"result":{"summary":{"lifetimeTokens":999},"dailyUsageBuckets":[
{"startDate":"2026-01-01","tokens":0},{"startDate":"2026-01-03","tokens":91},
{"startDate":"2026-01-04","tokens":null},{"startDate":"secret","tokens":20}],"threadUsage":"secret"}}`
const single = `{"id":2,"result":{"rateLimits":{"limitId":"codex","primary":{"usedPercent":0,"windowDurationMins":10080}}}}`

func TestRead(t *testing.T) {
	server(t, strings.ReplaceAll(days, "\n", "")+"\n"+`{"method":"account/updated","params":{"reason":"workspaceRoutingReady"}}
{"id":2,"result":{"accountId":"secret","rateLimits":{"primary":{"usedPercent":10}},"rateLimitsByLimitId":{"codex":{"primary":{"usedPercent":100,"windowDurationMins":300,"resetsAt":1},"secondary":{"usedPercent":32,"windowDurationMins":10080}},"secret":{"primary":{"usedPercent":null}}}}}`)
	limits, tokens, _ := ReadForBoard(t.Context(), both)
	report := usage.NewReport(time.Now(), limits, tokens)
	data, err := json.Marshal([]any{limits, tokens, report})
	if err != nil || strings.Contains(string(data), "secret") {
		t.Fatal("unsafe or invalid output")
	}
	l, u := report.Limits[0], report.Usage[0]
	if l.Error != "" || l.CheckedAt.IsZero() || !l.Partial || len(l.Metrics) != 3 {
		t.Fatalf("limits: %+v", l)
	}
	a, b, c := l.Metrics[0], l.Metrics[1], l.Metrics[2]
	if *a.Value != 0 || !a.Stale || a.ResetAt.Unix() != 1 || a.Period.WindowMinutes != 300 ||
		*b.Value != 68 || b.Stale || !b.ResetAt.IsZero() || b.Period.WindowMinutes != 10080 ||
		c.Value != nil || c.Group == a.Group {
		t.Fatalf("windows: %+v", l.Metrics)
	}
	if u.Error != "" || u.CheckedAt.IsZero() || !u.Partial || len(u.Metrics) != 3 {
		t.Fatalf("usage: %+v", u)
	}
	x, y, z := u.Metrics[0], u.Metrics[1], u.Metrics[2]
	if x.Period.Date != "2026-01-01" || *x.Value != 0 || y.Period.Date != "2026-01-03" || *y.Value != 91 || z.Period.Date != "2026-01-04" || z.Value != nil {
		t.Fatalf("days: %+v", u.Metrics)
	}
}

func TestIndependentFailures(t *testing.T) {
	server(t, single+"\n"+`{"id":3,"error":{"code":-1,"message":"secret"}}`)
	l, u, _ := ReadForBoard(t.Context(), both)
	if l.Error != "" || l.Partial || len(l.Metrics) != 1 || *l.Metrics[0].Value != 100 || u.Error != usage.ErrRead || !u.CheckedAt.IsZero() {
		t.Fatalf("%+v %+v", l, u)
	}

	server(t, `{"id":2,"error":{"code":429,"message":"secret","data":{"headers":{"Retry-After":"1200"}}}}
{"id":3,"result":{"dailyUsageBuckets":[{"startDate":"2026-02-01","tokens":7}]}}`)
	l, u, _ = ReadForBoard(t.Context(), both)
	if time.Until(l.RetryAt) < 19*time.Minute || l.Error != usage.ErrRateLimited || len(l.Metrics) != 0 || u.Error != "" || u.Partial || len(u.Metrics) != 1 || *u.Metrics[0].Value != 7 {
		t.Fatalf("%+v %+v", l, u)
	}

	server(t, single)
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	l, u, _ = ReadForBoard(ctx, both)
	if l.Error != "" || len(l.Metrics) != 1 || u.Error != usage.ErrTimeout || len(u.Metrics) != 0 {
		t.Fatalf("%+v %+v", l, u)
	}
}

func TestAccountChange(t *testing.T) {
	server(t, single+"\n"+`{"method":"account/updated","params":{"reason":"unknown"}}
{"id":3,"result":{"dailyUsageBuckets":[]}}`)
	l, u, account := ReadForBoard(t.Context(), both)
	if !account.Invalidated || !account.Since.IsZero() {
		t.Fatal("missing account invalidation")
	}
	for _, r := range []usage.Reading{l, u} {
		if r.Error != usage.ErrAuth || len(r.Metrics) != 0 || !r.CheckedAt.IsZero() {
			t.Fatal("retained metrics across account change")
		}
	}
}

func TestInvalidUsage(t *testing.T) {
	server(t, `{"id":3,"result":{"dailyUsageBuckets":[{"startDate":"2026-01-03","tokens":"secret"}]}}
`+single)
	l, u, _ := ReadForBoard(t.Context(), both)
	if l.Error != "" || len(l.Metrics) != 1 || u.Error != usage.ErrInvalid || !u.CheckedAt.IsZero() || len(u.Metrics) != 0 {
		t.Fatalf("%+v %+v", l, u)
	}
}

func TestAccountSince(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	owner := json.RawMessage(`{"userId":"secret","account":{},"workspaceRouting":{"chatgptAccountId":"a"}}`)
	first := accountSince(owner)
	if first.IsZero() || !first.Equal(accountSince(owner)) {
		t.Fatal("unstable account check")
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(cache, "tq", "codex-owner")
	data, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(data), "secret") {
		t.Fatal("unsafe account cache")
	}
	old := time.Unix(100, 0)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	if !accountSince(owner).Equal(old) {
		t.Fatal("same account invalidated")
	}
	other := json.RawMessage(`{"userId":"secret","account":{},"workspaceRouting":{"chatgptAccountId":"b"}}`)
	if !accountSince(other).After(old) {
		t.Fatal("workspace change missed")
	}
	if !accountSince(json.RawMessage(`{"account":null}`)).IsZero() {
		t.Fatal("signed out")
	}
}

func TestOwnerTimeAfterReplacement(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "codex-owner")
	if err := os.WriteFile(path, []byte("first"), 0600); err != nil {
		t.Fatal(err)
	}
	first := time.Unix(100, 0)
	if err := os.Chtimes(path, first, first); err != nil {
		t.Fatal(err)
	}
	reader, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	writer, err := os.CreateTemp(dir, ".owner-*")
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()
	if _, err := writer.WriteString("second"); err != nil {
		t.Fatal(err)
	}
	second := time.Unix(200, 0)
	if err := os.Chtimes(writer.Name(), second, second); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(writer.Name(), path); err != nil {
		t.Fatal(err)
	}
	if !ownerTime(reader).Equal(first) {
		t.Fatal("reader picked up replacement timestamp")
	}
	third := filepath.Join(dir, "third")
	if err := os.WriteFile(third, []byte("third"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(third, path); err != nil {
		t.Fatal(err)
	}
	if !ownerTime(writer).Equal(second) {
		t.Fatal("writer picked up replacement timestamp")
	}
}
