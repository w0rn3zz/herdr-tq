package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.asvdev.tech/herdr-tq/internal/agents"
	"go.asvdev.tech/herdr-tq/internal/model"
	"go.asvdev.tech/herdr-tq/internal/store"
)

func projectQuestion(t *testing.T) (*harness, *agentH, int64) {
	t.Helper()
	h := newHarness(t)
	g, id := startProjectQuestion(h)
	return h, g, id
}

func startProjectQuestion(h *harness) (*agentH, int64) {
	h.Helper()
	s := h.inDev("PROJ-7", SubSpec{})
	must(h.a.ChangeProject(h.ctx, "new", "", "Demo"))(h)
	must(h.a.MoveProject(h.ctx, "PROJ-7", "demo"))(h)
	g := s.start()
	return g, g.ask("Which port?")
}

func TestAnswerRetry(t *testing.T) {
	h, g, id := projectQuestion(t)
	other := g.ask("Which host?")
	h.fx.sendErr = errors.New("send failed")
	if err := h.a.Answer(h.ctx, "demo", id, "80"); !errors.Is(err, h.fx.sendErr) {
		t.Fatalf("send error: %v", err)
	}
	if _, err := h.a.Resolve(h.ctx, id, "80"); !errors.Is(err, h.fx.sendErr) {
		t.Fatalf("board error: %v", err)
	}
	if v := h.show("PROJ-7"); len(v.Requests) != 2 {
		t.Fatalf("lost a question: %+v", v.Requests)
	}
	h.fx.sendErr = nil
	if err := h.a.Answer(h.ctx, "demo", id, "443"); err != nil {
		t.Fatal(err)
	}
	if err := h.a.Answer(h.ctx, "demo", id, "8080"); err == nil {
		t.Fatal("accepted a second answer")
	}
	v := h.show("PROJ-7")
	if len(v.Requests) != 1 || v.Requests[0].ID != other || v.Subtasks[0].Stage != "Dev" || len(h.fx.started) != 1 {
		t.Fatalf("unexpected changes: %+v", v)
	}
	if sent := h.sent(g.Terminal); len(sent) != 1 || !strings.Contains(sent[0], fmt.Sprintf("#%d: 443", id)) {
		t.Fatalf("messages: %v", sent)
	}
	checkAnswerEvent(t, h, id)
}

func checkAnswerEvent(t *testing.T, h *harness, id int64) {
	t.Helper()
	count := 0
	for _, event := range must(h.a.Log(h.ctx, "PROJ-7", 50))(t) {
		if event.Type == "request.answered" {
			count++
			if event.Payload != fmt.Sprintf(`{"answer":"443","id":%d}`, id) {
				t.Fatal(event.Payload)
			}
		}
	}
	if count != 1 {
		t.Fatalf("answer events: %d", count)
	}
}

func TestAnswerUnavailable(t *testing.T) {
	for _, reason := range []string{"gone", "exited", "another space", "no terminal", "replaced run", "shared terminal"} {
		t.Run(reason, func(t *testing.T) {
			h, g, id := projectQuestion(t)
			switch reason {
			case "gone":
				h.fx.kill(g.Terminal)
			case "exited":
				h.fx.dead = map[string]bool{g.Terminal: true}
			case "another space":
				h.fx.spaceOf[g.Terminal] = "other"
			case "shared terminal":
				other := h.inDev("PROJ-8", SubSpec{}).start()
				if err := h.a.store.Write(h.ctx, func(tx *store.Tx) error {
					return tx.BindRun(other.Run, g.Terminal, "", "", "")
				}); err != nil {
					t.Fatal(err)
				}
			default:
				if err := h.a.store.Write(h.ctx, func(tx *store.Tx) error {
					if reason == "no terminal" {
						return tx.BindRun(g.Run, "", "", "", "")
					}
					run, err := tx.RunByID(g.Run)
					if err != nil {
						return err
					}
					if err := tx.FinishRun(g.Run, model.RunLost, "", ""); err != nil {
						return err
					}
					_, err = tx.InsertRun(run)
					return err
				}); err != nil {
					t.Fatal(err)
				}
			}
			if err := h.a.Answer(h.ctx, "demo", id, "80"); err == nil || len(h.fx.sent) != 0 || len(h.show("PROJ-7").Requests) != 1 {
				t.Fatalf("answer: %v, sent: %v", err, h.fx.sent)
			}
		})
	}
}

