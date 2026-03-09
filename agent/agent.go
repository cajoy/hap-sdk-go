package agent

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/cajoy/hap-sdk-go/config"
	"github.com/cajoy/hap-sdk-go/emitter"
	"github.com/cajoy/hap-sdk-go/llm"
	"github.com/cajoy/hap-sdk-go/manifest"
	"github.com/cajoy/hap-sdk-go/memory"
)

const defaultHeartbeatInterval = 10 * time.Second

// Agent is the core lifecycle manager for an HAP agent.
type Agent struct {
	manifest *manifest.Manifest
	config   *config.Config
	emitter  *emitter.Emitter
	tools    []Tool
	handlers []Handler

	state     memory.StateStore
	memStore  memory.MemoryStore
	knowledge memory.KnowledgeStore
	llm       *llm.Client

	heartbeatInterval time.Duration
	startedAt         time.Time
	done              chan struct{}
}

// New creates a new Agent with the given options.
func New(opts ...Option) *Agent {
	a := &Agent{
		emitter:           emitter.New(),
		heartbeatInterval: defaultHeartbeatInterval,
		done:              make(chan struct{}),
	}
	for _, opt := range opts {
		opt(a)
	}
	return a
}

// Manifest returns the loaded manifest, if any.
func (a *Agent) Manifest() *manifest.Manifest { return a.manifest }

// Config returns the agent config, if any.
func (a *Agent) Config() *config.Config { return a.config }

// Tools returns the registered tools.
func (a *Agent) Tools() []Tool { return a.tools }

// Handlers returns the registered handlers.
func (a *Agent) Handlers() []Handler { return a.handlers }

// ProcessMessage dispatches a message through all registered handlers.
func (a *Agent) ProcessMessage(msg Message) error {
	ctx := &Context{
		Context:   context.Background(),
		agent:     a,
		state:     a.state,
		memStore:  a.memStore,
		knowledge: a.knowledge,
		llm:       a.llm,
	}
	for _, h := range a.handlers {
		if err := h.Handle(ctx, msg); err != nil {
			return err
		}
	}
	return nil
}

// Run starts the agent lifecycle. It blocks until Stop is called or a
// termination signal is received.
func (a *Agent) Run() {
	a.startedAt = time.Now()

	a.emitter.Emit(emitter.NewAgentStarted())
	a.emitter.Emit(emitter.NewAgentReady())

	ticker := time.NewTicker(a.heartbeatInterval)
	defer ticker.Stop()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	// If handlers registered, read stdin in background
	if len(a.handlers) > 0 {
		go a.readStdin()
	}

	for {
		select {
		case <-ticker.C:
			uptime := time.Since(a.startedAt)
			a.emitter.Emit(emitter.NewAgentHeartbeat(uptime))
		case sig := <-sigCh:
			a.emitter.Emit(emitter.NewAgentStopped(sig.String()))
			return
		case <-a.done:
			a.emitter.Emit(emitter.NewAgentStopped("shutdown"))
			return
		}
	}
}

// Stop signals the agent to shut down gracefully.
func (a *Agent) Stop() {
	select {
	case <-a.done:
		// already closed
	default:
		close(a.done)
	}
}

func (a *Agent) readStdin() {
	scanner := bufio.NewScanner(os.Stdin)
	taskCounter := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		taskCounter++
		taskID := fmt.Sprintf("q-%d", taskCounter)
		a.emitter.Emit(emitter.NewTaskStarted(taskID))

		msg := Message{ID: taskID, Type: "chat", Text: line}
		if err := a.ProcessMessage(msg); err != nil {
			a.emitter.Emit(emitter.NewTaskFailed(taskID, err.Error()))
		} else {
			a.emitter.Emit(emitter.NewTaskCompleted(taskID, "answered"))
		}
	}
	a.Stop() // EOF -> graceful shutdown
}
