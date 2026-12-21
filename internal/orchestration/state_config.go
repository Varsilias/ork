package orchestration

import (
	"context"
	"fmt"

	"ork/pkg/logging"
	manifestcore "ork/pkg/manifest/core"
	"ork/pkg/state"
	statebackends "ork/pkg/state/backends"
	"ork/pkg/varresolvers"
)

func resolveStateConfig(ctx context.Context, cfg *manifestcore.StateConfig, resolver varresolvers.Resolver) (*manifestcore.StateConfig, error) {
	if cfg == nil {
		return nil, nil
	}

	resolved := &manifestcore.StateConfig{Backend: cfg.Backend}
	if cfg.Auth != nil {
		auth, err := varresolvers.DeepInterpolate(ctx, cfg.Auth, resolver)
		if err != nil {
			return nil, fmt.Errorf("state auth interpolation failed: %w", err)
		}
		resolved.Auth = auth
	}
	if cfg.Config != nil {
		backendConfig, err := varresolvers.DeepInterpolate(ctx, cfg.Config, resolver)
		if err != nil {
			return nil, fmt.Errorf("state config interpolation failed: %w", err)
		}
		resolved.Config = backendConfig
	}
	return resolved, nil
}

func stateConfigResolver(inputsResolver *varresolvers.InputsResolver) varresolvers.Resolver {
	return &varresolvers.ChainResolver{
		Resolvers: []varresolvers.Resolver{
			inputsResolver,
			varresolvers.NewEnvResolver(),
		},
	}
}

func stateReadBackend(ctx context.Context, m *manifestcore.Manifest, logger logging.DebugLogger, inputs map[string]string) (state.Backend, error) {
	if inputs == nil {
		inputs = make(map[string]string)
	}
	inputsResolver, err := varresolvers.NewInputsResolver(inputs, m.Inputs)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve inputs: %w", err)
	}
	resolvedStateConfig, err := resolveStateConfig(ctx, m.State, stateConfigResolver(inputsResolver))
	if err != nil {
		return nil, err
	}
	stateBackend, err := statebackends.FromManifestContext(ctx, resolvedStateConfig, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to configure state backend: %w", err)
	}
	return stateBackend, nil
}
