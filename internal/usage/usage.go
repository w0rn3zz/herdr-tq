// Package usage describes independent subscription and token readings for the board.
package usage

import (
	"strconv"
	"time"
)

type Request int

const (
	CodexLimits Request = iota + 1
	CodexUsage
	OpenCodeUsage
)

func (r Request) Interval() time.Duration {
	switch r {
	case CodexLimits:
		return 5 * time.Minute
	case CodexUsage:
		return 15 * time.Minute
	case OpenCodeUsage:
		return time.Minute
	}
	return 0
}

type ErrorCode string

const (
	ErrAuth        ErrorCode = "auth"
	ErrUnavailable ErrorCode = "unavailable"
	ErrTimeout     ErrorCode = "timeout"
	ErrRateLimited ErrorCode = "rate_limited"
	ErrRead        ErrorCode = "read"
	ErrInvalid     ErrorCode = "invalid_data"
)

func (code ErrorCode) safe() ErrorCode {
	switch code {
	case "", ErrAuth, ErrUnavailable, ErrTimeout, ErrRateLimited, ErrRead, ErrInvalid:
		return code
	}
	return ErrRead
}

// CheckedAt belongs to the last successful read, even when a refresh fails.
type Reading struct {
	Request   Request
	Period    Period
	CheckedAt time.Time
	RetryAt   time.Time
	EventAt   time.Time
	Partial   bool
	Error     ErrorCode
	Metrics   []Metric
}

type Period struct {
	WindowMinutes int64 `json:"window_minutes,omitempty"`
	// Service dates have no known time zone.
	Date string    `json:"date,omitempty"`
	From time.Time `json:"from,omitzero"`
	To   time.Time `json:"to,omitzero"`
}

type Category string

const (
	Input      Category = "input"
	Output     Category = "output"
	Reasoning  Category = "reasoning"
	CacheRead  Category = "cache_read"
	CacheWrite Category = "cache_write"
)

type Metric struct {
	Group           string    `json:"group,omitempty"`
	Provider        string    `json:"provider,omitempty"`
	Category        Category  `json:"category,omitempty"`
	Period          Period    `json:"period"`
	Value           *int64    `json:"value,omitempty"`
	UnconfirmedZero bool      `json:"unconfirmed_zero,omitempty"`
	ResetAt         time.Time `json:"reset_at,omitzero"`
}

type Report struct {
	Limits []Result `json:"limits"`
	Usage  []Result `json:"usage"`
}

type Result struct {
	Source    string    `json:"source"`
	Scope     string    `json:"scope"`
	Unit      string    `json:"unit"`
	Period    Period    `json:"period,omitzero"`
	CheckedAt time.Time `json:"checked_at,omitzero"`
	RetryAt   time.Time `json:"retry_at,omitzero"`
	EventAt   time.Time `json:"event_at,omitzero"`
	Partial   bool      `json:"partial"`
	Error     ErrorCode `json:"error,omitempty"`
	Metrics   []Row     `json:"metrics"`
}

type Row struct {
	Metric
	Stale bool `json:"stale"`
}

func NewReport(now time.Time, readings ...Reading) Report {
	report := Report{Limits: []Result{}, Usage: []Result{}}
	groups, providers := labels{}, labels{}
	for _, r := range readings {
		result := Result{
			CheckedAt: r.CheckedAt, EventAt: r.EventAt,
			Partial: r.Partial, Error: r.Error.safe(),
			Metrics: make([]Row, 0, len(r.Metrics)),
		}
		switch r.Request {
		case CodexLimits:
			result.Source, result.Scope, result.Unit = "codex", "subscription", "remaining_percent"
		case CodexUsage:
			result.Source, result.Scope, result.Unit = "codex", "account", "tokens"
		case OpenCodeUsage:
			result.Source, result.Scope, result.Unit = "opencode", "local_all_projects", "tokens"
			if result.acceptTime(r.Period.From) && result.acceptTime(r.Period.To) {
				result.Period = Period{From: r.Period.From, To: r.Period.To}
			}
		default:
			continue
		}

		if r.Error == ErrRateLimited && result.acceptTime(r.RetryAt) {
			result.RetryAt = r.RetryAt
		}
		if !result.acceptTime(r.CheckedAt) {
			result.CheckedAt = time.Time{}
		}
		if !result.acceptTime(r.EventAt) {
			result.EventAt = time.Time{}
		}
		stale := r.Error != "" || result.CheckedAt.IsZero() || !now.Before(result.CheckedAt.Add(2*r.Request.Interval()))
		for _, m := range r.Metrics {
			if !result.acceptTime(m.ResetAt) || !result.acceptTime(m.Period.From) || !result.acceptTime(m.Period.To) {
				continue
			}
			if !m.valid() {
				result.Partial = true
				continue
			}
			m.Group = groups.public(m.Group, "group")
			m.Provider = providers.public(m.Provider, "provider")
			if m.UnconfirmedZero {
				m.Value = nil
			}
			expired := !m.ResetAt.IsZero() && !now.Before(m.ResetAt)
			result.Metrics = append(result.Metrics, Row{Metric: m, Stale: stale || expired})
		}
		if r.Request == CodexLimits {
			report.Limits = append(report.Limits, result)
		} else {
			report.Usage = append(report.Usage, result)
		}
	}
	return report
}

func (r *Result) acceptTime(t time.Time) bool {
	if t.IsZero() {
		return true
	}
	if _, err := t.MarshalJSON(); err != nil {
		r.Partial = true
		if r.Error == "" {
			r.Error = ErrInvalid
		}
		return false
	}
	return true
}

// Custom IDs can contain credentials. Keep unknown names distinct within a report only.
type labels map[string]string

func (names labels) public(id, prefix string) string {
	switch id {
	case "", "codex", "openai", "anthropic", "google", "opencode", "opencode-go", "tokenrouter":
		return id
	}
	if names[id] == "" {
		names[id] = prefix + "-" + strconv.Itoa(len(names)+1)
	}
	return names[id]
}

func (m Metric) valid() bool {
	if m.Period.Date != "" {
		if _, err := time.Parse(time.DateOnly, m.Period.Date); err != nil {
			return false
		}
	}
	switch m.Category {
	case "", Input, Output, Reasoning, CacheRead, CacheWrite:
		return true
	}
	return false
}
