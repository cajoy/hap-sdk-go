package llm

import (
	"os"

	"github.com/cajoy/hap-sdk-go/config"
)

// FromConfig creates a Client from SDK LLMConfig.
// The LLM_ENDPOINT env var overrides the config file endpoint (useful in containers).
func FromConfig(cfg *config.LLMConfig) *Client {
	var opts []Option

	if envEndpoint := os.Getenv("LLM_ENDPOINT"); envEndpoint != "" {
		opts = append(opts, WithBaseURL(envEndpoint))
	} else if cfg.Endpoint != nil && *cfg.Endpoint != "" {
		opts = append(opts, WithBaseURL(*cfg.Endpoint))
	}
	if cfg.Model != "" {
		opts = append(opts, WithModel(cfg.Model))
	}
	if cfg.Provider == "anthropic" {
		if key := os.Getenv("ANTHROPIC_API_KEY"); key != "" {
			opts = append(opts, WithAPIKey(key))
		}
	}

	return New(opts...)
}
