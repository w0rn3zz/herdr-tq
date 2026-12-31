// Package codex reads account metrics over the app-server stdio protocol.
package codex

import (
	"bufio"
	"context"
	"encoding/json"
	"os/exec"
	"time"

	"go.asvdev.tech/herdr-tq/internal/usage"
)

const initialize = `{"id":1,"method":"initialize","params":{"clientInfo":{"name":"tq","version":"1"}}}
`

type Queries struct {
	Limits, Tokens bool
}

// Read starts a fresh server because daily buckets carry no verifiable owner.
func Read(ctx context.Context, q Queries) (limits, tokens usage.Reading) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "codex", "app-server", "--stdio")
	fail := func(code usage.ErrorCode) (usage.Reading, usage.Reading) {
		if ctx.Err() != nil {
			code = usage.ErrTimeout
		}
		return usage.Reading{Request: usage.CodexLimits, Error: code}, usage.Reading{Request: usage.CodexUsage, Error: code}
	}
	in, err := cmd.StdinPipe()
	if err != nil {
		return fail(usage.ErrUnavailable)
	}
	defer in.Close()
	out, err := cmd.StdoutPipe()
	if err != nil {
		return fail(usage.ErrUnavailable)
	}
	defer out.Close()
	if cmd.Start() != nil {
		return fail(usage.ErrUnavailable)
	}
	defer func() {
		cmd.Process.Kill()
		cmd.Wait()
	}()
	// A descendant can keep the output pipe open after the server exits.
	stop := context.AfterFunc(ctx, func() { out.Close() })
	defer stop()
	if _, err = in.Write([]byte(initialize)); err != nil {
		return fail(usage.ErrRead)
	}
	limits, tokens = fail(usage.ErrRead)
	scanner := bufio.NewScanner(out)
	scanner.Buffer(nil, 4<<20)
	ready := false
	pending := make(map[int]*usage.Reading)
	requests := `{"method":"initialized"}
`
	if q.Limits {
		pending[2] = &limits
		requests += `{"id":2,"method":"account/rateLimits/read","params":{"excludeResetCreditDetails":true}}
`
	}
	if q.Tokens {
		pending[3] = &tokens
		requests += `{"id":3,"method":"account/usage/read","params":{}}
`
	}
	for scanner.Scan() {
		var msg response
		if json.Unmarshal(scanner.Bytes(), &msg) != nil {
			continue
		}
		if msg.Method != "" {
			if ready && msg.Method == "account/updated" && msg.Params.Reason != "workspaceRoutingReady" {
				return fail(usage.ErrAuth)
			}
			continue
		}
		if !ready {
			if msg.ID != 1 {
				continue
			}
			if msg.Error != nil || len(msg.Result) == 0 || string(msg.Result) == "null" {
				return fail(usage.ErrRead)
			}
			if _, err = in.Write([]byte(requests)); err != nil {
				return fail(usage.ErrRead)
			}
			ready = true
			continue
		}
		r := pending[msg.ID]
		if r == nil {
			continue
		}
		delete(pending, msg.ID)
		r.Error = msg.decode(r)
		if r.Error == "" {
			r.CheckedAt = time.Now().UTC()
		}
		if len(pending) == 0 {
			return
		}
	}
	if ctx.Err() != nil {
		for _, r := range pending {
			r.Error = usage.ErrTimeout
		}
	}
	return
}

type response struct {
	ID     int
	Method string
	Params struct{ Reason string }
	Result json.RawMessage
	Error  *struct{ Code int }
}

func (msg response) decode(r *usage.Reading) usage.ErrorCode {
	if msg.Error == nil {
		return parse(r, msg.Result)
	}
	switch msg.Error.Code {
	case 401, 403:
		return usage.ErrAuth
	case 429:
		return usage.ErrRateLimited
	case -32601:
		return usage.ErrUnavailable
	default:
		return usage.ErrRead
	}
}
