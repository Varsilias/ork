package orchestration

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"ork/pkg/state"
	statebackends "ork/pkg/state/backends"
)

func TestRenderStateInspectTable(t *testing.T) {
	current := &state.OrkState{
		EnvID:     "pr-123",
		Project:   "preview",
		UpdatedAt: "2026-05-17T12:00:00Z",
		Components: []state.ComponentState{
			{
				Name:      "db",
				Type:      "terraform",
				Runner:    state.RunnerRef{Name: "ionos"},
				Status:    state.StatusApplied,
				Stage:     state.StagePostApply,
				UpdatedAt: "2026-05-17T12:00:00Z",
				Outputs:   map[string]string{"url": "postgres://example"},
				Payload:   map[string]interface{}{"workdir": "/tmp/db"},
			},
			{
				Name:      "api",
				Type:      "script",
				Runner:    state.RunnerRef{Name: "ionos"},
				Status:    state.StatusFailed,
				Stage:     state.StageOutputs,
				UpdatedAt: "2026-05-17T12:01:00Z",
			},
		},
	}

	var out bytes.Buffer
	if err := renderStateInspectTable(&out, current); err != nil {
		t.Fatalf("render failed: %v", err)
	}

	got := out.String()
	for _, want := range []string{
		"Environment: pr-123",
		"COMPONENT",
		"db",
		"applied",
		"post_apply",
		"api failed during outputs",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected output to contain %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "postgres://example") || strings.Contains(got, "/tmp/db") {
		t.Fatalf("table output leaked outputs or payload:\n%s", got)
	}
}

func TestRenderStateInspectJSON(t *testing.T) {
	current := &state.OrkState{
		EnvID:   "pr-123",
		Project: "preview",
	}

	var out bytes.Buffer
	if err := renderStateInspectJSON(&out, current); err != nil {
		t.Fatalf("render failed: %v", err)
	}

	var decoded state.OrkState
	if err := json.Unmarshal(out.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if decoded.EnvID != "pr-123" {
		t.Fatalf("env id = %q", decoded.EnvID)
	}
}

func TestRecoveryHints(t *testing.T) {
	hints := recoveryHints([]state.ComponentState{
		{Name: "api", Status: state.StatusFailed, Stage: state.StageApply},
		{Name: "db", Status: state.StatusFailed, Stage: state.StageDestroy},
		{Name: "worker", Status: state.StatusDestroying, Stage: state.StageDestroy},
	})

	if len(hints) != 3 {
		t.Fatalf("expected 3 hints, got %d", len(hints))
	}
	if !strings.Contains(hints[0], "ork up") {
		t.Fatalf("expected apply-side hint to mention up: %q", hints[0])
	}
	if strings.Contains(hints[0], "--force") {
		t.Fatalf("did not expect apply-side hint to mention force: %q", hints[0])
	}
	if !strings.Contains(hints[1], "ork down") || strings.Contains(hints[1], "ork up") {
		t.Fatalf("expected destroy-side hint to mention only down: %q", hints[1])
	}
	if !strings.Contains(hints[1], "--force") {
		t.Fatalf("expected destroy-side hint to mention force: %q", hints[1])
	}
	if !strings.Contains(hints[2], "--force") {
		t.Fatalf("expected destroying hint to mention force: %q", hints[2])
	}
}

func TestStateInspectGet(t *testing.T) {
	root := t.TempDir()
	key := state.Key{Project: "test", EnvID: "pr-128"}
	current := &state.OrkState{
		Project: key.Project, EnvID: key.EnvID,
		Components: []state.ComponentState{
			{Name: "api", Outputs: map[string]string{"url": "other"}},
			{Name: "web", Outputs: map[string]string{
				"url": "https://example.com", "_meta.ports.services.web.80": "31234",
				"empty": "", "lines": "one\ntwo",
			}, Payload: map[string]any{"token": "private"}},
		},
	}
	if err := statebackends.NewLocal(root, nil).Save(t.Context(), key, current); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ selector, want, wantErr string }{
		{"web.outputs.url", "https://example.com\n", ""},
		{"web.outputs._meta.ports.services.web.80", "31234\n", ""},
		{"web.outputs.empty", "\n", ""},
		{"web.outputs.lines", "one\ntwo\n", ""},
		{"unknown.outputs.url", "", "component"},
		{"web.outputs.token", "", "not found"},
		{"web.payload.token", "", "invalid"},
		{".outputs.url", "", "invalid"},
		{"web.outputs.", "", "invalid"},
	} {
		t.Run(tc.selector, func(t *testing.T) {
			var out bytes.Buffer
			err := RunStateInspect(key.EnvID, testManifest(root), testLogger{}, nil, StateInspectOptions{Get: tc.selector, Writer: &out})
			if tc.wantErr == "" && err != nil {
				t.Fatal(err)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
			if out.String() != tc.want {
				t.Fatalf("got %q, want %q", out.String(), tc.want)
			}
		})
	}
}
