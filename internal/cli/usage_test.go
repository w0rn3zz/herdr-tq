package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.asvdev.tech/herdr-tq/internal/usage"
)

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
	for _, responses := range []string{limited + "\n" + tokens + "\n" + failed, failed + "\n" + tokens + "\n" + limited} {
		server := `#!/bin/sh
set -eu
read -r init
echo '{"id":1,"result":{}}'
for i in 1 2 3 4; do read -r line; done
echo '` + responses + `'
`
		if err := os.WriteFile(filepath.Join(dir, "codex"), []byte(server), 0700); err != nil {
			t.Fatal(err)
		}
		var out, stderr bytes.Buffer
		before := time.Now()
		if Run(t.Context(), []string{"board-usage", "both"}, &out, &stderr) != 0 || stderr.Len() != 0 || strings.Contains(out.String(), "secret") {
			t.Fatal("failed or unsafe output")
		}
		var report usage.Report
		if json.Unmarshal(out.Bytes(), &report) != nil || len(report.Limits) != 1 || len(report.Usage) != 1 {
			t.Fatal("invalid report")
		}
		limit, days := report.Limits[0], report.Usage[0]
		if limit.Error != usage.ErrRateLimited || limit.RetryAt.Before(before.Add(20*time.Minute)) {
			t.Error("lost retry deadline")
		}
		if days.Error != usage.ErrRead || len(days.Metrics) != 0 || !days.CheckedAt.IsZero() || strings.Contains(out.String(), "account_since") {
			t.Error("retained unverified data")
		}
	}
}
