package orchestration

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"ork/pkg/logging"
	manifestcore "ork/pkg/manifest/core"
	"ork/pkg/state"
)

// StateInspectOptions controls state presentation and destination.
type StateInspectOptions struct {
	Output string
	Get    string
	Writer io.Writer
}

// RunStateInspect resolves the state backend and renders persisted lifecycle
// metadata without exposing outputs, payloads, or artifact contents in tables.
func RunStateInspect(envID string, m *manifestcore.Manifest, logger logging.Logger, inputs map[string]string, options StateInspectOptions) error {
	writer := options.Writer
	if writer == nil {
		writer = io.Discard
	}

	stateBackend, err := stateReadBackend(context.Background(), m, logger.AsDebugLogger(), inputs)
	if err != nil {
		return err
	}
	stateManager := state.NewManager(state.Key{Project: m.Name, EnvID: envID}, stateBackend)
	currentState, err := stateManager.Load()
	if err != nil {
		return fmt.Errorf("failed to load state: %w", err)
	}

	if options.Get != "" {
		return renderStateOutput(writer, currentState, options.Get)
	}
	switch options.Output {
	case "", "table":
		return renderStateInspectTable(writer, currentState)
	case "json":
		return renderStateInspectJSON(writer, currentState)
	default:
		return fmt.Errorf("unsupported output %q; supported outputs: table, json", options.Output)
	}
}

func renderStateOutput(writer io.Writer, current *state.OrkState, selector string) error {
	name, key, ok := strings.Cut(selector, ".outputs.")
	if !ok || name == "" || key == "" {
		return fmt.Errorf("invalid --get selector %q: expected <component>.outputs.<name>", selector)
	}
	component, ok := current.FindComponent(name)
	if !ok {
		return fmt.Errorf("component %q not found in saved state", name)
	}
	value, ok := component.Outputs[key]
	if !ok {
		return fmt.Errorf("output %q not found in saved state for component %q", key, name)
	}
	_, err := fmt.Fprintln(writer, value)
	return err
}

func renderStateInspectJSON(writer io.Writer, currentState *state.OrkState) error {
	data, err := json.MarshalIndent(currentState, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}
	_, err = fmt.Fprintln(writer, string(data))
	return err
}

func renderStateInspectTable(writer io.Writer, currentState *state.OrkState) error {
	_, _ = fmt.Fprintf(writer, "Environment: %s\n", currentState.EnvID)
	_, _ = fmt.Fprintf(writer, "Project:     %s\n", currentState.Project)
	_, _ = fmt.Fprintf(writer, "Updated:     %s\n\n", currentState.UpdatedAt)

	tw := tabwriter.NewWriter(writer, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "COMPONENT\tTYPE\tRUNNER\tSTATUS\tSTAGE\tUPDATED")
	for _, component := range currentState.Components {
		_, _ = fmt.Fprintf(
			tw,
			"%s\t%s\t%s\t%s\t%s\t%s\n",
			component.Name,
			component.Type,
			component.Runner.Name,
			component.Status,
			component.Stage,
			component.UpdatedAt,
		)
	}
	if err := tw.Flush(); err != nil {
		return err
	}

	hints := recoveryHints(currentState.Components)
	if len(hints) == 0 {
		return nil
	}

	_, _ = fmt.Fprintln(writer, "\nRecovery:")
	for _, hint := range hints {
		_, _ = fmt.Fprintf(writer, "- %s\n", hint)
	}
	return nil
}

func recoveryHints(components []state.ComponentState) []string {
	hints := make([]string, 0)
	for _, component := range components {
		switch component.Status {
		case state.StatusDestroying:
			hints = append(hints, fmt.Sprintf("%s was interrupted during destroy; run `ork down -e <env-id>` to retry cleanup. %s", component.Name, forceDownLastResortHint))
		case state.StatusFailed:
			if component.Stage.IsDestroyStage() {
				hints = append(hints, fmt.Sprintf("%s failed during %s; run `ork down -e <env-id>` to retry cleanup. %s", component.Name, component.Stage, forceDownLastResortHint))
			} else {
				hints = append(hints, fmt.Sprintf("%s failed during %s; run `ork up -e <env-id>` to retry or `ork down -e <env-id>` to clean up.", component.Name, component.Stage))
			}
		case state.StatusApplying:
			hints = append(hints, fmt.Sprintf("%s was interrupted during %s; run `ork up -e <env-id>` to retry or `ork down -e <env-id>` to clean up.", component.Name, component.Stage))
		}
	}
	return hints
}
