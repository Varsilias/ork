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
	key := state.Key{Project: "test", EnvID: envID}
	backend := NewLocal(root, &logging.NoopDebugLogger{})

	if err := backend.Save(ctx, key, state.New(envID, "test", &logging.NoopDebugLogger{})); err != nil {
		t.Fatalf("failed to save state: %v", err)
	}

	artifactSource := filepath.Join(t.TempDir(), "terraform.tfstate")
	if err := os.WriteFile(artifactSource, []byte("{}"), 0600); err != nil {
		t.Fatalf("failed to write artifact source: %v", err)
	}
	if err := backend.SaveArtifact(ctx, key, "tf", state.Artifact{
		Name: "tfstate",
		Path: "terraform.tfstate",
	}, artifactSource); err != nil {
		t.Fatalf("failed to save artifact: %v", err)
	}

	other := state.Key{Project: "other", EnvID: envID}
	artifact := state.Artifact{Name: "tfstate", Path: "terraform.tfstate"}
	if exists, err := backend.ArtifactExists(ctx, other, "tf", artifact); err != nil || exists {
		t.Fatalf("artifact visible across projects: %v, %v", exists, err)
	}
	if err := backend.SaveArtifact(ctx, other, "tf", artifact, artifactSource); err != nil {
		t.Fatal(err)
	}
	if err := backend.Delete(ctx, key); err != nil {
		t.Fatalf("failed to delete state bundle: %v", err)
	}

	if exists, err := backend.ArtifactExists(ctx, other, "tf", artifact); err != nil || !exists {
		t.Fatalf("other project lost artifact: %v, %v", exists, err)
	}
	if _, err := os.Stat(filepath.Join(root, "test", envID)); !os.IsNotExist(err) {
		t.Fatalf("expected environment directory to be deleted, got err=%v", err)
	}
}

func TestLocalListEnvironments(t *testing.T) {
	root := filepath.Join(t.TempDir(), "state")
	backend := NewLocal(root, nil)
	ids, err := backend.ListEnvironments(t.Context(), "")
	if err != nil || len(ids) != 0 {
		t.Fatalf("missing root: got %v, %v", ids, err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatalf("listing should not create the state root: %v", err)
	}
	key := state.Key{Project: "test", EnvID: "pr-123"}
	if err := backend.Save(t.Context(), key, &state.OrkState{Project: "test", EnvID: key.EnvID}); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"bad_id", "orphan/artifacts"} {
		if err := os.MkdirAll(filepath.Join(root, "test", dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "test", "bad_id", "state.json"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(backend.stateFile(key), backend.stateFile(state.Key{Project: "test", EnvID: "orphan"})); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(backend.envDir(key), backend.envDir(state.Key{Project: "test", EnvID: "linked"})); err != nil {
		t.Fatal(err)
	}
	ids, err = backend.ListEnvironments(t.Context(), "")
	if err != nil || len(ids) != 1 || ids[0] != key {
		t.Fatalf("got %v, %v", ids, err)
	}
}
