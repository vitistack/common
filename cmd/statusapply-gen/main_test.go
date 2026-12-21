package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRequiredConditionsByVersion(t *testing.T) {
	const config = `package apply
func (*WidgetApplyConfiguration) WithStatus(*WidgetStatusApplyConfiguration) {}
`
	const manifest = `
spec:
  names:
    kind: Widget
  versions:
  - name: v1
    schema:
      openAPIV3Schema:
        properties:
          status:
            required: [conditions]
            properties:
              conditions: {type: array}
  - name: v2
    schema:
      openAPIV3Schema:
        properties:
          status:
            properties:
              conditions: {type: array}
`
	dir := t.TempDir()
	path := filepath.Join(dir, "crds.yaml")
	if err := os.WriteFile(path, []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "widget.go"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		version  string
		required bool
	}{
		{"v1", true},
		{"v2", false},
	} {
		if err := run(dir, "example.org/api/"+tc.version, path); err != nil {
			t.Fatal(err)
		}
		src, err := os.ReadFile(filepath.Join(dir, outputFile))
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(string(src), "func (s *WidgetStatusApplyConfiguration) OwnsRequiredConditions()"); got != tc.required {
			t.Errorf("%s generated ownership check = %t, want %t", tc.version, got, tc.required)
		}
	}
}
