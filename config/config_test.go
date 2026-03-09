package config

import (
	"os"
	"path/filepath"
	"testing"
)

const fullYAML = `
llm:
  provider: "anthropic"
  model: "claude-sonnet-4-6"
  fallback: "ollama/llama3"

memory:
  state:
    backend: "redis"
  store:
    backend: "postgres"
    path: "/data/db"
  knowledge:
    backend: "local"
    sources:
      - path: "knowledge/"
        format: "markdown"

tools:
  mcp_servers:
    - name: "search"
      transport: "stdio"
      command: "search-server"
  functions:
    - "lookup-customer"
    - "search-tickets"

server:
  chat:
    transport: "sse"
    path: "/stream"
    port: 9090
  a2a:
    transport: "grpc"
    path: "/rpc"
    port: 9091

a2a:
  enabled: true
  agent_card:
    name: "support-agent"
    description: "AI-powered customer support agent"
    capabilities: ["resolve-ticket", "customer-history"]

observe:
  trace_sampling: 0.5
`

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "agent.config.yaml")
	if err := os.WriteFile(path, []byte(fullYAML), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	tests := []struct {
		name string
		got  any
		want any
	}{
		{"llm.provider", cfg.LLM.Provider, "anthropic"},
		{"llm.model", cfg.LLM.Model, "claude-sonnet-4-6"},
		{"llm.fallback", cfg.LLM.Fallback, "ollama/llama3"},
		{"llm.endpoint", cfg.LLM.Endpoint, (*string)(nil)},
		{"memory.state.backend", cfg.Memory.State.Backend, "redis"},
		{"memory.store.backend", cfg.Memory.Store.Backend, "postgres"},
		{"memory.store.path", cfg.Memory.Store.Path, "/data/db"},
		{"memory.knowledge.backend", cfg.Memory.Knowledge.Backend, "local"},
		{"memory.knowledge.sources_len", len(cfg.Memory.Knowledge.Sources), 1},
		{"tools.mcp_servers_len", len(cfg.Tools.MCPServers), 1},
		{"tools.mcp_servers[0].name", cfg.Tools.MCPServers[0].Name, "search"},
		{"tools.functions_len", len(cfg.Tools.Functions), 2},
		{"server.chat.transport", cfg.Server.Chat.Transport, "sse"},
		{"server.chat.port", cfg.Server.Chat.Port, 9090},
		{"server.chat.path", cfg.Server.Chat.Path, "/stream"},
		{"server.a2a.port", cfg.Server.A2A.Port, 9091},
		{"a2a.enabled", cfg.A2A.Enabled, true},
		{"a2a.agent_card.name", cfg.A2A.AgentCard.Name, "support-agent"},
		{"a2a.agent_card.capabilities_len", len(cfg.A2A.AgentCard.Capabilities), 2},
		{"observe.trace_sampling", cfg.Observe.TraceSampling, 0.5},
		{"observe.otel_endpoint", cfg.Observe.OTelEndpoint, (*string)(nil)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %v, want %v", tt.got, tt.want)
			}
		})
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load("/nonexistent/agent.config.yaml")
	if err == nil {
		t.Fatal("expected error for missing file, got nil")
	}
}

func TestLoadBytesMinimal(t *testing.T) {
	cfg, err := LoadBytes([]byte(`
llm:
  provider: "openai"
  model: "gpt-4"
`))
	if err != nil {
		t.Fatalf("LoadBytes() error: %v", err)
	}

	if cfg.LLM.Provider != "openai" {
		t.Errorf("llm.provider = %q, want %q", cfg.LLM.Provider, "openai")
	}
	if cfg.LLM.Model != "gpt-4" {
		t.Errorf("llm.model = %q, want %q", cfg.LLM.Model, "gpt-4")
	}
}

func TestDefaults(t *testing.T) {
	cfg, err := LoadBytes([]byte("{}"))
	if err != nil {
		t.Fatalf("LoadBytes() error: %v", err)
	}

	tests := []struct {
		name string
		got  any
		want any
	}{
		{"server.chat.port", cfg.Server.Chat.Port, 8080},
		{"server.chat.path", cfg.Server.Chat.Path, "/chat"},
		{"server.chat.transport", cfg.Server.Chat.Transport, "websocket"},
		{"server.a2a.port", cfg.Server.A2A.Port, 8080},
		{"server.a2a.path", cfg.Server.A2A.Path, "/a2a"},
		{"server.a2a.transport", cfg.Server.A2A.Transport, "jsonrpc"},
		{"observe.trace_sampling", cfg.Observe.TraceSampling, 1.0},
		{"memory.state.backend", cfg.Memory.State.Backend, "memory"},
		{"memory.store.backend", cfg.Memory.Store.Backend, "sqlite"},
		{"memory.store.path", cfg.Memory.Store.Path, ".hap/memory.db"},
		{"memory.knowledge.backend", cfg.Memory.Knowledge.Backend, "local"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %v, want %v", tt.got, tt.want)
			}
		})
	}
}

func TestMustLoadPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("MustLoad did not panic on missing file")
		}
	}()
	MustLoad("/nonexistent/agent.config.yaml")
}
