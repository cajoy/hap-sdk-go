package config

// Config is the top-level configuration for an HAP SDK agent,
// loaded from agent.config.yaml.
type Config struct {
	LLM     LLMConfig     `yaml:"llm"`
	Memory  MemoryConfig  `yaml:"memory"`
	Tools   ToolsConfig   `yaml:"tools"`
	Server  ServerConfig  `yaml:"server"`
	A2A     A2AConfig     `yaml:"a2a"`
	Observe ObserveConfig `yaml:"observe"`
}

type LLMConfig struct {
	Provider string  `yaml:"provider"`
	Model    string  `yaml:"model"`
	Fallback string  `yaml:"fallback"`
	Endpoint *string `yaml:"endpoint"`
}

type MemoryConfig struct {
	State     StateConfig     `yaml:"state"`
	Store     StoreConfig     `yaml:"store"`
	Knowledge KnowledgeConfig `yaml:"knowledge"`
}

type StateConfig struct {
	Backend string `yaml:"backend"`
}

type StoreConfig struct {
	Backend string `yaml:"backend"`
	Path    string `yaml:"path"`
}

type KnowledgeConfig struct {
	Backend string            `yaml:"backend"`
	Sources []KnowledgeSource `yaml:"sources"`
}

type KnowledgeSource struct {
	Path   string `yaml:"path"`
	Format string `yaml:"format"`
}

type ToolsConfig struct {
	MCPServers []MCPServer `yaml:"mcp_servers"`
	Functions  []string    `yaml:"functions"`
}

type MCPServer struct {
	Name      string `yaml:"name"`
	Transport string `yaml:"transport"`
	Command   string `yaml:"command"`
	URL       string `yaml:"url"`
}

type ServerConfig struct {
	Chat TransportConfig `yaml:"chat"`
	A2A  TransportConfig `yaml:"a2a"`
}

type TransportConfig struct {
	Transport string `yaml:"transport"`
	Path      string `yaml:"path"`
	Port      int    `yaml:"port"`
}

type A2AConfig struct {
	Enabled   bool      `yaml:"enabled"`
	AgentCard AgentCard `yaml:"agent_card"`
}

type AgentCard struct {
	Name         string   `yaml:"name"`
	Description  string   `yaml:"description"`
	Capabilities []string `yaml:"capabilities"`
}

type ObserveConfig struct {
	OTelEndpoint  *string `yaml:"otel_endpoint"`
	TraceSampling float64 `yaml:"trace_sampling"`
}
