package adapters

import (
	"context"
	"reflect"
	"testing"

	"ork/pkg/runners"
)

type fakeScriptCopyRunner struct {
	copies []runners.FileCopyRequest
	execs  []runners.ExecCommand
}

func (f *fakeScriptCopyRunner) Name() string                 { return "fake" }
func (f *fakeScriptCopyRunner) Type() runners.RunnerType     { return runners.RunnerTypeLocal }
func (f *fakeScriptCopyRunner) ValidateAndInitialize() error { return nil }
func (f *fakeScriptCopyRunner) Capabilities() runners.Capabilities {
	return runners.Capabilities{Exec: true, FileCopy: true}
}
func (f *fakeScriptCopyRunner) UsesNonAmbientCredentials() (bool, []string) { return false, nil }
func (f *fakeScriptCopyRunner) Disconnect() error                           { return nil }

func (f *fakeScriptCopyRunner) Exec(ctx context.Context, command runners.ExecCommand) (*runners.ExecResult, error) {
	f.execs = append(f.execs, command)
	return &runners.ExecResult{}, nil
}

func (f *fakeScriptCopyRunner) CopyFile(ctx context.Context, req runners.FileCopyRequest) (*runners.FileCopyResult, error) {
	f.copies = append(f.copies, req)
	return &runners.FileCopyResult{CopiedFiles: 1}, nil
}

func TestParseOutputEnv(t *testing.T) {
	outputs, err := parseOutputEnv([]byte(`
# ignored
token=abc
api_url=http://localhost:8080
token=latest
`))
	if err != nil {
		t.Fatalf("parseOutputEnv returned error: %v", err)
	}
	if outputs["token"] != "latest" {
		t.Fatalf("expected last token value to win, got %q", outputs["token"])
	}
	if outputs["api_url"] != "http://localhost:8080" {
		t.Fatalf("unexpected api_url: %q", outputs["api_url"])
	}
}

func TestParseOutputJSON(t *testing.T) {
	outputs, err := parseOutputJSON([]byte(`{"token":"abc","enabled":true,"port":8080}`))
	if err != nil {
		t.Fatalf("parseOutputJSON returned error: %v", err)
	}
	if outputs["token"] != "abc" {
		t.Fatalf("unexpected token: %q", outputs["token"])
	}
	if outputs["enabled"] != "true" {
		t.Fatalf("unexpected enabled: %q", outputs["enabled"])
	}
	if outputs["port"] != "8080" {
		t.Fatalf("unexpected port: %q", outputs["port"])
	}
}

func TestParseOutputJSONRejectsNestedValues(t *testing.T) {
	if _, err := parseOutputJSON([]byte(`{"nested":{"token":"abc"}}`)); err == nil {
		t.Fatal("expected nested output value to fail")
	}
}

func TestCopyScriptFileMakesDestinationExecutable(t *testing.T) {
	runner := &fakeScriptCopyRunner{}

	err := copyScriptFile(context.Background(), runner, "./script.sh", "/ork/env/component/script.sh")
	if err != nil {
		t.Fatalf("copyScriptFile returned error: %v", err)
	}

	if len(runner.copies) != 1 {
		t.Fatalf("expected one copy, got %d", len(runner.copies))
	}
	if len(runner.execs) != 1 {
		t.Fatalf("expected one exec, got %d", len(runner.execs))
	}
	if got, want := runner.execs[0].Command, []string{"chmod", "+x", "/ork/env/component/script.sh"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("chmod command = %#v, want %#v", got, want)
	}
}
