//go:build !wasm

package style

import (
	"webtyp.com/fmt"
	"webtyp.com/widget"
)

// validateComposition is the cross-rule half of Validate(): it makes
// loud every composition the types cannot reject — two options racing
// for the same property (position, transform), containment declared
// but sabotaged, stacking levels left undeclared, and the device-only
// rules that could never show.
func (s *Sheet) validateComposition(errs []error) []error {
	// Every one of these sets `position`, so two of them on one rule means
	// the last-emitted keyword silently wins over the other. Anchor() alongside
	// Docked()/Flyout() is the easy mistake: both of those are already
	// containing blocks, so the Anchor is redundant as well as destructive.
	checkPosition := func(p widget.Part, r rule) {
		if r.scrollCue && !r.scroll {
			errs = append(errs, fmt.Errf("sheet %s: part %q: ScrollCue() only means something on a Scroll() part", string(s.widget.WidgetName()), string(p)))
		}
		n := 0
		for _, on := range []bool{r.hasAnchor, r.hasDocked, r.hasOnEdge, r.hasFlyout, r.hasBackdrop, r.hasDrawer, r.hasEdgeStrip, r.hasFloatMiddle, r.visuallyHidden} {
			if on {
				n++
			}
		}
		if n > 1 {
			errs = append(errs, fmt.Errf("sheet %s: part %q: Anchor/Docked/OnEdge/Flyout/Backdrop/Drawer/EdgeStrip/FloatMiddle/VisuallyHidden all set position; use one", string(s.widget.WidgetName()), string(p)))
		}
		hasTransform := r.hasRotate || r.hasWave || r.hasPulse || r.hasBlink || r.hasBreathe
		if hasTransform && (r.hasOnEdge || r.hasDrawer || r.hasFloatMiddle) {
			errs = append(errs, fmt.Errf("sheet %s: part %q: Rotate/Wave/Pulse/Blink/Breathe cannot combine with OnEdge/Drawer/FloatMiddle — all own transform", string(s.widget.WidgetName()), string(p)))
		}

		animations := 0
		if r.hasWave {
			animations++
		}
		if r.hasPulse {
			animations++
		}
		if r.hasBlink {
			animations++
		}
		if r.hasBreathe {
			animations++
		}
		if r.hasFrame {
			animations++
			if r.frameCount < 2 || r.frameCount > 6 {
				errs = append(errs, fmt.Errf("sheet %s: part %q: Frame count must be 2 to 6, got %d", string(s.widget.WidgetName()), string(p), r.frameCount))
			}
			if r.frameIndex < 0 || r.frameIndex >= r.frameCount {
				errs = append(errs, fmt.Errf("sheet %s: part %q: Frame index must be 0 to %d, got %d", string(s.widget.WidgetName()), string(p), r.frameCount-1, r.frameIndex))
			}
		}
		fills := 0
		for _, on := range []bool{r.hasPaint, r.hasInk, r.hasLine} {
			if on {
				fills++
			}
		}
		if fills > 1 {
			errs = append(errs, fmt.Errf("sheet %s: part %q: Paint, Ink and Line all set fill; use one", string(s.widget.WidgetName()), string(p)))
		}
		if r.dashed && !r.hasPaint && !r.hasLine {
			errs = append(errs, fmt.Errf("sheet %s: part %q: Dashed needs a stroke: Paint or Line", string(s.widget.WidgetName()), string(p)))
		}

		if animations > 1 {
			errs = append(errs, fmt.Errf("sheet %s: part %q: Wave, Pulse, Blink, Breathe and Frame all set animation; use only one", string(s.widget.WidgetName()), string(p)))
		}

		transforms := 0
		if r.hasRotate {
			transforms++
		}
		if r.hasWave {
			transforms++
		}
		if r.hasPulse {
			transforms++
		}
		if r.hasBlink {
			transforms++
		}
		if r.hasBreathe {
			transforms++
		}
		if transforms > 1 {
			errs = append(errs, fmt.Errf("sheet %s: part %q: Rotate, Wave, Pulse, Blink and Breathe all set transform; use only one", string(s.widget.WidgetName()), string(p)))
		}

		origins := 0
		if r.hasWave {
			origins++
		}
		if r.hasPulse {
			origins++
		}
		if r.hasBlink {
			origins++
		}
		if r.hasBreathe {
			origins++
		}
		if r.hasPivot {
			origins++
		}
		if origins > 1 {
			errs = append(errs, fmt.Errf("sheet %s: part %q: Wave, Pulse, Blink, Breathe and Pivot all set transform-origin; use only one", string(s.widget.WidgetName()), string(p)))
		}
	}
	checkAppBar := func(p widget.Part, r rule) {
		if !r.hasAppBar {
			return
		}
		if r.hidden {
			errs = append(errs, fmt.Errf("sheet %s: part %q: AppBar cannot combine with Hide", string(s.widget.WidgetName()), string(p)))
		}
		if r.hasRevealed {
			errs = append(errs, fmt.Errf("sheet %s: part %q: AppBar cannot combine with RevealedBy; AppBar manages its own reveal via its state", string(s.widget.WidgetName()), string(p)))
		}
		if r.hasDocked || r.hasDrawer || r.hasBackdrop || r.hasEdgeStrip || r.hasFloatMiddle || r.hasFlyout {
			errs = append(errs, fmt.Errf("sheet %s: part %q: AppBar cannot combine with out-of-flow positioning (Docked/Drawer/Backdrop/EdgeStrip/FloatMiddle/Flyout)", string(s.widget.WidgetName()), string(p)))
		}
		if r.controlBox {
			errs = append(errs, fmt.Errf("sheet %s: part %q: AppBar already owns its block size; drop ControlBox", string(s.widget.WidgetName()), string(p)))
		}
	}
	// Button already paints and already claims the control height. Saying
	// either again is not additive: the second Interactive silently overwrites
	// the surface Button chose, and a second min-height from the same token
	// reads as if it did something.
	// Hide() removes the element from the accessibility tree; VisuallyHidden()
	// exists to keep it there. Asking for both says nothing coherent, and
	// display:none wins — silently costing the keyboard access the author asked
	// for by writing VisuallyHidden in the first place.
	checkHidden := func(p widget.Part, r rule) {
		if r.visuallyHidden && r.hidden {
			errs = append(errs, fmt.Errf("sheet %s: part %q: Hide and VisuallyHidden contradict; Hide drops it from the tab order, VisuallyHidden keeps it", string(s.widget.WidgetName()), string(p)))
		}
	}
	checkButton := func(p widget.Part, r rule) {
		if !r.buttonBox {
			return
		}
		if r.hasInteractive {
			errs = append(errs, fmt.Errf("sheet %s: part %q: Button already paints an interactive surface; drop Interactive", string(s.widget.WidgetName()), string(p)))
		}
		if r.controlBox {
			errs = append(errs, fmt.Errf("sheet %s: part %q: Button already carries the control height; drop ControlBox", string(s.widget.WidgetName()), string(p)))
		}
	}
	// IconCap sizes the glyph inside the cap itself (a `> svg` child rule at
	// half the cap), so an IconBox beside it is either redundant or silently
	// ignored: the cap's (0,1,1) child rule wins over the glyph's (0,1,0)
	// class rule in the same layer and the IconBox size never applies — no
	// error, no diagnostic, no effect. Same part carrying both is always a
	// mistake; a glyph part nested inside a cap part (via Within) carrying
	// IconBox is the same mistake across two parts.
	checkIconCap := func(p widget.Part, r rule) {
		if (r.iconCap || r.iconCapCompact) && r.hasIcon {
			errs = append(errs, fmt.Errf("sheet %s: part %q: IconCap already sizes the glyph; drop IconBox", string(s.widget.WidgetName()), string(p)))
		}
	}
	// A hand-rolled icon cap — MediaBox(AspectSquare) + ControlBox() — sizes
	// the box and says nothing about the glyph, which is what left three
	// components disagreeing about the glyph inside an identical 50px square.
	// IconCap() is the one recipe; the pair is rejected here, in the library
	// that owns both, instead of by a regex in a consumer repo.
	//
	// Exempt: a square control-height block holding TEXT with leading-edge
	// alignment (targetdate's PartLead: StartContent + Pad + Divider) is not
	// a glyph cap — there is no <svg> for IconCap's child rule to size and
	// its centring would fight the text layout. Glyph caps centre; text
	// blocks start-align.
	checkHandRolledCap := func(p widget.Part, r rule) {
		if r.iconCap || r.iconCapCompact {
			return
		}
		if r.hasFlow && r.flowType == flowMediaBox && r.flowAspect == AspectSquare && (r.controlBox || r.controlBoxCompact) && !r.startContent {
			errs = append(errs, fmt.Errf("sheet %s: part %q: hand-rolled icon cap (MediaBox(AspectSquare) + ControlBox); use IconCap()", string(s.widget.WidgetName()), string(p)))
		}
	}
	// Both ends of a descendant rule have to exist, or it silently styles
	// nothing. CueWithinHover carries the same obligation.
	checkCueWithin := func(method string, k cueWithinKey) {
		if _, ok := s.partRules[k.container]; !ok && k.container != "" {
			errs = append(errs, fmt.Errf("sheet %s: %s container %q is not a declared part", string(s.widget.WidgetName()), method, string(k.container)))
		}
		if _, ok := s.partRules[k.part]; !ok && k.part != "" {
			errs = append(errs, fmt.Errf("sheet %s: %s part %q is not a declared part", string(s.widget.WidgetName()), method, string(k.part)))
		}
		if k.container == k.part {
			errs = append(errs, fmt.Errf("sheet %s: %s container and part are both %q; use Cue()", string(s.widget.WidgetName()), method, string(k.part)))
		}
	}
	for k := range s.cueWithin {
		checkCueWithin("CueWithin", k)
	}
	for k := range s.cueWithinHover {
		checkCueWithin("CueWithinHover", k)
	}
	checkExpand := func(p widget.Part, r rule) {
		if !r.hasExpandOnHover {
			return
		}
		if _, ok := s.partRules[r.expandContainer]; !ok && r.expandContainer != "" {
			errs = append(errs, fmt.Errf("sheet %s: ExpandOnHover container %q is not a declared part", string(s.widget.WidgetName()), string(r.expandContainer)))
		}
		if r.expandContainer == p {
			errs = append(errs, fmt.Errf("sheet %s: ExpandOnHover container and part are both %q", string(s.widget.WidgetName()), string(p)))
		}
	}
	for p, r := range s.partRules {
		checkExpand(p, r)
	}
	for dk, dr := range s.deviceRules {
		checkExpand(dk.part, dr)
	}
	// A :has()-spanned rule styles nothing unless both ends exist somewhere in
	// the sheet (a part styled ONLY on one device — the mobile hamburger — is
	// still a real part), and both being the same means Cue()/When() was meant.
	declared := func(p widget.Part) bool {
		if p == "" {
			return true
		}
		if _, ok := s.partRules[p]; ok {
			return true
		}
		for k := range s.deviceRules {
			if k.part == p {
				return true
			}
		}
		return false
	}
	for k := range s.cueAcross {
		if !declared(k.region) {
			errs = append(errs, fmt.Errf("sheet %s: CueAcross region %q is not a declared part", string(s.widget.WidgetName()), string(k.region)))
		}
		if !declared(k.part) {
			errs = append(errs, fmt.Errf("sheet %s: CueAcross part %q is not a declared part", string(s.widget.WidgetName()), string(k.part)))
		}
		if k.region == k.part {
			errs = append(errs, fmt.Errf("sheet %s: CueAcross region and part are both %q; use Cue()", string(s.widget.WidgetName()), string(k.part)))
		}
	}
	for k := range s.stateAcross {
		if !declared(k.region) {
			errs = append(errs, fmt.Errf("sheet %s: StateAcross region %q is not a declared part", string(s.widget.WidgetName()), string(k.region)))
		}
		if !declared(k.part) {
			errs = append(errs, fmt.Errf("sheet %s: StateAcross part %q is not a declared part", string(s.widget.WidgetName()), string(k.part)))
		}
		if k.region == k.part {
			errs = append(errs, fmt.Errf("sheet %s: StateAcross region and part are both %q; use When()", string(s.widget.WidgetName()), string(k.part)))
		}
	}

	// Within() declares the part tree — which part renders inside which —
	// and the sheet reasons about positioning from it: a Flyout's
	// inset-block-start:100% resolves against the nearest POSITIONED
	// ancestor, which is not always the Anchor the author meant. These
	// checks make the two failure shapes loud instead of silent.
	for p, container := range s.within {
		if container == p {
			errs = append(errs, fmt.Errf("sheet %s: part %q: Within() declares the part inside itself", string(s.widget.WidgetName()), string(p)))
		}
		if container != "" {
			if _, ok := s.partRules[container]; !ok {
				errs = append(errs, fmt.Errf("sheet %s: Within() container %q is not a declared part", string(s.widget.WidgetName()), string(container)))
			}
		}
	}

	// Precise theft, containment declared: climb the declared chain from
	// each Flyout part until the nearest Anchor() or the end of the chain.
	// A positioned part found BEFORE the Anchor steals the containing block
	// the 100% resolves against — name both parts. A chain that ends at a
	// positioned part with no Anchor above it is the author's explicit
	// choice of container (a docked trigger that spans its anchor) and is
	// accepted; the theft only exists when an Anchor sits beyond the thief.
	positioned := func(r rule) bool {
		return r.hasDocked || r.hasOnEdge || r.hasBackdrop || r.hasFlyout || r.hasDrawer || r.hasEdgeStrip
	}
	for p, pr := range s.partRules {
		if !pr.hasFlyout {
			continue
		}
		container, ok := s.within[p]
		if !ok {
			continue
		}
		seen := map[widget.Part]bool{}
		thief := "" // the first positioned part between the Flyout and the Anchor
		found := false
		for container != "" {
			if seen[container] {
				errs = append(errs, fmt.Errf("sheet %s: part %q: Within() containment cycle", string(s.widget.WidgetName()), string(p)))
				break
			}
			seen[container] = true
			cr, ok := s.partRules[container]
			if !ok {
				break // undeclared container already reported above
			}
			if cr.hasAnchor {
				found = true
				break
			}
			if thief == "" && positioned(cr) {
				thief = string(container)
			}
			next, ok := s.within[container]
			if !ok {
				break
			}
			container = next
		}
		if found && thief != "" {
			errs = append(errs, fmt.Errf("sheet %s: part %q: part %q is positioned between the Flyout and its Anchor and steals the containing block the Flyout hangs from; make it not positioned or re-anchor the Flyout", string(s.widget.WidgetName()), string(p), thief))
		}
	}

	// A Flyout descendant of a Scroll() region is clipped by it: overflow
	// clips every descendant that escapes the padding box, containing block
	// or not. Same two-primitive seam as the theft above — Scroll() on an
	// ancestor, Flyout() on a descendant, no type naming the crossing. Unlike
	// the theft, an Anchor above the scroller does not save it: the panel is
	// still a DOM descendant of the scroller, so the whole declared chain is
	// walked, Anchor or not. Reject the composition; the author then chooses
	// consciously — a flow accordion, or a panel out of the scroller.
	for p, pr := range s.partRules {
		if !pr.hasFlyout {
			continue
		}
		container, ok := s.within[p]
		if !ok {
			continue
		}
		seen := map[widget.Part]bool{}
		for container != "" {
			if seen[container] {
				break // cycle already reported above
			}
			seen[container] = true
			cr, ok := s.partRules[container]
			if !ok {
				break // undeclared container already reported above
			}
			if cr.scroll {
				errs = append(errs, fmt.Errf("sheet %s: part %q: part %q is a Scroll() region and clips the Flyout inside it; move the panel out of the scroller or use a flow accordion", string(s.widget.WidgetName()), string(p), string(container)))
				break
			}
			next, ok := s.within[container]
			if !ok {
				break
			}
			container = next
		}
	}

	// Ambiguous composition, containment NOT declared: a Flyout the author
	// has not nested inside anything, coexisting with a part that IS a
	// containing block (Docked(Parent, …), OnEdge, Backdrop(Parent)), cannot
	// be resolved — the docked part may sit between the Flyout and its
	// Anchor and the sheet has no way to see it. Closed by default: the
	// author declares the nesting with Within() or Validate() stays red.
	var uncontainedFlyouts []widget.Part
	for p, pr := range s.partRules {
		if pr.hasFlyout {
			if _, contained := s.within[p]; !contained {
				uncontainedFlyouts = append(uncontainedFlyouts, p)
			}
		}
	}
	if len(uncontainedFlyouts) > 0 {
		var stealers []widget.Part
		for p, pr := range s.partRules {
			if p == "" {
				continue // the root can never sit BETWEEN a Flyout and anything
			}
			if (pr.hasDocked && pr.dockedScope == Parent) || pr.hasOnEdge ||
				(pr.hasBackdrop && pr.backdropScope == Parent) ||
				(pr.hasEdgeStrip && pr.edgeStripScope == Parent) {
				stealers = append(stealers, p)
			}
		}
		for _, f := range uncontainedFlyouts {
			for _, st := range stealers {
				if f == st {
					continue
				}
				errs = append(errs, fmt.Errf("sheet %s: part %q is a Flyout and part %q is a containing block, but the sheet cannot know which contains which — declare the nesting with Within()", string(s.widget.WidgetName()), string(f), string(st)))
			}
		}
	}

	// A device rule that only paints is invisible: OnlyOn hides the part by
	// default, and inside the query only a flow, CenterContent or the state rule
	// RevealedBy generates puts a `display` back on it.
	for k, dr := range s.deviceRules {
		pr, ok := s.partRules[k.part]
		if !ok || !pr.hidden || dr.hidden {
			continue
		}
		if !dr.hasFlow && !dr.centerContent && !dr.startContent && !dr.hasRevealed {
			errs = append(errs, fmt.Errf("sheet %s: part %q is OnlyOn but its device rule declares no flow, so it can never show", string(s.widget.WidgetName()), string(k.part)))
		}
	}

	checkPosition("", s.rootRule)
	checkButton("", s.rootRule)
	checkHidden("", s.rootRule)
	checkIconCap("", s.rootRule)
	checkHandRolledCap("", s.rootRule)
	checkAppBar("", s.rootRule)
	for p, pr := range s.partRules {
		checkPosition(p, pr)
		checkButton(p, pr)
		checkHidden(p, pr)
		checkIconCap(p, pr)
		checkHandRolledCap(p, pr)
		checkAppBar(p, pr)
	}
	for k, dr := range s.deviceRules {
		checkPosition(k.part, dr)
		checkAppBar(k.part, dr)
	}

	// An IconBox glyph nested inside an IconCap cap (declared via Within):
	// the cap's `> svg` child rule (0,1,1) silently wins over the glyph's
	// class rule (0,1,0) in the same layer, so the IconBox size never
	// applies. Same mistake as checkIconCap, across two parts.
	for p, pr := range s.partRules {
		if !pr.hasIcon {
			continue
		}
		container, ok := s.within[p]
		for ok && container != "" {
			if cr, exists := s.partRules[container]; exists && (cr.iconCap || cr.iconCapCompact) {
				errs = append(errs, fmt.Errf("sheet %s: part %q: IconBox under IconCap part %q is silently overridden by the cap's glyph rule; drop IconBox", string(s.widget.WidgetName()), string(p), string(container)))
				break
			}
			container, ok = s.within[container]
		}
	}

	// An element taken out of the flow must always end up with a DECLARED
	// stacking level — never `auto`, which is the silent failure stackingFor
	// exists to remove. Every out-of-flow primitive today resolves to one;
	// this guard exists so a future positioning option cannot ship without
	// its level.
	checkStacking := func(p widget.Part, r rule) {
		if (r.hasOnEdge || r.hasDocked || r.hasFlyout || r.hasBackdrop || r.hasDrawer || r.hasFloatMiddle) &&
			stackingFor(r, s.widget.WidgetKind().Layer()) == "" {
			errs = append(errs, fmt.Errf("sheet %s: part %q: out-of-flow element without a declared stacking level", string(s.widget.WidgetName()), string(p)))
		}
	}
	checkStacking("", s.rootRule)
	for p, pr := range s.partRules {
		checkStacking(p, pr)
	}
	for k, dr := range s.deviceRules {
		checkStacking(k.part, dr)
	}
	for k, sr := range s.stateRules {
		if sr.hasVeil && !sr.hasBackdrop {
			errs = append(errs, fmt.Errf("sheet %s: part %q: Veil() requires Backdrop()", string(s.widget.WidgetName()), string(k.part)))
		}
	}
	for k, cr := range s.cueRules {
		if cr.hasVeil && !cr.hasBackdrop {
			errs = append(errs, fmt.Errf("sheet %s: part %q: Veil() requires Backdrop()", string(s.widget.WidgetName()), string(k.part)))
		}
	}
	return errs
}
