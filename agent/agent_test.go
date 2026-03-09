package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/cajoy/hap-sdk-go/config"
	"github.com/cajoy/hap-sdk-go/emitter"
	"github.com/cajoy/hap-sdk-go/manifest"
	"github.com/cajoy/hap-sdk-go/memory"
)

// testEmitter returns an emitter that writes to a buffer.
func testEmitter() (*emitter.Emitter, *bytes.Buffer) {
	var buf bytes.Buffer
	e := emitter.New(emitter.WithWriter(&buf))
	return e, &buf
}

// parseEvents parses JSONL from the buffer into a slice of maps.
func parseEvents(buf *bytes.Buffer) []map[string]interface{} {
	var events []map[string]interface{}
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if line == "" {
			continue
		}
		var m map[string]interface{}
		if err := json.Unmarshal([]byte(line), &m); err == nil {
			events = append(events, m)
		}
	}
	return events
}

func TestNewDefaults(t *testing.T) {
	a := New()
	if a.emitter == nil {
		t.Fatal("expected default emitter")
	}
	if a.heartbeatInterval != defaultHeartbeatInterval {
		t.Fatalf("expected default heartbeat interval %v, got %v", defaultHeartbeatInterval, a.heartbeatInterval)
	}
	if a.done == nil {
		t.Fatal("expected done channel")
	}
}

func TestNewWithOptions(t *testing.T) {
	e, _ := testEmitter()
	cfg := &config.Config{}
	m := &manifest.Manifest{Version: "1.0"}

	a := New(
		WithEmitter(e),
		WithConfig(cfg),
		WithManifestValue(m),
	)

	if a.emitter != e {
		t.Fatal("expected custom emitter")
	}
	if a.Config() != cfg {
		t.Fatal("expected custom config")
	}
	if a.Manifest() != m {
		t.Fatal("expected custom manifest")
	}
}

func TestNewWithTools(t *testing.T) {
	a := New(WithTools(&stubTool{name: "t1"}, &stubTool{name: "t2"}))
	if len(a.Tools()) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(a.Tools()))
	}
}

func TestNewWithHandlers(t *testing.T) {
	a := New(WithHandlers(&stubHandler{name: "h1"}))
	if len(a.Handlers()) != 1 {
		t.Fatalf("expected 1 handler, got %d", len(a.Handlers()))
	}
}

func TestRunEmitsStartedAndReady(t *testing.T) {
	e, buf := testEmitter()
	a := New(
		WithEmitter(e),
		WithHeartbeatInterval(time.Hour), // no heartbeats during test
	)

	go func() {
		time.Sleep(50 * time.Millisecond)
		a.Stop()
	}()

	a.Run()

	events := parseEvents(buf)
	if len(events) < 3 {
		t.Fatalf("expected at least 3 events (started, ready, stopped), got %d: %v", len(events), events)
	}
	if events[0]["event"] != "agent.started" {
		t.Fatalf("expected first event agent.started, got %v", events[0]["event"])
	}
	if events[1]["event"] != "agent.ready" {
		t.Fatalf("expected second event agent.ready, got %v", events[1]["event"])
	}
}

func TestRunHeartbeat(t *testing.T) {
	e, buf := testEmitter()
	a := New(
		WithEmitter(e),
		WithHeartbeatInterval(30*time.Millisecond),
	)

	go func() {
		time.Sleep(100 * time.Millisecond)
		a.Stop()
	}()

	a.Run()

	events := parseEvents(buf)
	var heartbeats int
	for _, ev := range events {
		if ev["event"] == "agent.heartbeat" {
			heartbeats++
		}
	}
	if heartbeats == 0 {
		t.Fatal("expected at least one heartbeat event")
	}
}

func TestStopEmitsStoppedEvent(t *testing.T) {
	e, buf := testEmitter()
	a := New(
		WithEmitter(e),
		WithHeartbeatInterval(time.Hour),
	)

	go func() {
		time.Sleep(50 * time.Millisecond)
		a.Stop()
	}()

	a.Run()

	events := parseEvents(buf)
	last := events[len(events)-1]
	if last["event"] != "agent.stopped" {
		t.Fatalf("expected last event agent.stopped, got %v", last["event"])
	}
	if last["reason"] != "shutdown" {
		t.Fatalf("expected reason 'shutdown', got %v", last["reason"])
	}
}

