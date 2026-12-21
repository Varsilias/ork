package orchestration

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"text/tabwriter"

	"ork/pkg/logging"
	manifestcore "ork/pkg/manifest/core"
	"ork/pkg/state"
)

// EnvironmentListOptions controls manifest scope and presentation.
type EnvironmentListOptions struct {
	All    bool
	Output string
	Writer io.Writer
}

// Only expose summary fields, even when the caller requests JSON.
type environmentSummary struct {
	EnvID        string               `json:"env_id"`
	ManifestID   string               `json:"manifest_id"`
	Components   int                  `json:"components"`
	StatusCounts map[state.Status]int `json:"status_counts"`
	CreatedAt    string               `json:"created_at"`
	UpdatedAt    string               `json:"updated_at"`
}

// RunEnvironmentList reads saved checkpoints without initializing runners or adapters.
func RunEnvironmentList(ctx context.Context, m *manifestcore.Manifest, logger logging.DebugLogger, inputs map[string]string, options EnvironmentListOptions) error {
	if options.Output != "" && options.Output != "table" && options.Output != "json" {
		return fmt.Errorf("unsupported output %q; supported outputs: table, json", options.Output)
	}
	backend, err := stateReadBackend(ctx, m, logger, inputs)
	if err != nil {
		return err
	}
	ids, err := backend.ListEnvironmentIDs(ctx)
	if err != nil {
		return err
	}
	slices.Sort(ids)
	rows := make([]environmentSummary, 0, len(ids))
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return err
		}
		current, err := backend.Load(ctx, id)
		if err != nil {
			return fmt.Errorf("failed to load environment %q: %w", id, err)
		}
		if current.EnvID != id {
			return fmt.Errorf("state for environment %q contains mismatched environment ID %q", id, current.EnvID)
		}
		if !options.All && current.ManifestID != m.Metadata.ID {
			continue
		}
		counts := make(map[state.Status]int)
		for _, component := range current.Components {
			counts[component.Status]++
		}
		rows = append(rows, environmentSummary{
			EnvID: id, ManifestID: current.ManifestID, Components: len(current.Components),
			StatusCounts: counts, CreatedAt: current.CreatedAt, UpdatedAt: current.UpdatedAt,
		})
	}

	writer := options.Writer
	if writer == nil {
		writer = io.Discard
	}
	if options.Output == "json" {
		encoder := json.NewEncoder(writer)
		encoder.SetIndent("", "  ")
		return encoder.Encode(rows)
	}
	if len(rows) == 0 {
		_, err := fmt.Fprintln(writer, "No saved environments found.")
		return err
	}
	tw := tabwriter.NewWriter(writer, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "ENVIRONMENT\tMANIFEST\tCOMPONENTS\tSTATUS\tUPDATED")
	for _, row := range rows {
		var statuses []string
		for status, count := range row.StatusCounts {
			statuses = append(statuses, fmt.Sprintf("%s: %d", status, count))
		}
		slices.Sort(statuses)
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%d\t%s\t%s\n", row.EnvID, row.ManifestID, row.Components, strings.Join(statuses, ", "), row.UpdatedAt)
	}
	return tw.Flush()
}
