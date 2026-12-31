package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"sync"
	"time"

	"go.asvdev.tech/herdr-tq/internal/config"
	"go.asvdev.tech/herdr-tq/internal/i18n"
	"go.asvdev.tech/herdr-tq/internal/usage"
	"go.asvdev.tech/herdr-tq/internal/usage/codex"
)

func runUsage(ctx context.Context, args []string, out, stderr io.Writer, now func() time.Time) int {
	c := newCmd("usage")
	var only multi
	c.fs.Var(&only, "only", "")
	days := c.fs.Int("days", 0, "")
	invalid := func() int {
		cmd, _ := lookup("usage")
		fmt.Fprintln(stderr, usageErr("usage: %s", cmd.usage()))
		return 2
	}
	pos, err := c.parse(args)
	if err != nil || len(pos) != 0 || !*c.json || (*days != 0 && *days != 7) {
		return invalid()
	}
	all := len(only) == 0
	q := codex.Queries{Limits: all, Tokens: all}
	local := all
	for _, name := range only {
		switch name {
		case "codex-limits":
			q.Limits = true
		case "codex-usage":
			q.Tokens = true
		case "opencode-usage":
			local = true
		default:
			return invalid()
		}
	}
	var limits, tokens, stats usage.Reading
	var wg sync.WaitGroup
	if q.Limits || q.Tokens {
		wg.Go(func() { limits, tokens = codex.Read(ctx, q) })
	}
	if local {
		stats = usage.ReadOpenCode(ctx, *days)
	}
	wg.Wait()
	var readings []usage.Reading
	if q.Limits {
		readings = append(readings, limits)
	}
	if q.Tokens {
		readings = append(readings, tokens)
	}
	if local {
		readings = append(readings, stats)
	}
	if json.NewEncoder(out).Encode(usage.NewReport(now(), readings...)) != nil {
		fmt.Fprintln(stderr, i18n.T("could not write usage report"))
		return 1
	}
	return 0
}

func boardUsage(ctx context.Context, source string, out io.Writer) int {
	var readings []usage.Reading
	var account codex.AccountState
	switch source {
	case "agents":
		paths, err := config.DefaultPaths()
		if err != nil {
			return 1
		}
		cfg, err := config.Load(paths.Config)
		if err != nil || json.NewEncoder(out).Encode(usageAgents(cfg.Agents)) != nil {
			return 1
		}
		return 0
	case "owner", "limits", "codex", "both":
		q := codex.Queries{
			Limits: source == "limits" || source == "both",
			Tokens: source == "codex" || source == "both",
		}
		limits, tokens, owner := codex.ReadForBoard(ctx, q)
		account = owner
		if q.Limits {
			readings = append(readings, limits)
		}
		if q.Tokens {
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

func usageAgents(commands map[string][]string) []string {
	seen := map[string]bool{}
	for _, args := range commands {
		if len(args) == 0 {
			continue
		}
		name := filepath.Base(args[0])
		if (name == "wrapper" || name == "env") && len(args) > 1 {
			name = filepath.Base(args[1])
		}
		seen[name] = true
	}
	names := []string{}
	for _, name := range []string{"codex", "opencode", "claude"} {
		if seen[name] {
			names = append(names, name)
		}
	}
	return names
}
