//go:build !wasm

package style_test

import (
	"strings"
	"testing"

	"webtyp.com/widget"
	"webtyp.com/widget/style"
)

func TestRecedeAndPassThrough(t *testing.T) {
	w := testWidget{name: "map", kind: widget.Tabs}
	got := style.For(w).
		Part("layer", style.Animate(style.MotionFast)).
		When(widget.Receded, "layer", style.Recede(style.Dim), style.PassThrough()).
		Part("card", style.As(style.Panel)).
		When(widget.Receded, "card", style.Recede(style.DimBlur)).
		Stylesheet().String()

	for _, want := range []string{
		`.map__layer[data-receded="true"]`,
		`opacity: 0.42;`,
		`pointer-events: none;`,
		`.map__card[data-receded="true"]`,
		`filter: blur(1.5px);`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in emitted CSS:\n%s", want, got)
		}
	}
}
