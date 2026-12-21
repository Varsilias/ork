package statebackends

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"ork/pkg/logging"
	"ork/pkg/state"
)

func TestNewLocalFromConfig(t *testing.T) {
	t.Run("defaults when config omitted", func(t *testing.T) {
		backend, err := NewLocalFromConfig(nil, &logging.NoopDebugLogger{})
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if backend.root != ".ork" {
			t.Fatalf("expected default root .ork, got %q", backend.root)
		}
	})

	t.Run("accepts path", func(t *testing.T) {
		backend, err := NewLocalFromConfig(map[string]interface{}{"path": ".state"}, &logging.NoopDebugLogger{})
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
		if backend.root != ".state" {
			t.Fatalf("expected root .state, got %q", backend.root)
		}
	})

	t.Run("rejects unknown config", func(t *testing.T) {
		_, err := NewLocalFromConfig(map[string]interface{}{"bucket": "not-for-local"}, &logging.NoopDebugLogger{})
		if err == nil {
			t.Fatal("expected error for unknown local backend config")
		}
	})
}

func TestLocalDeleteRemovesEnvironmentBundle(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	envID := "pr-123"
	backend := NewLocal(root, &logging.NoopDebugLogger{})

	if err := backend.Save(ctx, envID, state.New(envID, "test", &logging.NoopDebugLogger{})); err != nil {
		t.Fatalf("failed to save state: %v", err)
	}

	artifactSource := filepath.Join(t.TempDir(), "terraform.tfstate")
	if err := os.WriteFile(artifactSource, []byte("{}"), 0600); err != nil {
		t.Fatalf("failed to write artifact source: %v", err)
	}
	if err := backend.SaveArtifact(ctx, envID, "tf", state.Artifact{
		Name: "tfstate",
		Path: "terraform.tfstate",
	}, artifactSource); err != nil {
		t.Fatalf("failed to save artifact: %v", err)
	}

	if err := backend.Delete(ctx, envID); err != nil {
		t.Fatalf("failed to delete state bundle: %v", err)
	}

	if _, err := os.Stat(filepath.Join(root, envID)); !os.IsNotExist(err) {
		t.Fatalf("expected environment directory to be deleted, got err=%v", err)
	}
}

func TestLocalListEnvironmentIDs(t *testing.T) {
	root := filepath.Join(t.TempDir(), "state")
	backend := NewLocal(root, nil)
	ids, err := backend.ListEnvironmentIDs(t.Context())
	if err != nil || len(ids) != 0 {
		t.Fatalf("missing root: got %v, %v", ids, err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("listing should not create the state root: %v", err)
	}
	for _, id := range []string{"pr-123", "bad_id"} {
		if err := backend.Save(t.Context(), id, &state.OrkState{EnvID: id}); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(root, "orphan", "artifacts"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(backend.stateFile("pr-123"), backend.stateFile("orphan")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(backend.envDir("pr-123"), backend.envDir("linked")); err != nil {
		t.Fatal(err)
	}
	ids, err = backend.ListEnvironmentIDs(t.Context())
	if err != nil || len(ids) != 1 || ids[0] != "pr-123" {
		t.Fatalf("got %v, %v", ids, err)
	}
}
