package manifest

// Manifest is the top-level representation of a hap.yaml file.
type Manifest struct {
	Version      string        `yaml:"version"`
	Agent        Agent         `yaml:"agent"`
	Mind         *Mind         `yaml:"mind,omitempty"`
	Credentials  *Credentials  `yaml:"credentials,omitempty"`
	Instructions *Instructions `yaml:"instructions,omitempty"`
	Activation   *Activation   `yaml:"activation,omitempty"`
	Interfaces   *Interfaces   `yaml:"interfaces,omitempty"`
	A2A          *A2A          `yaml:"a2a,omitempty"`
	Reporting    *Reporting    `yaml:"reporting,omitempty"`
	Conduct      *Conduct      `yaml:"conduct,omitempty"`
	Debug        *Debug        `yaml:"debug,omitempty"`
	CostEstimate *CostEstimate `yaml:"cost_estimate,omitempty"`
	Registry     *Registry     `yaml:"registry,omitempty"`
}

// Agent holds agent identity metadata.
type Agent struct {
	Name        string   `yaml:"name"`
	Version     string   `yaml:"version"`
	Description string   `yaml:"description,omitempty"`
	Author      string   `yaml:"author,omitempty"`
	License     string   `yaml:"license,omitempty"`
	Tags        []string `yaml:"tags,omitempty"`
}

// Mind configures LLM model selection.
type Mind struct {
	Default   string   `yaml:"default,omitempty"`
	Supported []string `yaml:"supported,omitempty"`
	Endpoint  *string  `yaml:"endpoint,omitempty"`
}

// Credential represents a single named credential.
type Credential struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description,omitempty"`
}

// Credentials lists required and optional credentials.
type Credentials struct {
	Required []Credential `yaml:"required,omitempty"`
	Optional []Credential `yaml:"optional,omitempty"`
}

// Instructions configures agent instruction loading.
type Instructions struct {
	Path         string   `yaml:"path,omitempty"`
	Format       string   `yaml:"format,omitempty"`
	HotReload    bool     `yaml:"hot_reload,omitempty"`
	Supported    []string `yaml:"supported,omitempty"`
	NotSupported []string `yaml:"not_supported,omitempty"`
}

// Activation defines how the agent is triggered.
type Activation struct {
	Mode     string `yaml:"mode,omitempty"`
	Schedule string `yaml:"schedule,omitempty"`
}

// TaskInterface configures task-based input.
type TaskInterface struct {
	Format string `yaml:"format,omitempty"`
	Schema string `yaml:"schema,omitempty"`
}

// ChatInterface configures chat-based input.
type ChatInterface struct {
	Protocol string `yaml:"protocol,omitempty"`
}

// HumanFeedbackInterface configures human feedback.
type HumanFeedbackInterface struct {
	Async bool `yaml:"async,omitempty"`
}

// Interfaces groups communication interfaces.
type Interfaces struct {
	Task          *TaskInterface          `yaml:"task,omitempty"`
	Chat          *ChatInterface          `yaml:"chat,omitempty"`
	HumanFeedback *HumanFeedbackInterface `yaml:"human_feedback,omitempty"`
}

// Capability describes an agent-to-agent capability.
type Capability struct {
	Name        string `yaml:"name"`
	Input       string `yaml:"input,omitempty"`
	Description string `yaml:"description,omitempty"`
}

// A2A configures agent-to-agent communication.
type A2A struct {
	Enabled      bool         `yaml:"enabled,omitempty"`
	Capabilities []Capability `yaml:"capabilities,omitempty"`
	Accepts      []string     `yaml:"accepts,omitempty"`
}

// Adapter represents a reporting adapter.
type Adapter struct {
	Name      string `yaml:"name"`
	ConfigEnv string `yaml:"config_env,omitempty"`
}

// Reporting configures observability output.
type Reporting struct {
	Default  string    `yaml:"default,omitempty"`
	Adapters []Adapter `yaml:"adapters,omitempty"`
}

// Conduct defines guardrails and failure handling.
type Conduct struct {
	Guardrails      []string `yaml:"guardrails,omitempty"`
	FailureProtocol string   `yaml:"failure_protocol,omitempty"`
}

// Debug configures debug mode.
type Debug struct {
	Enabled   bool   `yaml:"enabled,omitempty"`
	Interface string `yaml:"interface,omitempty"`
	Auth      bool   `yaml:"auth,omitempty"`
}

// Registry configures container registry for publishing.
type Registry struct {
	URL       string `yaml:"url,omitempty"`
	Namespace string `yaml:"namespace,omitempty"`
}

// CostEstimate provides cost metadata.
type CostEstimate struct {
	LLMCostPerTask        string   `yaml:"llm_cost_per_task,omitempty"`
	TypicalMonthlyLLM     string   `yaml:"typical_monthly_llm,omitempty"`
	RequiredSubscriptions []string `yaml:"required_subscriptions,omitempty"`
}
