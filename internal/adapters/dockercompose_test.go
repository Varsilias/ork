package adapters

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"ork/pkg/events"
	"ork/pkg/logging"
	manifestcore "ork/pkg/manifest/core"
	"ork/pkg/runners"
	"ork/pkg/state"
)

type fakeComposePortRunner struct {
	stdoutByServicePort map[string][]byte
}

func (f fakeComposePortRunner) Name() string { return "local" }

func (f fakeComposePortRunner) Type() runners.RunnerType { return runners.RunnerTypeLocal }

func (f fakeComposePortRunner) ValidateAndInitialize() error { return nil }

func (f fakeComposePortRunner) Capabilities() runners.Capabilities {
	return runners.Capabilities{Exec: true, FileCopy: true}
}

func (f fakeComposePortRunner) Exec(ctx context.Context, command runners.ExecCommand) (*runners.ExecResult, error) {
	service := command.Command[len(command.Command)-2]
	port := command.Command[len(command.Command)-1]
	return &runners.ExecResult{
		Stdout: f.stdoutByServicePort[service+":"+port],
	}, nil
}

func (f fakeComposePortRunner) CopyFile(ctx context.Context, req runners.FileCopyRequest) (*runners.FileCopyResult, error) {
	return &runners.FileCopyResult{}, nil
}

func (f fakeComposePortRunner) UsesNonAmbientCredentials() (bool, []string) { return false, nil }

func (f fakeComposePortRunner) Disconnect() error { return nil }

type fakeComposeCommandRunner struct {
	execs  []runners.ExecCommand
	copies []runners.FileCopyRequest
}

func (f *fakeComposeCommandRunner) Name() string { return "local" }

func (f *fakeComposeCommandRunner) Type() runners.RunnerType { return runners.RunnerTypeLocal }

func (f *fakeComposeCommandRunner) ValidateAndInitialize() error { return nil }

func (f *fakeComposeCommandRunner) Capabilities() runners.Capabilities {
	return runners.Capabilities{Exec: true, FileCopy: true}
}

func (f *fakeComposeCommandRunner) Exec(ctx context.Context, command runners.ExecCommand) (*runners.ExecResult, error) {
	f.execs = append(f.execs, command)
	return &runners.ExecResult{}, nil
}

func (f *fakeComposeCommandRunner) CopyFile(ctx context.Context, req runners.FileCopyRequest) (*runners.FileCopyResult, error) {
	f.copies = append(f.copies, req)
	return &runners.FileCopyResult{CopiedFiles: 1}, nil
}

func (f *fakeComposeCommandRunner) UsesNonAmbientCredentials() (bool, []string) { return false, nil }

func (f *fakeComposeCommandRunner) Disconnect() error { return nil }

type discardEmitter struct{}

func (discardEmitter) Emit(events.Event) {}

func TestLoadComposeFileAndExtractServicesNormalizesPortSyntax(t *testing.T) {
	tmpDir := t.TempDir()
	composeFile := filepath.Join(tmpDir, "compose.yml")
	if err := os.WriteFile(composeFile, []byte(`
services:
  web:
    ports:
      - "80"
      - "8080:8080"
      - target: 9090
        published: "19090"
`), 0644); err != nil {
		t.Fatal(err)
	}

	services, err := loadComposeFileAndExtractServices(composeFile)
	if err != nil {
		t.Fatalf("expected compose file to parse: %v", err)
	}
	if len(services) != 1 {
		t.Fatalf("expected one service, got %d", len(services))
	}
	if services[0].Name != "web" {
		t.Fatalf("unexpected service name: %q", services[0].Name)
	}
	if !services[0].HasFixedPorts {
		t.Fatal("expected fixed port mapping to be detected")
	}
	wantPorts := []string{"80", "8080", "9090"}
	if !reflect.DeepEqual(services[0].Ports, wantPorts) {
		t.Fatalf("ports mismatch\nwant: %#v\n got: %#v", wantPorts, services[0].Ports)
	}
}

func TestDockerComposeCapturePortOutputs(t *testing.T) {
	adapter := &DockerComposeAdapter{}
	outputs, err := adapter.capturePortOutputs(
		context.Background(),
		fakeComposePortRunner{stdoutByServicePort: map[string][]byte{
			"web:80": []byte("0.0.0.0:49153\n"),
		}},
		"/work",
		[]string{"docker", "compose", "-f", "compose.yml"},
		"ork_test_web",
		nil,
		map[string][]ComposeServiceMetaData{
			"compose.yml": {
				{Name: "web", Ports: []string{"80"}},
			},
		},
	)
	if err != nil {
		t.Fatalf("expected port outputs to capture: %v", err)
	}
	if outputs["_meta.ports.services.web.80"] != "49153" {
		t.Fatalf("unexpected port output: %q", outputs["_meta.ports.services.web.80"])
	}
	if outputs["_meta.bindings.services.web.80"] != "0.0.0.0:49153" {
		t.Fatalf("unexpected binding output: %q", outputs["_meta.bindings.services.web.80"])
	}
}

func TestDockerComposeApplyForcesBuild(t *testing.T) {
	adapter := &DockerComposeAdapter{}
	runner := &fakeComposeCommandRunner{}
	component := &manifestcore.Component{
		Name:    "web",
		Type:    "docker-compose",
		Runner:  "local",
		WorkDir: "/work",
		Source:  manifestcore.ComponentSource{Files: map[string]string{"compose.yml": "./compose.yml"}},
		LoadedConfig: &DockerComposeConfig{
			Services: map[string][]ComposeServiceMetaData{},
		},
	}
	ctx := WithAdapterContext(context.Background(), NewAdapterContext("shop", "demo", &logging.NoopDebugLogger{}, discardEmitter{}))

	if _, err := adapter.Apply(ctx, component, runner); err != nil {
		t.Fatalf("Apply returned error: %v", err)
	}
	if len(runner.execs) != 1 {
		t.Fatalf("expected one compose up exec, got %d", len(runner.execs))
	}
	want := []string{"docker", "compose", "-f", "compose.yml", "-p", "ork_shop_demo_web", "up", "-d", "--build"}
	if got := runner.execs[0].Command; !reflect.DeepEqual(got, want) {
		t.Fatalf("compose up command mismatch\nwant: %#v\n got: %#v", want, got)
	}
}

func TestDockerComposeDestroyRemovesLocalImages(t *testing.T) {
	adapter := &DockerComposeAdapter{}
	runner := &fakeComposeCommandRunner{}
	componentState := state.ComponentState{
		Name:   "web",
		Runner: state.RunnerRef{Name: "local", Type: runners.RunnerTypeLocal},
		Payload: map[string]interface{}{
			"command":       []interface{}{"docker", "compose"},
			"compose_files": []interface{}{"compose.yml"},
			"env":           map[string]interface{}{},
			"project_name":  "ork_shop_demo_web",
			"workdir":       "/work/ork/demo/web",
		},
	}

	if err := adapter.Destroy(context.Background(), componentState, runner); err != nil {
		t.Fatalf("Destroy returned error: %v", err)
	}
	if len(runner.execs) != 1 {
		t.Fatalf("expected one compose down exec, got %d", len(runner.execs))
	}
	want := []string{"docker", "compose", "-f", "compose.yml", "-p", "ork_shop_demo_web", "down", "-v", "--rmi", "local"}
	if got := runner.execs[0].Command; !reflect.DeepEqual(got, want) {
		t.Fatalf("compose down command mismatch\nwant: %#v\n got: %#v", want, got)
	}
}
