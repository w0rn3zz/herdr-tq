package cli

import (
	"context"
	"encoding/json"
	"io"
	"time"

	"go.asvdev.tech/herdr-tq/internal/usage"
	"go.asvdev.tech/herdr-tq/internal/usage/codex"
)

func boardUsage(ctx context.Context, source string, out io.Writer) int {
	var readings []usage.Reading
	var since time.Time
	switch source {
	case "owner":
		_, _, since = codex.Read(ctx, false, false)
	case "limits", "codex", "both":
		limits, tokens, at := codex.Read(ctx, source != "codex", source != "limits")
		since = at
		if source != "codex" {
			readings = append(readings, limits)
		}
		if source != "limits" {
			readings = append(readings, tokens)
		}
	case "today", "week":
		days := 0
		if source == "week" {
			days = 7
		}
		readings = append(readings, usage.ReadOpenCode(ctx, days))
	default:
		return 2
	}
	response := struct {
		usage.Report
		AccountSince time.Time `json:"account_since,omitzero"`
	}{usage.NewReport(time.Now(), readings...), since}
	if json.NewEncoder(out).Encode(response) != nil {
		return 1
	}
	return 0
}
