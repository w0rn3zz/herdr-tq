package usage

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func ReadOpenCode(ctx context.Context, days int) Reading {
	r := Reading{Request: OpenCodeUsage}
	if days != 0 && days != 7 {
		r.Error = ErrInvalid
		return r
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "opencode", "stats", "--json", "--models", "--days", strconv.Itoa(days), "--standalone")
	cmd.WaitDelay = time.Second
	cmd.Stderr = io.Discard
	data, err := cmd.Output()
	if err != nil {
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded), errors.Is(err, exec.ErrWaitDelay):
			r.Error = ErrTimeout
		case errors.Is(err, exec.ErrNotFound):
			r.Error = ErrUnavailable
		default:
			r.Error = ErrRead
		}
		return r
	}
	return parseOpenCode(data, time.Now().UTC())
}

type openCodeTokens struct {
	Input, Output, Reasoning *int64
	Cache                    struct {
		Read, Write *int64
	}
}

type openCodeStats struct {
	Range struct {
		From, To *int64
	}
	Steps  *int64
	Tokens openCodeTokens
	Models []struct {
		Model struct {
			ProviderID string
		}
		Steps  *int64
		Tokens openCodeTokens
	}
}

var openCodeCategories = [...]Category{Input, Output, Reasoning, CacheRead, CacheWrite}

type tokenCounts [len(openCodeCategories)]*int64

func (t openCodeTokens) counts() tokenCounts {
	return tokenCounts{t.Input, t.Output, t.Reasoning, t.Cache.Read, t.Cache.Write}
}

func parseOpenCode(data []byte, checked time.Time) Reading {
	r := Reading{Request: OpenCodeUsage}
	var stats openCodeStats
	if json.Unmarshal(data, &stats) != nil || stats.Range.From == nil || stats.Range.To == nil ||
		*stats.Range.From < 0 || *stats.Range.From > *stats.Range.To || time.UnixMilli(*stats.Range.To).UTC().Year() > 9999 {
		r.Error = ErrInvalid
		return r
	}
	r.CheckedAt = checked
	r.Period = Period{From: time.UnixMilli(*stats.Range.From).UTC(), To: time.UnixMilli(*stats.Range.To).UTC()}
	r.Partial = stats.Models == nil
	providers := make(map[string]*tokenCounts)
	var order []string
	var sums [len(openCodeCategories)]int64
	var steps int64
	for _, row := range stats.Models {
		id := row.Model.ProviderID
		if strings.TrimSpace(id) == "" {
			r.Partial = true
			continue
		}
		if providers[id] == nil {
			providers[id] = new(tokenCounts)
			order = append(order, id)
		}
		if row.Steps == nil || *row.Steps < 0 || *row.Steps > math.MaxInt64-steps {
			r.Partial = true
		} else {
			steps += *row.Steps
		}
		counts := providers[id]
		for i, value := range row.Tokens.counts() {
			if value == nil || *value < 0 || *value > math.MaxInt64-sums[i] {
				r.Partial = true
				continue
			}
			sums[i] += *value
			if counts[i] == nil {
				counts[i] = new(int64)
			}
			*counts[i] += *value
		}
	}

	// A truncated model with zero tokens is visible only in the step count.
	if stats.Steps == nil || steps != *stats.Steps {
		r.Partial = true
	}
	for i, total := range stats.Tokens.counts() {
		if total == nil || *total != sums[i] {
			r.Partial = true
		}
	}
	for _, id := range order {
		for i, value := range providers[id] {
			m := Metric{Provider: id, Period: r.Period, Category: openCodeCategories[i], Value: value}
			if value != nil && *value == 0 {
				m.Value = nil
				m.UnconfirmedZero = true
			}
			r.Metrics = append(r.Metrics, m)
		}
	}
	return r
}
