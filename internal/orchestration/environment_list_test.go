package orchestration

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ork/pkg/logging"
	manifestcore "ork/pkg/manifest/core"
	"ork/pkg/state"
	statebackends "ork/pkg/state/backends"
)

func TestEnvironmentList(t *testing.T) {
	root := t.TempDir()
	m := &manifestcore.Manifest{
		Name:   "shop",
		Inputs: map[string]manifestcore.Input{"root": {Required: true}},
		State:  &manifestcore.StateConfig{Backend: "local", Config: map[string]any{"path": "${inputs.root}"}},
	}
	var out bytes.Buffer
	list := func(format string, all bool) error {
		out.Reset()
		return RunEnvironmentList(t.Context(), m, &logging.NoopDebugLogger{}, map[string]string{"root": root},
			EnvironmentListOptions{Writer: &out, Output: format, All: all})
	}
	if err := list("json", false); err != nil || out.String() != "[]\n" {
		t.Fatalf("empty JSON: %s, %v", out.String(), err)
	}
	if err := list("yaml", false); err == nil {
		t.Fatal("expected invalid output error")
	}
	backend := statebackends.NewLocal(root, nil)
	for _, current := range []*state.OrkState{
		{EnvID: "pr-222", Project: "shop"},
		{EnvID: "pr-111", Project: "shop", UpdatedAt: "2026-01-01T00:00:00Z", Components: []state.ComponentState{
			{Status: state.StatusApplied, Outputs: map[string]string{"token": "private-output"}},
			{Status: state.StatusFailed, Payload: map[string]any{"secret": "private-payload"}},
		}},
		{EnvID: "pr-333", Project: "other"},
	} {
		if err := backend.Save(t.Context(), state.Key{Project: current.Project, EnvID: current.EnvID}, current); err != nil {
			t.Fatal(err)
		}
	}
	if err := list("table", false); err != nil {
		t.Fatal(err)
	}
	table := out.String()
	for _, value := range []string{"ENVIRONMENT", "pr-111", "shop", "applied: 1, failed: 1", "2026-01-01T00:00:00Z", "pr-222"} {
		if !strings.Contains(table, value) {
			t.Errorf("missing %q in %s", value, table)
		}
	}
	if strings.Contains(table, "pr-333") || strings.Contains(table, "private") {
		t.Fatalf("unexpected table: %s", table)
	}
	if err := list("json", true); err != nil {
		t.Fatal(err)
	}
	var rows []environmentSummary
	if err := json.Unmarshal(out.Bytes(), &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[0].EnvID != "pr-111" || rows[0].Components != 2 || rows[0].StatusCounts[state.StatusFailed] != 1 ||
		rows[1].EnvID != "pr-222" || rows[2].Project != "other" || strings.Contains(out.String(), "private") {
		t.Fatalf("unexpected JSON: %s", out.String())
	}
	for _, invalid := range []string{"broken", `{"env_id":"different","project":"shop"}`, `{"env_id":"pr-222","project":"other"}`} {
		if err := os.WriteFile(filepath.Join(root, "shop", "pr-222", "state.json"), []byte(invalid), 0600); err != nil {
			t.Fatal(err)
		}
		if err := list("json", false); err == nil || !strings.Contains(err.Error(), "pr-222") || out.Len() != 0 {
			t.Fatalf("expected contextual error without partial JSON, got %v, %s", err, out.String())
		}
	}
}