func TestAnswerConcurrent(t *testing.T) {
	h, g, id := projectQuestion(t)
	start := make(chan struct{})
	done := make(chan error, 2)
	go func() {
		<-start
		done <- h.a.Answer(h.ctx, "demo", id, "80")
	}()
	go func() {
		<-start
		_, err := h.a.Resolve(h.ctx, id, "443")
		done <- err
	}()
	close(start)
	a, b := <-done, <-done
	if (a == nil) == (b == nil) || len(h.sent(g.Terminal)) != 1 || len(h.show("PROJ-7").Requests) != 0 {
		t.Fatalf("results: %v, %v, sent: %v", a, b, h.fx.sent)
	}
}

func TestAnswerPreservesOtherQuestionAfterWatch(t *testing.T) {
	for _, first := range []bool{true, false} {
		t.Run(fmt.Sprintf("answerFirst=%t", first), func(t *testing.T) {
			h, g, id := projectQuestion(t)
			other := g.ask("Which host?")
			if !first {
				id, other = other, id
			}
			if err := h.a.Answer(h.ctx, "demo", id, "confirmed"); err != nil {
				t.Fatal(err)
			}
			state := must(h.fx.State(h.ctx, g.Terminal))(t)
			state.State, state.Since = agents.Working, time.Now().Add(time.Second)
			h.a.Runtime.Exec = &stateExec{fakeExec: *h.fx, state: state}
			h.watch()
			h.watch()
			if v := h.show("PROJ-7"); len(v.Requests) != 1 || v.Requests[0].ID != other {
				t.Fatalf("want open question %d, got %+v", other, v.Requests)
			}
			must(h.a.Resolve(h.ctx, other, "confirmed"))(t)
		})
	}
}

type cancelAfterState struct {
	agents.Executor
	cancel context.CancelFunc
}

func (e cancelAfterState) State(ctx context.Context, term string) (agents.State, error) {
	state, err := e.Executor.State(ctx, term)
	e.cancel()
	return state, err
}

type cancelAfterSend struct {
	agents.Executor
	cancel context.CancelFunc
}

func (e cancelAfterSend) Send(ctx context.Context, term, text string) error {
	err := e.Executor.Send(ctx, term, text)
	e.cancel()
	return err
}

func TestAnswerCancellation(t *testing.T) {
	for _, source := range []string{"chat", "board"} {
		t.Run(source, func(t *testing.T) {
			h, g, id := projectQuestion(t)
			answer := func(ctx context.Context) error {
				if source == "chat" {
					return h.a.Answer(ctx, "demo", id, "443")
				}
				_, err := h.a.Resolve(ctx, id, "443")
				return err
			}
			cancelled, stop := context.WithCancel(h.ctx)
			stop()
			if err := answer(cancelled); !errors.Is(err, context.Canceled) || len(h.sent(g.Terminal)) != 0 {
				t.Fatalf("cancelled before delivery: %v, sent: %v", err, h.fx.sent)
			}
			checking, cancelCheck := context.WithCancel(h.ctx)
			defer cancelCheck()
			h.a.Runtime.Exec = cancelAfterState{h.fx, cancelCheck}
			if err := answer(checking); !errors.Is(err, context.Canceled) || len(h.sent(g.Terminal)) != 0 {
				t.Fatalf("cancelled during terminal check: %v, sent: %v", err, h.fx.sent)
			}
			deliver := func() error {
				ctx, cancel := context.WithCancel(h.ctx)
				defer cancel()
				h.a.Runtime.Exec = cancelAfterSend{h.fx, cancel}
				return answer(ctx)
			}
			h.fx.sendErr = errors.New("send failed")
			if err := deliver(); !errors.Is(err, h.fx.sendErr) || len(h.show("PROJ-7").Requests) != 1 {
				t.Fatalf("failed delivery: %v", err)
			}
			h.fx.sendErr = nil
			if err := deliver(); err != nil {
				t.Fatalf("cancelled after successful delivery: %v", err)
			}
			if len(h.show("PROJ-7").Requests) != 0 || answer(h.ctx) == nil || len(h.sent(g.Terminal)) != 1 {
				t.Fatalf("expected one delivery and a closed question, sent: %v", h.fx.sent)
			}
			checkAnswerEvent(t, h, id)
		})
	}
}

type noSpaceExec struct{ stateExec }

func (e *noSpaceExec) Start(ctx context.Context, spec agents.Spec) (agents.Handle, error) {
	h, err := e.fakeExec.Start(ctx, spec)
	h.Space = ""
	e.state = agents.State{Live: true, TQLabel: spec.Name, Foreground: strings.ToLower(agents.Name(spec.Argv))}
	return h, err
}

