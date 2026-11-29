//go:build !wasm

package style

import (
	"webtyp.com/fmt"
	"webtyp.com/widget"
)

// emitWidgets renders `@layer widgets` — the resting look of the root and every
// part: one rule each, from the declarations rule.Decls() produces at the
// widget kind's layer. State, cue and device variants live in the later
// sections.
func (s *Sheet) emitWidgets(sb *fmt.Conv, parts []widget.Part) {
	widgetsSB := fmt.GetConv()
	defer widgetsSB.PutConv()

	rootSel := selectorOf(s.widget.WidgetName(), "")
	rootDecls := s.rootRule.Decls(s.widget.WidgetKind().Layer())
	if len(rootDecls) > 0 {
		widgetsSB.WriteString(formatRule([]string{rootSel}, rootDecls))
	}
	if s.rootRule.hasFlow && s.rootRule.flowType == flowScrollRow && s.rootRule.pagesInView > 0 {
		widgetsSB.WriteString(formatRule(
			[]string{fmt.Sprintf("%s:has(> :nth-child(%d))", rootSel, s.rootRule.pagesInView+1)},
			[]string{scrollRowPeekDecl(s.rootRule.pagesInView)},
		))
	}

	for _, p := range parts {
		partSel := selectorOf(s.widget.WidgetName(), p)
		r := s.partRules[p]
		partDecls := r.Decls(s.widget.WidgetKind().Layer())
		if len(partDecls) > 0 {
			widgetsSB.WriteString(formatRule([]string{partSel}, partDecls))
		}
		if r.hasFlow && r.flowType == flowScrollRow && r.pagesInView > 0 {
			widgetsSB.WriteString(formatRule(
				[]string{fmt.Sprintf("%s:has(> :nth-child(%d))", partSel, r.pagesInView+1)},
				[]string{scrollRowPeekDecl(r.pagesInView)},
			))
		}
	}

	wids := widgetsSB.GetString(fmt.BuffOut)
	if len(wids) > 0 {
		sb.WriteString("@layer widgets {\n")
		sb.WriteString(wids)
		sb.WriteString("}\n\n")
	}
}
