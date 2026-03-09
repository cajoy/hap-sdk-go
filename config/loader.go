package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Load reads and parses an agent.config.yaml file from the given path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("config: read %s: %w", path, err)
	}
	return LoadBytes(data)
}

// MustLoad reads and parses an agent.config.yaml file, panicking on error.
func MustLoad(path string) *Config {
	cfg, err := Load(path)
	if err != nil {
		panic(err)
	}
	return cfg
}

// LoadBytes parses config from raw YAML bytes.
func LoadBytes(data []byte) (*Config, error) {
	cfg := defaults()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("config: parse yaml: %w", err)
	}
	return cfg, nil
}

func defaults() *Config {
	return &Config{
		Memory: MemoryConfig{
			State: StateConfig{Backend: "memory"},
			Store: StoreConfig{Backend: "sqlite", Path: ".hap/memory.db"},
			Knowledge: KnowledgeConfig{Backend: "local"},
		},
		Server: ServerConfig{
			Chat: TransportConfig{
				Transport: "websocket",
				Path:      "/chat",
				Port:      8080,
			},
			A2A: TransportConfig{
				Transport: "jsonrpc",
				Path:      "/a2a",
				Port:      8080,
			},
		},
		Observe: ObserveConfig{
			TraceSampling: 1.0,
		},
	}
}
