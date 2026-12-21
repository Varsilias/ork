package manifestparsers

import (
	"fmt"
	"strings"

	manifestcore "ork/pkg/manifest/core"

	"gopkg.in/yaml.v3"
)

// V1Manifest mirrors the map-keyed component shape of ork/1.0 before conversion
// to the canonical component slice.
type V1Manifest struct {
	Name       string                                 `yaml:"name"`
	Version    string                                 `yaml:"version"`
	Inputs     map[string]manifestcore.Input          `yaml:"inputs,omitempty"`
	Metadata   manifestcore.Metadata                  `yaml:"metadata,omitempty"`
	State      *manifestcore.StateConfig              `yaml:"state,omitempty"`
	Runners    map[string]manifestcore.RunnerManifest `yaml:"runners"`
	Components map[string]manifestcore.Component      `yaml:"components"`
}

// V1Parser parses manifests declared as ork/1.0.
type V1Parser struct{}

func (p *V1Parser) Parse(data []byte) (*manifestcore.Manifest, error) {

	var m V1Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, err
	}

	components := make([]manifestcore.Component, 0, len(m.Components))
	for n, c := range m.Components {
		if n == "" || n == "." || n == ".." || strings.ContainsAny(n, `/\`) {
			return nil, fmt.Errorf("invalid component name %q: expected a single path segment", n)
		}
		c.Name = n
		components = append(components, c)
	}

	return &manifestcore.Manifest{
		Version:    m.Version,
		Name:       m.Name,
		Inputs:     m.Inputs,
		Metadata:   m.Metadata,
		State:      m.State,
		Runners:    m.Runners,
		Components: components,
	}, nil
}
