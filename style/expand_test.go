//go:build !wasm

package style_test

import (
	"strings"
	"testing"

	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widget/style"
)

func TestExpandOnHover_DeviceScopedAndLockedGuard(t *testing.T) {
	w := testWidget{name: "pd", kind: widget.Menu}
	s := style.For(w).
		Part("menu", style.Anchor(), style.Stack(style.Space1)).
		Part("drawer-panel", style.Stack(style.Space1), style.Fill(), style.Scroll()).
		On(css.Desktop, widget.Part("drawer-panel"),
			style.ExpandOnHover(widget.Part("menu"), style.SideEnd, style.RailNarrow, style.ColumnMedium, style.MotionBase),
		).
		Stylesheet().String()

	for _, want := range []string{
		"@media (min-width: 1024px) and (hover: hover)",
		"max-width: var(--rail-narrow,",
		`.pd__menu:not([data-locked="true"]):hover .pd__drawer-panel`,
		"max-width: var(--column-medium,",
		"transition: max-width var(--duration-base,",
		"var(--ease-out,",
		"var(--duration-intent,",
		"transition: max-width var(--duration-fast,",
		"@media (prefers-reduced-motion: reduce)",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in emitted CSS:\n%s", want, s)
		}
	}
}

func TestExpandOnHover_PartScopedSideStartAndMotionNone(t *testing.T) {
	w := testWidget{name: "nav", kind: widget.Menu}
	s := style.For(w).
		Part("rail", style.Anchor()).
		Part("panel",
			style.Stack(style.Space1),
			style.ExpandOnHover(widget.Part("rail"), style.SideStart, style.RailNarrow, style.ColumnWide, style.MotionNone),
		).
		Stylesheet().String()

	if !strings.Contains(s, "inset-inline-start: 0;") {
		t.Errorf("SideStart must emit inset-inline-start: 0:\n%s", s)
	}
	if strings.Contains(s, "transition: max-width") {
		t.Errorf("MotionNone must not emit transition:\n%s", s)
	}
}

func TestExpandOnHover_ValidateUndeclaredContainer(t *testing.T) {
	w := testWidget{name: "pd", kind: widget.Menu}
	sheet := style.For(w).
		Part("drawer-panel",
			style.ExpandOnHover(widget.Part("missing"), style.SideEnd, style.RailNarrow, style.ColumnMedium, style.MotionBase),
		)

	errs := sheet.Validate()
	if len(errs) == 0 {
		t.Fatal("expected Validate to reject undeclared ExpandOnHover container")
	}
	if !strings.Contains(errs[0].Error(), `ExpandOnHover container "missing" is not a declared part`) {
		t.Errorf("unexpected validation error: %v", errs[0])
	}
}
