package manifest

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Parse parses YAML bytes into a Manifest struct.
func Parse(data []byte) (*Manifest, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("parsing manifest: empty input")
	}
	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parsing manifest: %w", err)
	}
	return &m, nil
}

// ParseFile reads and parses a hap.yaml file.
func ParseFile(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading manifest: %w", err)
	}
	return Parse(data)
}

// Load is an alias for ParseFile.
func Load(path string) (*Manifest, error) {
	return ParseFile(path)
}
