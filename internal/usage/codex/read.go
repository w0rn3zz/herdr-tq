// Package codex reads account metrics over the app-server stdio protocol.
package codex

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"go.asvdev.tech/herdr-tq/internal/usage"
)

const initialize = `{"id":1,"method":"initialize","params":{"clientInfo":{"name":"tq","version":"1"}}}
`

const initialized = `{"method":"initialized"}
`
const accountRequest = `{"id":4,"method":"account/read","params":{"refreshToken":false}}
`
const limitsRequest = `{"id":2,"method":"account/rateLimits/read","params":{"excludeResetCreditDetails":true}}
`
const usageRequest = `{"id":3,"method":"account/usage/read","params":{}}
`

type Queries struct {
	Limits, Tokens bool
}

type AccountState struct {
	Since       time.Time `json:"account_since,omitzero"`
	Invalidated bool      `json:"account_invalidated,omitempty"`
}

func Read(ctx context.Context, q Queries) (limits, tokens usage.Reading) {
	limits, tokens, _ = read(ctx, q, false)
	return
}

// The board retains readings across invocations, so it must verify the owner in the same server.
func ReadForBoard(ctx context.Context, q Queries) (usage.Reading, usage.Reading, AccountState) {
	return read(ctx, q, true)
}

func read(ctx context.Context, q Queries, checkOwner bool) (limits, tokens usage.Reading, account AccountState) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "codex", "app-server", "--stdio")
	fail := func(code usage.ErrorCode) (usage.Reading, usage.Reading, AccountState) {
		if code == usage.ErrAuth {
			account = AccountState{Invalidated: true}
		}
		if ctx.Err() != nil {
			code = usage.ErrTimeout
		}
		discard := func(request usage.Request, r usage.Reading) usage.Reading {
			if checkOwner && r.Error == usage.ErrRateLimited {
				return usage.Reading{Request: request, Error: r.Error, RetryAt: r.RetryAt}
			}
			return usage.Reading{Request: request, Error: code}
		}
		return discard(usage.CodexLimits, limits), discard(usage.CodexUsage, tokens), account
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
	limits, tokens, account = fail(usage.ErrRead)
	scanner := bufio.NewScanner(out)
	scanner.Buffer(nil, 4<<20)
	ready := false
	pending := map[int]*usage.Reading{}
	requests := initialized
	if checkOwner {
		requests += accountRequest
	}
	if q.Limits {
		pending[2] = &limits
		requests += limitsRequest
	}
	if q.Tokens {
		pending[3] = &tokens
		requests += usageRequest
	}
	ownerPending := checkOwner
	var ownerError usage.ErrorCode
	for scanner.Scan() {
		var msg response
		if json.Unmarshal(scanner.Bytes(), &msg) != nil {
			continue
		}
		if msg.Method != "" {
			if ready && msg.Method == "account/updated" && msg.Params.Reason != "workspaceRoutingReady" {
				if !checkOwner {
					return fail(usage.ErrAuth)
				}
				ownerPending = false
				ownerError = usage.ErrAuth
				if len(pending) == 0 {
					break
				}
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
		if msg.ID == 4 && ownerPending {
			ownerPending = false
			// Outstanding requests can still supply Retry-After even when the owner check failed.
			if msg.Error != nil {
				ownerError = msg.Error.category()
			} else {
				account.Since = accountSince(msg.Result)
				if account.Since.IsZero() {
					ownerError = usage.ErrAuth
				}
			}
		} else if r := pending[msg.ID]; r != nil {
			delete(pending, msg.ID)
			r.Error = msg.decode(r)
			if r.Error == "" {
				r.CheckedAt = time.Now().UTC()
			}
		}
		if len(pending) == 0 && !ownerPending {
			break
		}
	}
	if ownerPending {
		return fail(usage.ErrRead)
	}
	if ownerError != "" {
		return fail(ownerError)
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
	Error  *rpcError
}

type rpcError struct {
	Code int
	Data json.RawMessage
}

func (msg response) decode(r *usage.Reading) usage.ErrorCode {
	if msg.Error == nil {
		return parse(r, msg.Result)
	}
	if msg.Error.Code == 429 {
		var details struct {
			RetryAfterSeconds int64
			Headers           struct {
				RetryAfter string `json:"Retry-After"`
			}
		}
		if json.Unmarshal(msg.Error.Data, &details) == nil {
			seconds := details.RetryAfterSeconds
			if seconds == 0 {
				seconds, _ = strconv.ParseInt(details.Headers.RetryAfter, 10, 32)
			}
			if seconds > 0 && seconds <= 1<<31-1 {
				r.RetryAt = time.Now().UTC().Add(time.Duration(seconds) * time.Second)
			} else if at, err := time.Parse(time.RFC1123, details.Headers.RetryAfter); err == nil {
				r.RetryAt = at.UTC()
			}
		}
	}
	return msg.Error.category()
}

func (e rpcError) category() usage.ErrorCode {
	switch e.Code {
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

// Only the cache invalidation time leaves the CLI. Keep the owner digest local.
func accountSince(raw json.RawMessage) time.Time {
	var result struct {
		UserID           string
		Account          *struct{ Email, WorkspaceName string }
		WorkspaceRouting struct{ ChatGPTAccountID string }
	}
	if json.Unmarshal(raw, &result) != nil || result.Account == nil {
		return time.Time{}
	}
	user := result.UserID
	if user == "" {
		user = result.Account.Email
	}
	if user == "" {
		return time.Time{}
	}

	dir, err := os.UserCacheDir()
	if err != nil {
		return time.Time{}
	}
	dir = filepath.Join(dir, "tq")
	path := filepath.Join(dir, "codex-owner")
	key, _ := json.Marshal([]string{user, result.WorkspaceRouting.ChatGPTAccountID, result.Account.WorkspaceName})
	digest := sha256.Sum256(key)
	if file, err := os.Open(path); err == nil {
		defer file.Close()
		data, err := io.ReadAll(io.LimitReader(file, sha256.Size+1))
		if err == nil && bytes.Equal(data, digest[:]) {
			return ownerTime(file)
		}
	}
	if os.MkdirAll(dir, 0700) != nil {
		return time.Time{}
	}
	f, err := os.CreateTemp(dir, ".owner-*")
	if err != nil {
		return time.Time{}
	}
	defer os.Remove(f.Name())
	_, err = f.Write(digest[:])
	stamp := ownerTime(f)
	if f.Close() != nil || err != nil || stamp.IsZero() || os.Rename(f.Name(), path) != nil {
		return time.Time{}
	}
	return stamp
}

// Another board-usage process can replace the path while this descriptor is open.
func ownerTime(f *os.File) time.Time {
	if info, err := f.Stat(); err == nil {
		return info.ModTime().UTC()
	}
	return time.Time{}
}
