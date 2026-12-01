//go:build !wasm

package style

import (
	"sort"

	"webtyp.com/css"
	"webtyp.com/fmt"
	"webtyp.com/widget"
)

// emitHover renders the fine-pointer half of `@layer states`:
//
//	@media (hover: hover) { @layer states { … } }
//
// It carries the Hover cues that emitStates split out (hoverCues, which already
// include the Interactive()-derived ones) plus every CueWithinHover rule. A
// touch tap fires :hover and leaves it stuck, so anything scoped here — a hover
// tint, a hover-revealed control — simply never applies on a phone, instead of
// applying and never clearing.
func (s *Sheet) emitHover(sb *fmt.Conv, hoverCues []cueEmission) {
	// CueWithinHover rules are the same descendant selectors as CueWithin,
	// gated on the fine-pointer capability. A touch tap fires :hover but never
	// (hover: hover), so reveals scoped here cannot misfire on a phone.
	type cueWithinHoverEntry struct {
		key   cueWithinKey
		decls []string
		rule  rule
	}
	var sortedCueWithinHover []cueWithinHoverEntry
	for k, r := range s.cueWithinHover {
		var d []string
		if r.hasFlow {
			d = append(d, flowSelfDecls(r)...)
		}
		if r.hasRevealed && !r.hasDrawer {
			reveal := r.flowType
			if !r.hasFlow {
				reveal = s.partRules[k.part].flowType
			}
			d = append(d, "display: "+displayFor(reveal)+";")
		}
		for _, decl := range r.Decls(s.widget.WidgetKind().Layer()) {
			if r.hasRevealed && decl == "display: none;" {
				continue
			}
			d = append(d, decl)
		}
		d = append(d, primitiveDecls(r)...)
		if len(d) == 0 {
			continue
		}
		sortedCueWithinHover = append(sortedCueWithinHover, cueWithinHoverEntry{key: k, decls: d, rule: r})
	}
	sort.Slice(sortedCueWithinHover, func(i, j int) bool {
		a, b := sortedCueWithinHover[i].key, sortedCueWithinHover[j].key
		if a.cue != b.cue {
			return a.cue < b.cue
		}
		if a.container != b.container {
			return a.container < b.container
		}
		return a.part < b.part
	})

	if len(hoverCues) > 0 || len(sortedCueWithinHover) > 0 {
		hoverSB := fmt.GetConv()
		for _, sc := range hoverCues {
			sel := selectorOf(s.widget.WidgetName(), sc.key.part) + cuePseudo(sc.key.cue)
			hoverSB.WriteString(formatRule([]string{sel}, sc.decls))
		}
		for _, sc := range sortedCueWithinHover {
			sel := selectorOf(s.widget.WidgetName(), sc.key.container) + cuePseudo(sc.key.cue) +
				" " + selectorOf(s.widget.WidgetName(), sc.key.part)
			if sc.rule.hasRevealed {
				attr := sc.rule.revealedBy.Attr()
				sel += fmt.Sprintf("[%s=\"%s\"]", attr.Key(), attr.Value())
			}
			hoverSB.WriteString(formatRule([]string{sel}, sc.decls))
		}
		sb.WriteString("@media " + css.FinePointer.Query() + " {\n")
		sb.WriteString("@layer states {\n")
		sb.WriteString(hoverSB.GetString(fmt.BuffOut))
		sb.WriteString("}\n")
		sb.WriteString("}\n\n")
		hoverSB.PutConv()
	}

	s.emitExpandOnHover(sb)
}

func (s *Sheet) emitExpandOnHover(sb *fmt.Conv) {
	layer := s.widget.WidgetKind().Layer()
	name := s.widget.WidgetName()

	// Part-level ExpandOnHover rules (unscoped by device).
	var partExpand []widget.Part
	for p, r := range s.partRules {
		if r.hasExpandOnHover {
			partExpand = append(partExpand, p)
		}
	}
	sort.Slice(partExpand, func(i, j int) bool { return partExpand[i] < partExpand[j] })
	if len(partExpand) > 0 {
		sb.WriteString("@media " + css.FinePointer.Query() + " {\n")
		sb.WriteString("@layer states {\n")
		for _, p := range partExpand {
			r := s.partRules[p]
			sb.WriteString(formatRule([]string{selectorOf(name, p)}, expandRestDecls(r, layer)))
			sb.WriteString(formatRule([]string{expandHoverSelector(name, r.expandContainer, p)}, expandHoverDecls(r)))
		}
		sb.WriteString("}\n")
		sb.WriteString("}\n\n")
	}

	// Device-scoped ExpandOnHover rules: emitted under `<device> and (hover: hover)`
	// so mobile drawers never pick up desktop rail clamping under mouse emulation.
	for _, d := range []css.Device{css.Mobile, css.Tablet, css.Desktop} {
		var devExpand []widget.Part
		for dk, dr := range s.deviceRules {
			if dk.device == d && dr.hasExpandOnHover {
				devExpand = append(devExpand, dk.part)
			}
		}
		sort.Slice(devExpand, func(i, j int) bool { return devExpand[i] < devExpand[j] })
		if len(devExpand) == 0 {
			continue
		}
		sb.WriteString("@media " + d.Query() + " and " + css.FinePointer.Query() + " {\n")
		sb.WriteString("@layer states {\n")
		for _, p := range devExpand {
			r := s.deviceRules[deviceKey{device: d, part: p}]
			sb.WriteString(formatRule([]string{selectorOf(name, p)}, expandRestDecls(r, layer)))
			sb.WriteString(formatRule([]string{expandHoverSelector(name, r.expandContainer, p)}, expandHoverDecls(r)))
		}
		sb.WriteString("}\n")
		sb.WriteString("}\n\n")
	}
}
