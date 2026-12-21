package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunInitWritesStarterManifest(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "ork.yaml")

	if err := RunInit(InitOptions{Path: manifestPath, Name: "demo"}); err != nil {
		t.Fatalf("RunInit failed: %v", err)
	}

	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("failed to read manifest: %v", err)
	}
	content := string(data)
	for _, expected := range []string{
		"version: ork/1.0",
		`name: "demo"`,
		"type: local",
		"type: script",
		`echo "message=hello from ork" >> "$ORK_OUTPUT_ENV"`,
	} {
		if !strings.Contains(content, expected) {
			t.Fatalf("manifest missing %q:\n%s", expected, content)
		}
	}
}

func TestRunInitDefaultsToManifestDirectory(t *testing.T) {
	manifestPath := filepath.Join(t.TempDir(), "My App!", "ork.yaml")
	if err := RunInit(InitOptions{Path: manifestPath}); err != nil {
		t.Fatalf("RunInit failed: %v", err)
	}

	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("failed to read manifest: %v", err)
	}
	if !strings.Contains(string(data), `name: "my-app"`) {
		t.Fatalf("manifest did not infer project name:\n%s", data)
	}
}

func TestRunInitRefusesOverwriteWithoutForce(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "ork.yaml")
	if err := os.WriteFile(manifestPath, []byte("existing"), 0644); err != nil {
		t.Fatalf("failed to seed manifest: %v", err)
	}

	err := RunInit(InitOptions{Path: manifestPath, Name: "demo"})
	if err == nil {
		t.Fatal("expected overwrite error")
	}

	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("failed to read manifest: %v", err)
	}
	if string(data) != "existing" {
		t.Fatalf("manifest was overwritten without force: %q", data)
	}
}

func TestRunInitOverwritesWithForce(t *testing.T) {
	dir := t.TempDir()
	manifestPath := filepath.Join(dir, "ork.yaml")
	if err := os.WriteFile(manifestPath, []byte("existing"), 0644); err != nil {
		t.Fatalf("failed to seed manifest: %v", err)
	}

	if err := RunInit(InitOptions{Path: manifestPath, Name: "demo", Force: true}); err != nil {
		t.Fatalf("RunInit failed: %v", err)
	}

	data, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("failed to read manifest: %v", err)
	}
	if !strings.Contains(string(data), `name: "demo"`) {
		t.Fatalf("manifest was not overwritten with starter content:\n%s", data)
	}
}
