package style_test

import (
	"strings"
	"testing"

	"webtyp.com/css"
	"webtyp.com/widget"
	"webtyp.com/widget/style"
)

// PagesInView: a ScrollRow whose children each take 1/n of the visible strip minus the gaps — two floor plans side by
// side on a desktop, one on a phone, the next a swipe away. Without it a child keeps its content width (unchanged).
func TestPagesInView_ChildrenSplitTheStrip(t *testing.T) {
	w := testWidget{name: "map", kind: widget.Region}
	s := style.For(w).
		Part("strip", style.ScrollRow(style.Space4), style.PagesInView(2)).
		On(css.Mobile, "strip", style.ScrollRow(style.Space4), style.PagesInView(1)).
		Stylesheet().String()

	if !strings.Contains(s, "--page: calc((100% - 1 * var(--gap)) / 2);") {
		t.Errorf("two pages in view: want --page for 2, got:\n%s", s)
	}
	if !strings.Contains(s, "--page: calc((100% - 0 * var(--gap)) / 1);") {
		t.Errorf("one page in view on a phone: want --page for 1, got:\n%s", s)
	}
	if !strings.Contains(s, "flex: 0 0 var(--page, auto);") {
		t.Errorf("children must take --page (auto without it), got:\n%s", s)
	}
	if !strings.Contains(s, ":has(> :nth-child(3))") || !strings.Contains(s, "--page: calc((100% - var(--space-6,1.5rem) - 1 * var(--gap)) / 2);") {
		t.Errorf("paged ScrollRow(2) must reserve a peek when >2 children exist, got:\n%s", s)
	}
	if !strings.Contains(s, ":has(> :nth-child(2))") || !strings.Contains(s, "--page: calc((100% - var(--space-6,1.5rem) - 0 * var(--gap)) / 1);") {
		t.Errorf("paged ScrollRow(1) on mobile must reserve a peek when >1 child exists, got:\n%s", s)
	}

	plain := style.For(w).Part("strip", style.ScrollRow(style.Space4)).Stylesheet().String()
	if strings.Contains(plain, "--page:") {
		t.Errorf("a ScrollRow without PagesInView declares no --page, got:\n%s", plain)
	}
	if !strings.Contains(plain, "animation-timeline: scroll(self inline);") || !strings.Contains(plain, "@keyframes tw-scroll-cue") {
		t.Errorf("a ScrollRow without PagesInView must emit horizontal scroll-cue edge fade, got:\n%s", plain)
	}
}
