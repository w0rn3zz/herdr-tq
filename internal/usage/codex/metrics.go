package codex

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"time"

	"go.asvdev.tech/herdr-tq/internal/usage"
)

type snapshot struct {
	LimitID            string
	Primary, Secondary *window
}

type window struct {
	UsedPercent, WindowDurationMins, ResetsAt *int64
}

func parse(r *usage.Reading, data []byte) usage.ErrorCode {
	if r.Request == usage.CodexUsage {
		return parseDays(r, data)
	}
	var result struct {
		RateLimitsByLimitID map[string]snapshot
		RateLimits          *snapshot
	}
	if json.Unmarshal(data, &result) != nil {
		return usage.ErrInvalid
	}
	groups := result.RateLimitsByLimitID
	if len(groups) == 0 {
		if result.RateLimits == nil {
			return usage.ErrInvalid
		}
		groups = map[string]snapshot{result.RateLimits.LimitID: *result.RateLimits}
	}
	for i, id := range slices.Sorted(maps.Keys(groups)) {
		group := groups[id]
		// Discard backend identifiers before the reading can be serialized.
		name := id
		if id != "" && id != "codex" {
			name = "group-" + strconv.Itoa(i+1)
		}
		for _, w := range []*window{group.Primary, group.Secondary} {
			if w == nil {
				continue
			}
			m := usage.Metric{Group: name}
			if w.UsedPercent != nil && *w.UsedPercent >= 0 && *w.UsedPercent <= 100 {
				m.Value = new(100 - *w.UsedPercent)
			} else {
				r.Partial = true
			}
			if w.WindowDurationMins != nil && *w.WindowDurationMins > 0 {
				m.Period.WindowMinutes = *w.WindowDurationMins
			} else {
				r.Partial = true
			}
			if w.ResetsAt != nil {
				m.ResetAt = time.Unix(*w.ResetsAt, 0).UTC()
			}
			r.Metrics = append(r.Metrics, m)
		}
	}
	if len(r.Metrics) == 0 {
		r.Partial = true
	}
	return ""
}

func parseDays(r *usage.Reading, data []byte) usage.ErrorCode {
	var result struct {
		DailyUsageBuckets []struct {
			StartDate string
			Tokens    *int64
		}
	}
	if json.Unmarshal(data, &result) != nil || result.DailyUsageBuckets == nil {
		return usage.ErrInvalid
	}
	for _, day := range result.DailyUsageBuckets {
		if _, err := time.Parse(time.DateOnly, day.StartDate); err != nil {
			r.Partial = true
			continue
		}
		if day.Tokens == nil || *day.Tokens < 0 {
			day.Tokens = nil
			r.Partial = true
		}
		r.Metrics = append(r.Metrics, usage.Metric{Period: usage.Period{Date: day.StartDate}, Value: day.Tokens})
	}
	return ""
}