func TestAnswerAfterTicketChange(t *testing.T) {
	fx := &noSpaceExec{}
	h := newHarness(t, fx)
	s := h.sub("PROJ-7", SubSpec{})
	s.move("Research")
	must(h.a.ChangeProject(h.ctx, "new", "", "Demo"))(t)
	must(h.a.MoveProject(h.ctx, "PROJ-7", "demo"))(t)
	g := s.start()
	id := g.ask("Port?")
	doc := h.doc("PROJ-7")
	doc.Ticket = "PROJ-8"
	h.edit("PROJ-7", doc)
	original := fx.state.TQLabel
	fx.state.TQLabel = strings.Replace(original, "PROJ-7", "PROJ-8", 1)
	if err := h.a.Answer(h.ctx, "demo", id, "80"); err == nil || len(h.sent(g.Terminal)) != 0 {
		t.Fatal("accepted the new ticket's label")
	}
	fx.state.TQLabel = original
	if err := h.a.Answer(h.ctx, "demo", id, "443"); err != nil {
		t.Fatal(err)
	}
	if rep := g.report("success", "ready"); rep.Terminal != g.Terminal || rep.To != "Dev" {
		t.Fatalf("expected to continue in %s, got %+v", g.Terminal, rep)
	}
	must(h.a.Resolve(h.ctx, g.ask("Host?"), "example.com"))(t)
	if len(h.sent(g.Terminal)) != 3 {
		t.Fatal(h.fx.sent)
	}
}

func TestAnswerRetryAfterForeignActivity(t *testing.T) {
	for _, mismatch := range []string{"space", "agent", "missing agent", "label", "shared terminal"} {
		t.Run(mismatch, func(t *testing.T) {
			var h *harness
			fx := &stateExec{}
			if mismatch == "label" {
				bg := &noSpaceExec{}
				h, fx = newHarness(t, bg), &bg.stateExec
			} else {
				h = newHarness(t, fx)
			}
			g, id := startProjectQuestion(h)
			if mismatch != "label" {
				fx.state = must(h.fx.State(h.ctx, g.Terminal))(t)
			}
			original := fx.state
			fx.state.State, fx.state.Since = agents.Working, time.Now().Add(time.Second)
			var restore func()
			switch mismatch {
			case "space":
				fx.state.Space = "foreign"
			case "agent":
				fx.state.Foreground = "another-agent"
			case "missing agent":
				fx.state.Foreground = ""
			case "label":
				fx.state.TQLabel += " changed"
			case "shared terminal":
				other := h.inDev("PROJ-8", SubSpec{}).start()
				bind := func(term string) {
					t.Helper()
					if err := h.a.store.Write(h.ctx, func(tx *store.Tx) error {
						return tx.BindRun(other.Run, term, "", fx.spaceOf[other.Terminal], "")
					}); err != nil {
						t.Fatal(err)
					}
				}
				bind(g.Terminal)
				restore = func() { bind(other.Terminal) }
			}
			if err := h.a.Answer(h.ctx, "demo", id, "80"); err == nil {
				t.Fatal("sent to a foreign session")
			}
			h.watch()
			if v := h.show("PROJ-7"); len(v.Requests) != 1 || v.Requests[0].ID != id {
				t.Fatalf("want question %d after watch, got %+v", id, v.Requests)
			}
			fx.state = original
			if restore != nil {
				restore()
			}
			if err := h.a.Answer(h.ctx, "demo", id, "443"); err != nil {
				t.Fatal(err)
			}
			if len(h.sent(g.Terminal)) != 1 || len(h.show("PROJ-7").Requests) != 0 {
				t.Fatalf("expected one delivery, got %v", h.fx.sent)
			}
			checkAnswerEvent(t, h, id)
		})
	}
}

func TestWatchIgnoresActivityBeforeTerminalRebind(t *testing.T) {
	h, g, id := projectQuestion(t)
	state := must(h.fx.State(h.ctx, g.Terminal))(t)
	state.State, state.Since = agents.Working, time.Now().Add(time.Second)
	var snapshot store.Run
	if err := h.a.store.Write(h.ctx, func(tx *store.Tx) error {
		var err error
		snapshot, err = tx.RunByID(g.Run)
		if err != nil {
			return err
		}
		return tx.BindRun(g.Run, "t9", snapshot.Session, snapshot.Space, "")
	}); err != nil {
		t.Fatal(err)
	}
	if err := h.a.judgeRun(h.ctx, snapshot, state, time.Now()); err != nil {
		t.Fatal(err)
	}
	if v := h.show("PROJ-7"); len(v.Requests) != 1 || v.Requests[0].ID != id {
		t.Fatalf("stale activity closed question %d: %+v", id, v.Requests)
	}
}
