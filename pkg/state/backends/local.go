package statebackends

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/go-viper/mapstructure/v2"
	"ork/pkg/logging"
	"ork/pkg/state"
	"ork/pkg/utils"
)

// LocalConfig configures filesystem-backed state persistence.
type LocalConfig struct {
	Path string `mapstructure:"path"`
}

// Local stores one directory per environment on the Ork machine.
type Local struct {
	root   string
	logger logging.DebugLogger
}

// NewLocalFromConfig strictly decodes manifest backend configuration.
func NewLocalFromConfig(config map[string]interface{}, logger logging.DebugLogger) (*Local, error) {
	var cfg LocalConfig
	decoder, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
		ErrorUnused: true,
		Result:      &cfg,
		TagName:     "mapstructure",
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize local state backend decoder: %w", err)
	}
	if err := decoder.Decode(config); err != nil {
		return nil, fmt.Errorf("invalid local state backend config: %w", err)
	}

	return NewLocal(cfg.Path, logger), nil
}

// NewLocal creates a local backend, defaulting an empty root to .ork.
func NewLocal(root string, logger logging.DebugLogger) *Local {
	if root == "" {
		root = ".ork"
	}
	return &Local{root: root, logger: normalizeLogger(logger)}
}

// ListEnvironments ignores symlinks, legacy state and artifact-only directories.
func (b *Local) ListEnvironments(ctx context.Context, project string) ([]state.Key, error) {
	projects, err := os.ReadDir(b.root)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to list local state: %w", err)
	}
	var keys []state.Key
	for _, dir := range projects {
		if !dir.IsDir() || (project != "" && dir.Name() != project) || utils.ValidateProjectName(dir.Name()) != nil {
			continue
		}
		entries, err := os.ReadDir(filepath.Join(b.root, dir.Name()))
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			key := state.Key{Project: dir.Name(), EnvID: entry.Name()}
			if !entry.IsDir() || key.Validate() != nil {
				continue
			}
			info, err := os.Lstat(b.stateFile(key))
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return nil, fmt.Errorf("failed to check local state: %w", err)
			}
			if info.Mode().IsRegular() {
				keys = append(keys, key)
			}
		}
	}
	return keys, nil
}

func (b *Local) Load(ctx context.Context, env state.Key) (*state.OrkState, error) {
	if err := env.Validate(); err != nil {
		return nil, err
	}
	stateFile := b.stateFile(env)
	b.logger.Debug("loading local state", logging.Field{Key: "path", Value: stateFile})
	data, err := os.ReadFile(stateFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s (environment may not exist or was never created)", state.ErrNotFound, stateFile)
		}
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	var orkState state.OrkState
	if err := json.Unmarshal(data, &orkState); err != nil {
		return nil, fmt.Errorf("failed to parse state file: %w", err)
	}

	if err := env.Check(&orkState); err != nil {
		return nil, err
	}
	return &orkState, nil
}

func (b *Local) Save(ctx context.Context, env state.Key, orkState *state.OrkState) error {
	if err := env.Validate(); err != nil {
		return err
	}
	if err := env.Check(orkState); err != nil {
		return err
	}
	stateFile := b.stateFile(env)
	b.logger.Debug("saving local state", logging.Field{Key: "path", Value: stateFile})
	stateDir := filepath.Dir(stateFile)
	if err := os.MkdirAll(stateDir, 0755); err != nil {
		return fmt.Errorf("failed to create state directory: %w", err)
	}

	data, err := json.MarshalIndent(orkState, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	if err := os.WriteFile(stateFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}

	return nil
}

func (b *Local) Exists(ctx context.Context, env state.Key) (bool, error) {
	if err := env.Validate(); err != nil {
		return false, err
	}
	_, err := os.Stat(b.stateFile(env))
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func (b *Local) Delete(ctx context.Context, env state.Key) error {
	if err := env.Validate(); err != nil {
		return err
	}
	envDir := b.envDir(env)
	b.logger.Debug("deleting local state environment", logging.Field{Key: "path", Value: envDir})
	if err := os.RemoveAll(envDir); err != nil {
		return fmt.Errorf("failed to delete state environment: %w", err)
	}
	return nil
}

func (b *Local) SaveArtifact(ctx context.Context, env state.Key, componentName string, artifact state.Artifact, sourcePath string) error {
	if err := env.Validate(); err != nil {
		return err
	}
	destination, err := b.artifactFile(env, componentName, artifact)
	if err != nil {
		return err
	}
	b.logger.Debug("saving local state artifact", logging.Field{Key: "path", Value: destination})
	return copyLocalFile(sourcePath, destination, 0600)
}

func (b *Local) RestoreArtifact(ctx context.Context, env state.Key, componentName string, artifact state.Artifact, destinationPath string) error {
	if err := env.Validate(); err != nil {
		return err
	}
	source, err := b.artifactFile(env, componentName, artifact)
	if err != nil {
		return err
	}
	b.logger.Debug("restoring local state artifact", logging.Field{Key: "path", Value: source})
	return copyLocalFile(source, destinationPath, 0600)
}

func (b *Local) ArtifactExists(ctx context.Context, env state.Key, componentName string, artifact state.Artifact) (bool, error) {
	if err := env.Validate(); err != nil {
		return false, err
	}
	artifactFile, err := b.artifactFile(env, componentName, artifact)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(artifactFile)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func (b *Local) stateFile(env state.Key) string {
	return filepath.Join(b.envDir(env), "state.json")
}

func (b *Local) artifactFile(env state.Key, componentName string, artifact state.Artifact) (string, error) {
	artifactPath, err := state.CleanArtifactPath(artifact.Path)
	if err != nil {
		return "", err
	}
	return filepath.Join(b.envDir(env), "artifacts", componentName, filepath.FromSlash(artifactPath)), nil
}

func (b *Local) envDir(env state.Key) string {
	return filepath.Join(b.root, env.Project, env.EnvID)
}

func copyLocalFile(source, destination string, mode os.FileMode) error {
	data, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0755); err != nil {
		return err
	}
	return os.WriteFile(destination, data, mode)
}
