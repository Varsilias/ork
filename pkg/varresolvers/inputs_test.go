package varresolvers

import (
	"bytes"
	"context"
	"io"
	"os"
	"strings"
	"testing"
)

func TestInputsResolverMissingInputDoesNotPrintValues(t *testing.T) {
	resolver := &InputsResolver{Inputs: map[string]string{
		"token": "super-secret-token",
	}}

	output := captureStdout(t, func() {
		_, _ = resolver.Resolve(context.Background(), "inputs.missing")
	})

	if output != "" {
		t.Fatalf("expected no stdout, got %q", output)
	}
}

func TestInterpolateStringErrorDoesNotIncludeResolvedInputValues(t *testing.T) {
	resolver := &InputsResolver{Inputs: map[string]string{
		"token": "super-secret-token",
	}}

	_, err := InterpolateString(context.Background(), "value=${inputs.missing}", resolver)
	if err == nil {
		t.Fatal("expected interpolation error")
	}
	if strings.Contains(err.Error(), "super-secret-token") {
		t.Fatalf("interpolation error leaked input value: %v", err)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	original := os.Stdout
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create stdout pipe: %v", err)
	}
	os.Stdout = writer
	defer func() {
		os.Stdout = original
	}()

	fn()

	if err := writer.Close(); err != nil {
		t.Fatalf("failed to close stdout writer: %v", err)
	}
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, reader); err != nil {
		t.Fatalf("failed to read stdout: %v", err)
	}
	if err := reader.Close(); err != nil {
		t.Fatalf("failed to close stdout reader: %v", err)
	}
	return buf.String()
}
