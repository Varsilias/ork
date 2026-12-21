package manifest

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"ork/pkg/logging"
	manifestcore "ork/pkg/manifest/core"
	manifestparsers "ork/pkg/manifest/parsers"
	"ork/pkg/utils"

	"gopkg.in/yaml.v3"
)

// VersionedManifest is the minimal envelope needed to select a parser.
type VersionedManifest struct {
	Metadata struct {
		LegacyID *string `yaml:"id"`
	} `yaml:"metadata"`
	Version string `yaml:"version"`
}

// Load reads a manifest, selects its versioned parser, and returns the canonical
// core representation.
func Load(path string, logger logging.Logger) (*manifestcore.Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read manifest: %w", err)
	}

	var v VersionedManifest
	if err := yaml.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("invalid yaml: %w", err)
	}

	if v.Version == "" {
		return nil, fmt.Errorf("manifest missing version")
	}

	if v.Metadata.LegacyID != nil {
		return nil, fmt.Errorf("metadata.id is no longer supported: move the project name to top-level name")
	}
	p, err := manifestparsers.Get(v.Version)
	if err != nil {
		return nil, err
	}

	m, err := p.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("failed to parse manifest: %w", err)
	}
	m.Name, err = ProjectName(path, m.Name)
	if err != nil {
		return nil, err
	}
	logger.Debug("Loaded manifest", logging.Field{Key: "path", Value: path}, logging.Field{Key: "version", Value: v.Version})

	return m, nil
}

var separators = regexp.MustCompile(`[^a-z0-9]+`)

// ProjectName defaults to the directory containing the selected manifest.
func ProjectName(path, name string) (string, error) {
	if name == "" {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return "", err
		}
		dir := filepath.Base(filepath.Dir(absolute))
		name = strings.Trim(separators.ReplaceAllString(strings.ToLower(dir), "-"), "-")
	}
	if err := utils.ValidateProjectName(name); err != nil {
		return "", fmt.Errorf("%w (set top-level name in %s)", err, path)
	}
	return name, nil
}
