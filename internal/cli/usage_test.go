package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
