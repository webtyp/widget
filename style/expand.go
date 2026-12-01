//go:build !wasm

package style

import (
	"webtyp.com/css"
	"webtyp.com/widget"
)

// ExpandOnHover turns a part into a desktop hover-expanding rail panel docked
// inside container (for example, drawer-panel inside menu).
//
// On fine-pointer devices (@media (hover: hover)), the part rests docked to
// side at collapsed width (clamping width: max-content with overflow-x: hidden
// so labels clip cleanly without toggling display). Hovering container when it
// is NOT locked (:not([data-locked="true"]):hover) expands max-width to
// expanded after DurationIntent (150ms) using EaseOut over m (e.g. MotionBase
// = 250ms), and collapses back in DurationFast EaseInOut on pointer leave.
//
// When declared inside On(device, ...), emission is scoped to that device AND
// (hover: hover), so mobile drawers are unaffected even under mouse emulation.
// prefers-reduced-motion: reduce silences both transitions automatically.
func ExpandOnHover(container widget.Part, side Side, collapsed RailWidth, expanded ColumnWidth, m Motion) Option {
	return func(r *rule) {
		r.hasExpandOnHover = true
		r.expandContainer = container
		r.expandSide = side
		r.expandCollapsed = collapsed
		r.expandExpanded = expanded
		r.expandMotion = m
	}
}

func expandRestDecls(r rule, layer widget.Layer) []string {
	edge := "inset-inline-end: 0;"
	if r.expandSide == SideStart {
		edge = "inset-inline-start: 0;"
	}
	w := railVar(r.expandCollapsed)
	decls := []string{
		"position: absolute;",
		"inset-block: 0;",
		edge,
		"z-index: " + layerVar(layer) + ";",
		"width: max-content;",
		"min-width: " + w + ";",
		"max-width: " + w + ";",
		"overflow-x: hidden;",
	}
	if r.expandMotion != MotionNone {
		fast := css.DurationFast.Var()
		ease := css.EaseInOut.Var()
		decls = append(decls, "transition: max-width "+fast+" "+ease+", box-shadow "+fast+" "+ease+";")
	}
	return decls
}

func expandHoverDecls(r rule) []string {
	decls := []string{
		"max-width: " + columnWidthValue(r.expandExpanded) + ";",
		"box-shadow: " + css.ShadowLg.Var() + ";",
	}
	if r.expandMotion != MotionNone {
		d := motionDurationVar(r.expandMotion)
		ease := css.EaseOut.Var()
		intent := css.DurationIntent.Var()
		decls = append(decls, "transition: max-width "+d+" "+ease+" "+intent+", box-shadow "+d+" "+ease+" "+intent+";")
	}
	return decls
}

func expandHoverSelector(name widget.Name, container, part widget.Part) string {
	locked := widget.Locked.Attr()
	return selectorOf(name, container) + `:not([` + locked.Key() + `="` + locked.Value() + `"]):hover ` + selectorOf(name, part)
}
