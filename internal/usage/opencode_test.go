package usage

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const sampleStats = `{
 "range":{"from":1798146000000,"to":1798712345678},
 "steps":6,"tokens":{"input":12,"output":6,"reasoning":8,"cache":{"read":10,"write":2}},
 "models":[
  {"model":{"providerID":"opencode","id":"first"},"steps":2,
   "tokens":{"input":3,"output":2,"reasoning":5,"cache":{"read":4,"write":0}}},
  {"model":{"providerID":"private-secret","id":"model-secret"},"steps":1,
   "tokens":{"input":2,"output":1,"reasoning":0,"cache":{"read":0,"write":2}}},
  {"model":{"providerID":"opencode","id":"second","variant":"high"},"steps":3,
   "tokens":{"input":7,"output":3,"reasoning":3,"cache":{"read":6,"write":0}}}
 ],"cost":52,"other":"raw-secret"
}`

func fakeOpenCode(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "opencode"), []byte("#!/bin/sh\n"+script), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
}

func TestReadOpenCode(t *testing.T) {
	fakeOpenCode(t, `case "$*" in
 "stats --json --models --days 7 --standalone")
 echo '`+sampleStats+`' ;;
 *) exit 1 ;;
esac`)
	before := time.Now()
	r := ReadOpenCode(t.Context(), 7)
	if r.Request != OpenCodeUsage || r.Error != "" || r.Partial || r.CheckedAt.Before(before) ||
		r.CheckedAt.After(time.Now()) || !r.EventAt.IsZero() || len(r.Metrics) != 10 {
		t.Fatalf("week: %+v", r)
	}
	report := NewReport(time.Now(), r)
	want := []int64{10, 5, 8, 10, 0, 2, 1, 0, 0, 2}
	categories := []Category{Input, Output, Reasoning, CacheRead, CacheWrite}
	for i, m := range report.Usage[0].Metrics {
		if m.Provider != []string{"opencode", "provider-1"}[i/5] || m.Category != categories[i%5] ||
			m.Period.From.UnixMilli() != 1798146000000 || m.Period.To.UnixMilli() != 1798712345678 ||
			m.UnconfirmedZero != (want[i] == 0) || (want[i] == 0 && m.Value != nil) ||
			(want[i] > 0 && (m.Value == nil || *m.Value != want[i])) {
			t.Errorf("metric %d: %+v", i, m)
		}
	}
	assertSafeOpenCode(t, report)
}

func assertSafeOpenCode(t *testing.T, report Report) {
	t.Helper()
	b, err := json.Marshal(report)
	if err != nil || len(report.Limits) != 0 {
		t.Fatal("invalid usage report")
	}
	for _, field := range []string{"secret", "cost", "total", "quota"} {
		if strings.Contains(string(b), field) {
			t.Errorf("unexpected %s in report", field)
		}
	}
}

func TestOpenCodePartial(t *testing.T) {
	for _, tc := range []struct{ name, old, replacement string }{
		{"missing category", `"input":2`, `"ignored":2`},
		{"missing provider", `"providerID":"private-secret"`, `"providerID":null`},
		{"missing total", `"output":6`, `"output":null`},
		{"truncated tokens", `"read":10`, `"read":11`},
		{"truncated steps", `"steps":6`, `"steps":7`},
		{"negative", `"input":2`, `"input":-1`},
		{"overflow", `"input":2`, `"input":9223372036854775807`},
		{"missing model tokens", `"input":7`, `"input":null`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := parseOpenCode([]byte(strings.Replace(sampleStats, tc.old, tc.replacement, 1)), time.Now())
			if !r.Partial || r.Error != "" || len(r.Metrics) < 5 || r.Metrics[0].Value == nil {
				t.Fatalf("expected partial usage: %+v", r)
			}
			if tc.name == "missing category" && (r.Metrics[5].Value != nil || r.Metrics[5].UnconfirmedZero) {
				t.Error("missing category reported as zero")
			}
			if tc.name == "missing model tokens" && *r.Metrics[0].Value != 3 {
				t.Error("lost recorded usage")
			}
		})
	}
}

func TestOpenCodeFailure(t *testing.T) {
	for _, tc := range []struct {
		name, script string
		want         ErrorCode
	}{
		{"failed", "echo secret; echo secret >&2; exit 1", ErrRead},
		{"malformed", "echo secret", ErrInvalid},
		{"missing range", "echo '{}'", ErrInvalid},
		{"reversed range", `echo '{"range":{"from":2,"to":1}}'`, ErrInvalid},
		{"timeout", "exec /bin/sleep 5", ErrTimeout},
		{"unavailable", "", ErrUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.script == "" {
				t.Setenv("PATH", t.TempDir())
			} else {
				fakeOpenCode(t, tc.script)
			}
			ctx := t.Context()
			if tc.want == ErrTimeout {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 100*time.Millisecond)
				defer cancel()
			}
			r := ReadOpenCode(ctx, 7)
			if r.Error != tc.want || !r.CheckedAt.IsZero() || len(r.Metrics) != 0 {
				t.Fatalf("unexpected failure: %+v", r)
			}
			assertSafeOpenCode(t, NewReport(time.Now(), r))
		})
	}
	if ReadOpenCode(t.Context(), 1).Error != ErrInvalid {
		t.Error("accepted unsupported period")
	}
}

func TestOpenCodeEmptyPeriods(t *testing.T) {
	fakeOpenCode(t, `case "$*" in
 "stats --json --models --days 0 --standalone") from=1798664400000 ;;
 "stats --json --models --days 7 --standalone") from=1798146000000 ;;
 *) exit 1 ;;
esac
echo '{"range":{"from":'"$from"',"to":1798712345678},"steps":0,"models":[],"tokens":{"input":0,"output":0,"reasoning":0,"cache":{"read":0,"write":0}}}'`)
	for days, from := range map[int]string{0: "2026-12-30T21:00:00Z", 7: "2026-12-24T21:00:00Z"} {
		r := ReadOpenCode(t.Context(), days)
		if r.CheckedAt.IsZero() {
			t.Fatalf("days %d: missing check time", days)
		}
		r.CheckedAt = checked
		checkJSON(t, NewReport(checked, r), `{"limits":[],"usage":[{
			"source":"opencode","scope":"local_all_projects","unit":"tokens",
			"checked_at":"2026-12-31T11:00:00Z","partial":false,"metrics":[],
			"period":{"from":"`+from+`","to":"2026-12-31T10:19:05.678Z"}
		}]}`)
	}
}
