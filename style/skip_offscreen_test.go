//go:build !wasm

package style_test

import (
	"strings"
	"testing"

	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widget/style"
)

// SkipOffscreen lets the browser skip layout and paint for offscreen containers
// while keeping a token-backed intrinsic block size so scrollbars do not jump.
func TestSkipOffscreen_EmitsContentVisibilityAndIntrinsicSize(t *testing.T) {
	w := testWidget{name: "card", kind: widget.Region}
	out := style.For(w).
		Part("floor", style.SkipOffscreen()).
		On(css.Mobile, "row", style.SkipOffscreen()).
		Stylesheet().String()

	if !strings.Contains(out, "content-visibility: auto;") {
		t.Fatalf("SkipOffscreen must emit content-visibility: auto, got:\n%s", out)
	}
	wantIntrinsic := "contain-intrinsic-block-size: auto " + css.ControlHeight.Var() + ";"
	if !strings.Contains(out, wantIntrinsic) {
		t.Fatalf("SkipOffscreen must emit %q, got:\n%s", wantIntrinsic, out)
	}
	if !strings.Contains(out, ".card__floor") {
		t.Fatalf("SkipOffscreen-only part must not be dropped, got:\n%s", out)
	}
	if !strings.Contains(out, ".card__row") {
		t.Fatalf("SkipOffscreen inside On(Mobile) must emit for .card__row, got:\n%s", out)
	}
}
