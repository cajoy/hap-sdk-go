package agent

import (
	"time"

	"github.com/cajoy/hap-sdk-go/config"
	"github.com/cajoy/hap-sdk-go/emitter"
	"github.com/cajoy/hap-sdk-go/llm"
	"github.com/cajoy/hap-sdk-go/manifest"
	"github.com/cajoy/hap-sdk-go/memory"
)

// Option configures an Agent.
type Option func(*Agent)

// WithManifest loads a hap.yaml manifest from the given path.
func WithManifest(path string) Option {
	return func(a *Agent) {
		m, err := manifest.Load(path)
		if err == nil {
			a.manifest = m
		}
	}
}

// WithManifestValue sets the manifest directly.
func WithManifestValue(m *manifest.Manifest) Option {
	return func(a *Agent) {
		a.manifest = m
	}
}

// WithConfig sets the SDK config.
func WithConfig(cfg *config.Config) Option {
	return func(a *Agent) {
		a.config = cfg
	}
}

// WithEmitter sets a custom emitter (default: stdout).
func WithEmitter(e *emitter.Emitter) Option {
	return func(a *Agent) {
		a.emitter = e
	}
}

// WithTools registers tools with the agent.
func WithTools(tools ...Tool) Option {
	return func(a *Agent) {
		a.tools = append(a.tools, tools...)
	}
}

// WithHandlers registers handlers with the agent.
func WithHandlers(handlers ...Handler) Option {
	return func(a *Agent) {
		a.handlers = append(a.handlers, handlers...)
	}
}

// WithHeartbeatInterval overrides the default 10s heartbeat interval.
func WithHeartbeatInterval(d time.Duration) Option {
	return func(a *Agent) {
		a.heartbeatInterval = d
	}
}

// WithState sets the state store.
func WithState(s memory.StateStore) Option {
	return func(a *Agent) { a.state = s }
}

// WithMemoryStore sets the memory store.
func WithMemoryStore(m memory.MemoryStore) Option {
	return func(a *Agent) { a.memStore = m }
}

// WithKnowledge sets the knowledge store.
func WithKnowledge(k memory.KnowledgeStore) Option {
	return func(a *Agent) { a.knowledge = k }
}

// WithLLM sets the LLM client.
func WithLLM(c *llm.Client) Option {
	return func(a *Agent) { a.llm = c }
}