func TestSignalHandling(t *testing.T) {
	e, buf := testEmitter()
	a := New(
		WithEmitter(e),
		WithHeartbeatInterval(time.Hour),
	)

	go func() {
		time.Sleep(50 * time.Millisecond)
		syscall.Kill(syscall.Getpid(), syscall.SIGINT)
	}()

	a.Run()

	events := parseEvents(buf)
	last := events[len(events)-1]
	if last["event"] != "agent.stopped" {
		t.Fatalf("expected last event agent.stopped, got %v", last["event"])
	}
	if last["reason"] != "interrupt" {
		t.Fatalf("expected reason 'interrupt', got %v", last["reason"])
	}
}

func TestStopIdempotent(t *testing.T) {
	a := New()
	a.Stop()
	a.Stop() // should not panic
}

// --- test doubles ---

type stubTool struct {
	name string
}

func (s *stubTool) Name() string        { return s.name }
func (s *stubTool) Description() string { return "stub" }
func (s *stubTool) Execute(_ context.Context, _ map[string]interface{}) (interface{}, error) {
	return nil, nil
}

type stubHandler struct {
	name string
}

func (s *stubHandler) Name() string                      { return s.name }
func (s *stubHandler) Handle(_ *Context, _ Message) error { return nil }

// --- recordingHandler captures calls ---

type recordingHandler struct {
	name     string
	messages []Message
}

func (r *recordingHandler) Name() string { return r.name }
func (r *recordingHandler) Handle(_ *Context, msg Message) error {
	r.messages = append(r.messages, msg)
	return nil
}

func TestContextMemoryAccess(t *testing.T) {
	state := memory.NewInMemoryStateStore()
	mem := memory.NewInMemoryMemoryStore()

	ctx := &Context{
		Context:  context.Background(),
		state:    state,
		memStore: mem,
	}

	if ctx.State() != state {
		t.Fatal("expected State() to return state store")
	}
	if ctx.Memory() != mem {
		t.Fatal("expected Memory() to return memory store")
	}
	if ctx.Knowledge() != nil {
		t.Fatal("expected Knowledge() to be nil when not set")
	}
	if ctx.LLM() != nil {
		t.Fatal("expected LLM() to be nil when not set")
	}
}

func TestProcessMessage(t *testing.T) {
	rec := &recordingHandler{name: "rec"}
	a := New(WithHandlers(rec))

	msg := Message{ID: "t1", Type: "chat", Text: "hello"}
	if err := a.ProcessMessage(msg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rec.messages) != 1 {
		t.Fatalf("expected 1 message, got %d", len(rec.messages))
	}
	if rec.messages[0].Text != "hello" {
		t.Fatalf("expected text 'hello', got %q", rec.messages[0].Text)
	}
}

func TestReplyWritesToStderr(t *testing.T) {
	// Capture stderr
	origStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	ctx := &Context{Context: context.Background()}
	ctx.Reply("test reply")

	w.Close()
	os.Stderr = origStderr

	var buf bytes.Buffer
	buf.ReadFrom(r)
	output := buf.String()

	if !strings.Contains(output, "test reply") {
		t.Fatalf("expected stderr to contain 'test reply', got %q", output)
	}
}

func TestRunWithStdinEOF(t *testing.T) {
	e, buf := testEmitter()
	rec := &recordingHandler{name: "rec"}

	// Create a pipe for stdin and close the write end immediately (EOF)
	pr, pw, _ := os.Pipe()
	pw.Close()

	origStdin := os.Stdin
	os.Stdin = pr
	defer func() { os.Stdin = origStdin }()

	a := New(
		WithEmitter(e),
		WithHandlers(rec),
		WithHeartbeatInterval(time.Hour),
	)

	a.Run()

	events := parseEvents(buf)
	last := events[len(events)-1]
	if last["event"] != "agent.stopped" {
		t.Fatalf("expected last event agent.stopped, got %v", last["event"])
	}
	if last["reason"] != "shutdown" {
		t.Fatalf("expected reason 'shutdown', got %v", last["reason"])
	}
}
