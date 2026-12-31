package usage

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

var checked = time.Date(2026, 12, 31, 11, 0, 0, 0, time.UTC)

func checkJSON(t *testing.T, report Report, want string) {
	t.Helper()
	data, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	var actual, expected any
	if err := json.Unmarshal(data, &actual); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("got %s, want %s", data, want)
	}
}

func TestReport(t *testing.T) {
	local := Period{From: checked.Add(-14 * time.Hour), To: checked}
	report := NewReport(checked,
		Reading{Request: CodexLimits, CheckedAt: checked, Metrics: []Metric{
			{Group: "codex", Period: Period{WindowMinutes: 10080}, Value: new(int64(18)), ResetAt: checked.Add(40 * time.Minute)},
		}},
		Reading{Request: CodexUsage, CheckedAt: checked, Metrics: []Metric{
			{Period: Period{Date: "2026-12-30"}, Value: new(int64(12500))},
		}},
		Reading{Request: OpenCodeUsage, CheckedAt: checked, EventAt: checked.Add(-5 * 24 * time.Hour), Metrics: []Metric{
			{Provider: "opencode-go", Category: Input, Period: local, Value: new(int64(300))},
			{Provider: "opencode-go", Category: CacheWrite, Period: local, UnconfirmedZero: true, Value: new(int64)},
		}},
	)
	checkJSON(t, report, `{
		"limits":[{"source":"codex","scope":"subscription","unit":"remaining_percent",
			"checked_at":"2026-12-31T11:00:00Z","partial":false,"metrics":[
				{"group":"codex","period":{"window_minutes":10080},"value":18,"reset_at":"2026-12-31T11:40:00Z","stale":false}
			]}],
		"usage":[
			{"source":"codex","scope":"account","unit":"tokens","checked_at":"2026-12-31T11:00:00Z","partial":false,
			 "metrics":[{"period":{"date":"2026-12-30"},"value":12500,"stale":false}]},
			{"source":"opencode","scope":"local_all_projects","unit":"tokens",
			 "checked_at":"2026-12-31T11:00:00Z","event_at":"2026-12-26T11:00:00Z","partial":false,"metrics":[
				{"provider":"opencode-go","category":"input","value":300,"stale":false,
				 "period":{"from":"2026-12-30T21:00:00Z","to":"2026-12-31T11:00:00Z"}},
				{"provider":"opencode-go","category":"cache_write","unconfirmed_zero":true,"stale":false,
				 "period":{"from":"2026-12-30T21:00:00Z","to":"2026-12-31T11:00:00Z"}}
			]}
		]}`)
}

func TestPartialAndFailure(t *testing.T) {
	report := NewReport(checked,
		Reading{Request: CodexLimits, CheckedAt: checked, Partial: true, Metrics: []Metric{
			{Group: "codex", Period: Period{WindowMinutes: 300}, Value: new(int64)},
			{Group: "codex", ResetAt: checked.Add(time.Hour)},
		}},
		Reading{Request: CodexUsage, Error: ErrAuth},
	)
	checkJSON(t, report, `{
		"limits":[{"source":"codex","scope":"subscription","unit":"remaining_percent",
			"checked_at":"2026-12-31T11:00:00Z","partial":true,"metrics":[
				{"group":"codex","period":{"window_minutes":300},"value":0,"stale":false},
				{"group":"codex","period":{},"reset_at":"2026-12-31T12:00:00Z","stale":false}
			]}],
		"usage":[{"source":"codex","scope":"account","unit":"tokens","partial":false,"error":"auth","metrics":[]}]
	}`)
}

func TestFreshness(t *testing.T) {
	for request, minutes := range map[Request]int{CodexLimits: 10, CodexUsage: 30, OpenCodeUsage: 2} {
		expiry := checked.Add(time.Duration(minutes) * time.Minute)
		for _, offset := range []time.Duration{-1, 0, 1} {
			r := NewReport(expiry.Add(offset), Reading{Request: request, CheckedAt: checked, Metrics: []Metric{{}}})
			row := append(r.Limits, r.Usage...)[0].Metrics[0]
			if row.Stale != (offset >= 0) {
				t.Errorf("request %d at expiry %+d ns: stale=%v", request, offset, row.Stale)
			}
		}
	}
}

