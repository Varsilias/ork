package manifest

import (
	"os"
	"path/filepath"
	"testing"

	"ork/pkg/logging"

	"go.uber.org/zap"
)

func TestLoadProject(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Shopping Cart")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "other.yaml")
	for _, tc := range []struct{ fields, want string }{
		{"", "shopping-cart"},
		{"name: payments", "payments"},
		{"metadata: {id: legacy}", ""},
		{"name: ../other", ""},
		{"name: Bad_Name", ""},
		{"components: {../other: {type: script}}", ""},
	} {
		if err := os.WriteFile(path, []byte("version: ork/1.0\n"+tc.fields), 0600); err != nil {
			t.Fatal(err)
		}
		m, err := Load(path, logging.NewZapLogger(zap.NewNop()))
		if tc.want == "" {
			if err == nil {
				t.Errorf("accepted %q", tc.fields)
			}
		} else if err != nil || m.Name != tc.want {
			t.Errorf("load %q: got %v, %v, want %q", tc.fields, m, err, tc.want)
		}
	}
}
