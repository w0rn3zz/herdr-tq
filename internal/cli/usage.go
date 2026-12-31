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
	var account codex.AccountState
	switch source {
	case "owner":
		_, _, account = codex.Read(ctx, false, false)
	case "limits", "codex", "both":
		limits, tokens, owner := codex.Read(ctx, source != "codex", source != "limits")
		account = owner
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
		codex.AccountState
	}{usage.NewReport(time.Now(), readings...), account}
	if json.NewEncoder(out).Encode(response) != nil {
		return 1
	}
	return 0
}
