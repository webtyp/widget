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

// The rail is the screen's fixed structure; a Flyout of the same Kind is
// something that opens over it. Both used to ride var(--z-dropdown) and tie,
// so DOM order decided — and the rail, later in the HTML, covered the user
// menu's panel. The rail must sit on the chrome level, below every overlay.
func TestExpandOnHover_RailBelowFlyoutOfSameKind(t *testing.T) {
	w := testWidget{name: "pd", kind: widget.Menu}
	s := style.For(w).
		Part("menu", style.Anchor()).
		Part("drawer-panel", style.Stack(style.Space1)).
		Part("account", style.Anchor()).
		Part("account-panel", style.Flyout(style.SideEnd)).
		On(css.Desktop, widget.Part("drawer-panel"),
			style.ExpandOnHover(widget.Part("menu"), style.SideEnd, style.RailNarrow, style.ColumnMedium, style.MotionBase),
		).
		Stylesheet().String()

	rail := ruleBody(t, s, ".pd__drawer-panel {")
	if !strings.Contains(rail, "z-index: var(--z-chrome") {
		t.Errorf("rail must sit on --z-chrome, got:\n%s", rail)
	}
	flyout := ruleBody(t, s, ".pd__account-panel {")
	if !strings.Contains(flyout, "z-index: var(--z-dropdown") {
		t.Errorf("flyout must sit on --z-dropdown, got:\n%s", flyout)
	}
}

// ruleBody returns the declarations of the LAST rule opened by head that
// carries a z-index (the device and hover blocks repeat selectors).
func ruleBody(t *testing.T, sheet, head string) string {
	t.Helper()
	found := ""
	for rest := sheet; ; {
		i := strings.Index(rest, head)
		if i < 0 {
			break
		}
		body := rest[i:]
		if j := strings.Index(body, "}"); j >= 0 {
			body = body[:j]
		}
		if strings.Contains(body, "z-index") {
			found = body
		}
		rest = rest[i+len(head):]
	}
	if found == "" {
		t.Fatalf("no rule %q with a z-index in:\n%s", head, sheet)
	}
	return found
}