func TestWindowReset(t *testing.T) {
	reset := checked.Add(time.Minute)
	r := Reading{Request: CodexLimits, CheckedAt: checked, Metrics: []Metric{
		{ResetAt: reset, Value: new(int64)}, {ResetAt: reset.Add(time.Hour)},
	}}
	for _, offset := range []time.Duration{-1, 0, 1} {
		rows := NewReport(reset.Add(offset), r).Limits[0].Metrics
		if rows[0].Stale != (offset >= 0) || *rows[0].Value != 0 || rows[1].Stale {
			t.Errorf("at reset %+d ns: %+v", offset, rows)
		}
	}
}

func TestFailedRefresh(t *testing.T) {
	r := Reading{Request: CodexUsage, CheckedAt: checked, Error: ErrTimeout, Metrics: []Metric{{Value: new(int64(42))}}}
	got := NewReport(checked.Add(time.Second), r).Usage[0]
	if !got.Metrics[0].Stale || *got.Metrics[0].Value != 42 || got.CheckedAt != checked || got.Error != ErrTimeout {
		t.Fatalf("failed refresh: %+v", got)
	}
}

func TestUnsafeData(t *testing.T) {
	r := Reading{Request: OpenCodeUsage, Error: "Bearer secret", Metrics: []Metric{
		{Provider: "user@example.com", Group: "session text"}, {Category: "secret"},
		{Period: Period{Date: "secret"}}, {Provider: "sk-test-secret", Group: "session text"},
	}}
	checkJSON(t, NewReport(checked, r), `{"limits":[],"usage":[
		{"source":"opencode","scope":"local_all_projects","unit":"tokens","partial":true,"error":"read","metrics":[
			{"group":"group-1","provider":"provider-1","period":{},"stale":true},
			{"group":"group-1","provider":"provider-2","period":{},"stale":true}
		]}
	]}`)
}

func TestInvalidTimeIsolation(t *testing.T) {
	bad := time.Unix(1798717200000, 0)
	account := Reading{Request: CodexUsage, CheckedAt: checked, Metrics: []Metric{
		{Period: Period{Date: "2026-12-30"}, Value: new(int64(12500))},
	}}
	for name, corrupt := range map[string]func(*Reading){
		"reset":   func(r *Reading) { r.Metrics[0].ResetAt = bad },
		"from":    func(r *Reading) { r.Metrics[0].Period.From = checked.AddDate(-3000, 0, 0) },
		"to":      func(r *Reading) { r.Metrics[0].Period.To = checked.In(time.FixedZone("", 24*3600)) },
		"checked": func(r *Reading) { r.CheckedAt = bad },
		"event":   func(r *Reading) { r.EventAt = bad },
	} {
		t.Run(name, func(t *testing.T) {
			limits := Reading{Request: CodexLimits, CheckedAt: checked, Metrics: []Metric{
				{Value: new(int64(18))}, {Value: new(int64(42))},
			}}
			corrupt(&limits)
			data, err := json.Marshal(NewReport(checked, limits, account))
			if err != nil {
				t.Fatal(err)
			}
			var got Report
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got.Usage, NewReport(checked, account).Usage) {
				t.Fatalf("account usage changed: %s", data)
			}
			wantRows := 1
			if name == "checked" || name == "event" {
				wantRows = 2
			}
			result := got.Limits[0]
			if !result.Partial || result.Error != ErrInvalid || len(result.Metrics) != wantRows {
				t.Fatalf("expected partial limits: %s", data)
			}
			last := result.Metrics[len(result.Metrics)-1]
			if last.Value == nil || *last.Value != 42 || last.Stale != (name == "checked") {
				t.Fatalf("unexpected sibling window: %s", data)
			}
		})
	}
}

func TestJSONTimeBounds(t *testing.T) {
	from := time.Date(0, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC).Add(-time.Nanosecond)
	period := Period{From: from, To: to}
	r := Reading{Request: OpenCodeUsage, CheckedAt: checked, Metrics: []Metric{{Period: period}}}
	got := NewReport(checked, r).Usage[0]
	if got.Partial || got.Error != "" || len(got.Metrics) != 1 || got.Metrics[0].Period != period {
		t.Fatalf("valid range rejected: %+v", got)
	}
}
