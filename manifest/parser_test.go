package manifest

import (
	"os"
	"path/filepath"
	"testing"
)

const fullManifestYAML = `version: "1.0"
agent:
  name: test-agent
  version: 2.0.0
  description: A test agent
  author: tester
  license: MIT
  tags: [ai, test, demo]
mind:
  default: claude-sonnet-4-6
  supported: [claude-sonnet-4-6, gpt-4o]
credentials:
  required:
    - name: API_KEY
      description: Main API key
  optional:
    - name: CACHE_URL
      description: Optional cache
instructions:
  path: ./prompts
  format: markdown
  hot_reload: true
  supported: [summarize, classify]
  not_supported: [generate-images]
activation:
  mode: continuous
  schedule: "0 9 * * MON-FRI"
interfaces:
  task:
    format: json
    schema: ./schemas/task.json
  chat:
    protocol: websocket
  human_feedback:
    async: true
a2a:
  enabled: true
  capabilities:
    - name: summarize
      input: text
      description: Summarize text
    - name: classify
      input: text
      description: Classify text
  accepts: [summarize, classify, translate]
reporting:
  default: stdout
  adapters:
    - name: datadog
      config_env: DD_API_KEY
conduct:
  guardrails: [no-pii, rate-limit, cost-cap]
  failure_protocol: report_and_pause
debug:
  enabled: true
  interface: http
  auth: true
cost_estimate:
  llm_cost_per_task: "$0.02"
  typical_monthly_llm: "$50"
  required_subscriptions: [openai, anthropic]
registry:
  url: ghcr.io
  namespace: acme/agents
`

