package scaffold

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"ork/pkg/manifest"
)

//go:embed templates/starter.ork.yaml
var templatesFS embed.FS

// InitOptions controls starter-manifest creation.
type InitOptions struct {
	Path  string
	Name  string
	Force bool
}

// RunInit writes a starter manifest and refuses replacement unless forced.
func RunInit(options InitOptions) error {
	if options.Path == "" {
		options.Path = "ork.yaml"
	}
	name, err := manifest.ProjectName(options.Path, options.Name)
	if err != nil {
		return err
	}

	if !options.Force {
		if _, err := os.Stat(options.Path); err == nil {
			return fmt.Errorf("%s already exists; use --force to overwrite", options.Path)
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("failed to check %s: %w", options.Path, err)
		}
	}

	if err := os.MkdirAll(filepath.Dir(normalizeInitPath(options.Path)), 0755); err != nil {
		return fmt.Errorf("failed to create manifest directory: %w", err)
	}

	content, err := starterManifest(name)
	if err != nil {
		return err
	}
	if err := os.WriteFile(options.Path, content, 0644); err != nil {
		return fmt.Errorf("failed to write %s: %w", options.Path, err)
	}
	return nil
}

func normalizeInitPath(path string) string {
	if filepath.Dir(path) == "." {
		return filepath.Join(".", filepath.Base(path))
	}
	return path
}

func starterManifest(name string) ([]byte, error) {
	data, err := templatesFS.ReadFile("templates/starter.ork.yaml")
	if err != nil {
		return nil, fmt.Errorf("failed to read starter manifest template: %w", err)
	}

	tmpl, err := template.New("starter.ork.yaml").Parse(string(data))
	if err != nil {
		return nil, fmt.Errorf("failed to parse starter manifest template: %w", err)
	}

	var out bytes.Buffer
	if err := tmpl.Execute(&out, map[string]string{"Name": name}); err != nil {
		return nil, fmt.Errorf("failed to render starter manifest template: %w", err)
	}
	return out.Bytes(), nil
}
