package state

import (
	"context"
	"errors"
	"fmt"

	"ork/pkg/utils"
)

// ErrNotFound indicates that the requested environment has no saved state.
var ErrNotFound = errors.New("state file not found")

// Key identifies an environment within a state backend.
type Key struct {
	Project string
	EnvID   string
}

func (k Key) Validate() error {
	if err := utils.ValidateProjectName(k.Project); err != nil {
		return err
	}
	return utils.ValidateEnvID(k.EnvID)
}

func (k Key) Check(s *OrkState) error {
	if s.Project != k.Project || s.EnvID != k.EnvID {
		return fmt.Errorf("state identity mismatch: expected %s/%s, found %s/%s", k.Project, k.EnvID, s.Project, s.EnvID)
	}
	return nil
}

// Backend persists one environment state document and its adapter-declared
// artifacts. Implementations must scope all keys and deletion to the full key.
type Backend interface {
	// ListEnvironments returns saved keys for one project, or all projects when empty.
	ListEnvironments(ctx context.Context, project string) ([]Key, error)
	// Load wraps ErrNotFound only when the state document is missing.
	Load(ctx context.Context, env Key) (*OrkState, error)
	Save(ctx context.Context, env Key, state *OrkState) error
	Exists(ctx context.Context, env Key) (bool, error)
	Delete(ctx context.Context, env Key) error
	SaveArtifact(ctx context.Context, env Key, componentName string, artifact Artifact, sourcePath string) error
	RestoreArtifact(ctx context.Context, env Key, componentName string, artifact Artifact, destinationPath string) error
	ArtifactExists(ctx context.Context, env Key, componentName string, artifact Artifact) (bool, error)
}