const minimalManifestYAML = `version: "1.0"
agent:
  name: minimal-agent
  version: 0.1.0
`

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   []byte
		wantErr bool
		check   func(t *testing.T, m *Manifest)
	}{
		{
			name:    "full 13-section manifest",
			input:   []byte(fullManifestYAML),
			wantErr: false,
			check: func(t *testing.T, m *Manifest) {
				t.Helper()
				if m.Version != "1.0" {
					t.Errorf("version = %q, want %q", m.Version, "1.0")
				}
				if m.Agent.Name != "test-agent" {
					t.Errorf("agent.name = %q, want %q", m.Agent.Name, "test-agent")
				}
				if m.Agent.Version != "2.0.0" {
					t.Errorf("agent.version = %q, want %q", m.Agent.Version, "2.0.0")
				}
				if m.Agent.Author != "tester" {
					t.Errorf("agent.author = %q, want %q", m.Agent.Author, "tester")
				}
				if len(m.Agent.Tags) != 3 {
					t.Errorf("len(agent.tags) = %d, want 3", len(m.Agent.Tags))
				}
				// Mind
				if m.Mind == nil {
					t.Fatal("mind should not be nil")
				}
				if m.Mind.Default != "claude-sonnet-4-6" {
					t.Errorf("mind.default = %q, want %q", m.Mind.Default, "claude-sonnet-4-6")
				}
				if len(m.Mind.Supported) != 2 {
					t.Errorf("len(mind.supported) = %d, want 2", len(m.Mind.Supported))
				}
				// Credentials
				if m.Credentials == nil {
					t.Fatal("credentials should not be nil")
				}
				if len(m.Credentials.Required) != 1 {
					t.Errorf("len(credentials.required) = %d, want 1", len(m.Credentials.Required))
				}
				if len(m.Credentials.Optional) != 1 {
					t.Errorf("len(credentials.optional) = %d, want 1", len(m.Credentials.Optional))
				}
				// Instructions
				if m.Instructions == nil {
					t.Fatal("instructions should not be nil")
				}
				if m.Instructions.Format != "markdown" {
					t.Errorf("instructions.format = %q, want %q", m.Instructions.Format, "markdown")
				}
				if !m.Instructions.HotReload {
					t.Error("instructions.hot_reload should be true")
				}
				if len(m.Instructions.Supported) != 2 {
					t.Errorf("len(instructions.supported) = %d, want 2", len(m.Instructions.Supported))
				}
				if len(m.Instructions.NotSupported) != 1 {
					t.Errorf("len(instructions.not_supported) = %d, want 1", len(m.Instructions.NotSupported))
				}
				// Activation
				if m.Activation == nil {
					t.Fatal("activation should not be nil")
				}
				if m.Activation.Mode != "continuous" {
					t.Errorf("activation.mode = %q, want %q", m.Activation.Mode, "continuous")
				}
				if m.Activation.Schedule != "0 9 * * MON-FRI" {
					t.Errorf("activation.schedule = %q, want %q", m.Activation.Schedule, "0 9 * * MON-FRI")
				}
				// Interfaces
				if m.Interfaces == nil {
					t.Fatal("interfaces should not be nil")
				}
				if m.Interfaces.Task == nil || m.Interfaces.Task.Format != "json" {
					t.Error("interfaces.task.format should be json")
				}
				if m.Interfaces.Chat == nil || m.Interfaces.Chat.Protocol != "websocket" {
					t.Error("interfaces.chat.protocol should be websocket")
				}
				if m.Interfaces.HumanFeedback == nil || !m.Interfaces.HumanFeedback.Async {
					t.Error("interfaces.human_feedback.async should be true")
				}
				// A2A
				if m.A2A == nil {
					t.Fatal("a2a should not be nil")
				}
				if !m.A2A.Enabled {
					t.Error("a2a.enabled should be true")
				}
				if len(m.A2A.Capabilities) != 2 {
					t.Errorf("len(a2a.capabilities) = %d, want 2", len(m.A2A.Capabilities))
				}
				if len(m.A2A.Accepts) != 3 {
					t.Errorf("len(a2a.accepts) = %d, want 3", len(m.A2A.Accepts))
				}
				// Reporting
				if m.Reporting == nil {
					t.Fatal("reporting should not be nil")
				}
				if m.Reporting.Default != "stdout" {
					t.Errorf("reporting.default = %q, want %q", m.Reporting.Default, "stdout")
				}
				if len(m.Reporting.Adapters) != 1 {
					t.Errorf("len(reporting.adapters) = %d, want 1", len(m.Reporting.Adapters))
				}
				// Conduct
				if m.Conduct == nil {
					t.Fatal("conduct should not be nil")
				}
				if len(m.Conduct.Guardrails) != 3 {
					t.Errorf("len(conduct.guardrails) = %d, want 3", len(m.Conduct.Guardrails))
				}
				if m.Conduct.FailureProtocol != "report_and_pause" {
					t.Errorf("conduct.failure_protocol = %q, want %q", m.Conduct.FailureProtocol, "report_and_pause")
				}
				// Debug
				if m.Debug == nil {
					t.Fatal("debug should not be nil")
				}
				if !m.Debug.Enabled {
					t.Error("debug.enabled should be true")
				}
				if m.Debug.Interface != "http" {
					t.Errorf("debug.interface = %q, want %q", m.Debug.Interface, "http")
				}
				// CostEstimate
				if m.CostEstimate == nil {
					t.Fatal("cost_estimate should not be nil")
				}
				if m.CostEstimate.LLMCostPerTask != "$0.02" {
					t.Errorf("cost_estimate.llm_cost_per_task = %q, want %q", m.CostEstimate.LLMCostPerTask, "$0.02")
				}
				if len(m.CostEstimate.RequiredSubscriptions) != 2 {
					t.Errorf("len(cost_estimate.required_subscriptions) = %d, want 2", len(m.CostEstimate.RequiredSubscriptions))
				}
				// Registry
				if m.Registry == nil {
					t.Fatal("registry should not be nil")
				}
				if m.Registry.URL != "ghcr.io" {
					t.Errorf("registry.url = %q, want %q", m.Registry.URL, "ghcr.io")
				}
				if m.Registry.Namespace != "acme/agents" {
					t.Errorf("registry.namespace = %q, want %q", m.Registry.Namespace, "acme/agents")
				}
			},
		},
		{
			name:    "minimal manifest",
			input:   []byte(minimalManifestYAML),
			wantErr: false,
			check: func(t *testing.T, m *Manifest) {
				t.Helper()
				if m.Version != "1.0" {
					t.Errorf("version = %q, want %q", m.Version, "1.0")
				}
				if m.Agent.Name != "minimal-agent" {
					t.Errorf("agent.name = %q, want %q", m.Agent.Name, "minimal-agent")
				}
				if m.Agent.Version != "0.1.0" {
					t.Errorf("agent.version = %q, want %q", m.Agent.Version, "0.1.0")
				}
				if m.Mind != nil {
					t.Error("mind should be nil for minimal manifest")
				}
				if m.Activation != nil {
					t.Error("activation should be nil for minimal manifest")
				}
				if m.Interfaces != nil {
					t.Error("interfaces should be nil for minimal manifest")
				}
				if m.A2A != nil {
					t.Error("a2a should be nil for minimal manifest")
				}
			},
		},
		{
			name:    "empty input",
			input:   []byte{},
			wantErr: true,
			check:   nil,
		},
		{
			name:    "invalid YAML",
			input:   []byte(":\n  :\n    - [\n"),
			wantErr: true,
			check:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := Parse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Parse() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.check != nil {
				tt.check(t, m)
			}
		})
	}
}

func TestParseFile(t *testing.T) {
	t.Run("valid file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "hap.yaml")
		if err := os.WriteFile(path, []byte(minimalManifestYAML), 0644); err != nil {
			t.Fatalf("failed to write test file: %v", err)
		}
		m, err := ParseFile(path)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if m.Agent.Name != "minimal-agent" {
			t.Errorf("agent.name = %q, want %q", m.Agent.Name, "minimal-agent")
		}
	})

	t.Run("missing file", func(t *testing.T) {
		_, err := ParseFile("/nonexistent/path/hap.yaml")
		if err == nil {
			t.Fatal("expected error for missing file")
		}
	})
}

func TestLoadIsAliasForParseFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hap.yaml")
	if err := os.WriteFile(path, []byte(minimalManifestYAML), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}
	m, err := Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if m.Agent.Name != "minimal-agent" {
		t.Errorf("Load should work like ParseFile, got agent.name = %q", m.Agent.Name)
	}
}
