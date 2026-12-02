//go:build !wasm

package style_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestZIndexOnlyInStackingHelpers closes the hole that let a navigation rail
// and a flyout tie on one level: expand.go wrote its own z-index instead of
// asking stackingFor. Every stacking level is decided in emit_helpers.go;
// any other source file that writes a z-index fails here.
func TestZIndexOnlyInStackingHelpers(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "emit_helpers.go" {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for n, line := range strings.Split(string(src), "\n") {
			code := line
			if i := strings.Index(code, "//"); i >= 0 {
				code = code[:i]
			}
			if strings.Contains(code, `"z-index`) {
				t.Errorf("%s:%d writes a z-index; ask stackingFor (emit_helpers.go) instead: %s", f, n+1, strings.TrimSpace(line))
			}
		}
	}
}
