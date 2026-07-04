package utils

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFSCopyPreservesFilePermissionBits(t *testing.T) {
	tests := []struct {
		name string
		mode os.FileMode
	}{
		{name: "non executable config", mode: 0640},
		{name: "executable helper", mode: 0755},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			source := filepath.Join(dir, "source")
			destination := filepath.Join(dir, "nested", "destination")

			if err := os.WriteFile(source, []byte("hello"), tt.mode); err != nil {
				t.Fatalf("failed to write source: %v", err)
			}
			if err := os.Chmod(source, tt.mode); err != nil {
				t.Fatalf("failed to chmod source: %v", err)
			}

			_, err := FSCopy(
				FSWithPath{FS: &LocalFS{}, Path: source},
				FSWithPath{FS: &LocalFS{}, Path: destination},
				FSCopyOptions{Overwrite: true},
			)
			if err != nil {
				t.Fatalf("FSCopy returned error: %v", err)
			}

			info, err := os.Stat(destination)
			if err != nil {
				t.Fatalf("failed to stat destination: %v", err)
			}
			if got := info.Mode().Perm(); got != tt.mode {
				t.Fatalf("destination mode = %v, want %v", got, tt.mode)
			}
		})
	}
}
