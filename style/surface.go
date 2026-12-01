//go:build !wasm

package style

import "webtyp.com/css"

// Surface is a complete visual decision: background, text, and border resolved together.
type Surface uint8

const (
	Page Surface = iota
	Panel
	Inset
	Field
	Primary
	Secondary
	Highlight
	Accent
	AccentWash
	AccentInverse
	AccentHover
	Success
	Danger
	DangerWash
	Subtle
	Bare
	Inactive
	AccentOutline
	Inverse
	PrimaryInset
)

func (s Surface) String() string {
	switch s {
	case Page:
		return "Page"
	case Panel:
		return "Panel"
	case Inset:
		return "Inset"
	case Field:
		return "Field"
	case Primary:
		return "Primary"
	case Secondary:
		return "Secondary"
	case Highlight:
		return "Highlight"
	case Accent:
		return "Accent"
	case AccentWash:
		return "AccentWash"
	case AccentInverse:
		return "AccentInverse"
	case AccentHover:
		return "AccentHover"
	case Success:
		return "Success"
	case Danger:
		return "Danger"
	case DangerWash:
		return "DangerWash"
	case Subtle:
		return "Subtle"
	case Bare:
		return "Bare"
	case Inactive:
		return "Inactive"
	case AccentOutline:
		return "AccentOutline"
	case Inverse:
		return "Inverse"
	case PrimaryInset:
		return "PrimaryInset"
	default:
		return "Unknown"
	}
}

// borderStyle is the shared border shape every bordered surface uses. It is a
// named constant because the same prefix is stripped when the border is
// repainted as a state shadow ring (see ringShadow).
const borderStyle = "1px solid "

// triplet represents the combination of background, text, and border.
//
// The Static fields are the browser-safe counterparts of bg/text/border —
// see css.Token.LightValue(). emit_decls.go emits each one as the first of a
// double declaration, immediately before its light-dark()-enhanced sibling.
//
// borderVar is the border in css.Token.Var() form — the live, override-able
// reference — used only when a state border composes with an elevation into a
// single box-shadow declaration, where the static/enhanced pair cannot be
// used (see boxShadowDecls).
type triplet struct {
	bg     string
	text   string
	border string

	bgStatic     string
	textStatic   string
	borderStatic string

	borderVar string

	// inset paints a state border's shadow ring INSIDE the box instead of
	// outside it (see ringShadow). Set only by AccentOutline, whose ring sits
	// on top of whatever the part already shows and must not be clipped by a
	// scrolling or overflow-hidden ancestor.
	inset bool
}

// resolve translates a Surface to its corresponding triplet of styles.
func (s Surface) resolve() triplet {
	switch s {
	case Page:
		return triplet{
			bg: css.ColorBackground.EnhancedVar(), text: css.ColorOnSurface.EnhancedVar(),
			bgStatic: css.ColorBackground.LightValue(), textStatic: css.ColorOnSurface.LightValue(),
		}
	case Panel:
		return triplet{
			bg: css.ColorSurface.EnhancedVar(), text: css.ColorOnSurface.EnhancedVar(), border: borderStyle + css.ColorOutline.EnhancedVar(),
			bgStatic: css.ColorSurface.LightValue(), textStatic: css.ColorOnSurface.LightValue(), borderStatic: borderStyle + css.ColorOutline.LightValue(),
			borderVar: borderStyle + css.ColorOutline.Var(),
		}
	case Inset:
		return triplet{
			bg: css.ColorSurfaceSunken.EnhancedVar(), text: css.ColorOnSurface.EnhancedVar(), border: borderStyle + css.ColorOutline.EnhancedVar(),
			bgStatic: css.ColorSurfaceSunken.LightValue(), textStatic: css.ColorOnSurface.LightValue(), borderStatic: borderStyle + css.ColorOutline.LightValue(),
			borderVar: borderStyle + css.ColorOutline.Var(),
		}
	case Field:
		return triplet{
			bg: css.ColorBackground.EnhancedVar(), text: css.ColorOnSurface.EnhancedVar(), border: borderStyle + css.ColorOutline.EnhancedVar(),
			bgStatic: css.ColorBackground.LightValue(), textStatic: css.ColorOnSurface.LightValue(), borderStatic: borderStyle + css.ColorOutline.LightValue(),
			borderVar: borderStyle + css.ColorOutline.Var(),
		}
	case Primary:
		return triplet{
			bg: css.ColorPrimary.EnhancedVar(), text: css.ColorOnPrimary.EnhancedVar(),
			bgStatic: css.ColorPrimary.LightValue(), textStatic: css.ColorOnPrimary.LightValue(),
		}
	// PrimaryInset is a recessed band inside a Primary surface (such as an open
	// submenu inside a Primary navigation rail): a translucent dark veil lets
	// the parent Primary fill or gradient shine through slightly deeper while
	// keeping ColorOnPrimary (white) icons and labels crisp on any brand theme.
	case PrimaryInset:
		return triplet{
			bg: "color-mix(in oklab, black 18%, transparent)", text: css.ColorOnPrimary.EnhancedVar(),
			bgStatic: "rgba(0, 0, 0, 0.18)", textStatic: css.ColorOnPrimary.LightValue(),
		}
	case Secondary:
		return triplet{
			bg: css.ColorSurface.EnhancedVar(), text: css.ColorOnSurface.EnhancedVar(),
			bgStatic: css.ColorSurface.LightValue(), textStatic: css.ColorOnSurface.LightValue(),
		}
	case Highlight:
		return triplet{
			bg: css.ColorSelection.EnhancedVar(), text: css.ColorOnSelection.EnhancedVar(),
			bgStatic: css.ColorSelection.LightValue(), textStatic: css.ColorOnSelection.LightValue(),
		}
	case Accent:
		return triplet{
			bg: css.ColorAccent.EnhancedVar(), text: css.ColorOnAccent.EnhancedVar(),
			bgStatic: css.ColorAccent.LightValue(), textStatic: css.ColorOnAccent.LightValue(),
		}
	case AccentWash:
		return triplet{
			bg: css.ColorAccentWash.EnhancedVar(), text: css.ColorOnSurface.EnhancedVar(),
			bgStatic: css.ColorAccentWash.LightValue(), textStatic: css.ColorOnSurface.LightValue(),
		}
	// AccentInverse is Accent's own amber background paired with
	// ColorOnPrimary (white) instead of ColorOnAccent (near-black): the
	// dark-on-amber pairing Accent normally carries is for a large filled
	// area (a selected row) where AA text contrast matters; a small filled
	// control icon — the "add" button gone amber while its panel is open —
	// is asked here to match the white-on-color language every other
	// control surface (Primary, Success, Danger) already uses, a deliberate
	// caller choice made in spite of AccentInverse's lower contrast.
	case AccentInverse:
		return triplet{
			bg: css.ColorAccent.EnhancedVar(), text: css.ColorOnPrimary.EnhancedVar(),
			bgStatic: css.ColorAccent.LightValue(), textStatic: css.ColorOnPrimary.LightValue(),
		}
	// AccentHover pairs ColorAccentHover (Accent faded only 30%, not
	// AccentWash's 85%) with the same white ColorOnPrimary AccentInverse
	// uses: a hover preview that must stay readable in white can only fade
	// so far before the white itself loses contrast, so this is the
	// hover/hover-adjacent counterpart to AccentInverse — visibly softer
	// than the fully committed fill, never as pale as AccentWash.
	case AccentHover:
		return triplet{
			bg: css.ColorAccentHover.EnhancedVar(), text: css.ColorOnPrimary.EnhancedVar(),
			bgStatic: css.ColorAccentHover.LightValue(), textStatic: css.ColorOnPrimary.LightValue(),
		}
	case Success:
		return triplet{
			bg: css.ColorSuccess.EnhancedVar(), text: css.ColorOnSuccess.EnhancedVar(),
			bgStatic: css.ColorSuccess.LightValue(), textStatic: css.ColorOnSuccess.LightValue(),
		}
	case Danger:
		return triplet{
			bg: css.ColorDanger.EnhancedVar(), text: css.ColorOnDanger.EnhancedVar(),
			bgStatic: css.ColorDanger.LightValue(), textStatic: css.ColorOnDanger.LightValue(),
		}
	// DangerWash is the Danger counterpart of AccentWash: Danger faded 70%
	// toward transparency with on-surface text — a tint for a selection
	// state that must read as "leans toward danger" without claiming the
	// solid Danger fill, which stays reserved for a destructive commit.
	case DangerWash:
		return triplet{
			bg: css.ColorDangerWash.EnhancedVar(), text: css.ColorOnSurface.EnhancedVar(),
			bgStatic: css.ColorDangerWash.LightValue(), textStatic: css.ColorOnSurface.LightValue(),
		}
	case Subtle:
		return triplet{
			bg: "transparent", text: css.ColorMuted.EnhancedVar(),
			bgStatic: "transparent", textStatic: css.ColorMuted.LightValue(),
		}
	// Bare is the non-surface: no background, no border, and — unlike
	// Subtle — no text tint either. It exists for the device-scoped rule
	// that must strip a container's card look without pretending to be a
	// meaningful surface of its own. Subtle is for text that is meant to
	// stay muted; Bare is for "this is not a surface at all".
	case Bare:
		return triplet{bg: "transparent", bgStatic: "transparent"}
	case Inactive:
		return triplet{
			bg: css.ColorSurface.EnhancedVar(), text: css.ColorMuted.EnhancedVar(),
			bgStatic: css.ColorSurface.LightValue(), textStatic: css.ColorMuted.LightValue(),
		}
	// AccentOutline is a ring and nothing else: no background, no text colour.
	// It is for a state that must show on a part without repainting what is
	// inside it — a hovered list row keeps its own fill and label, the accent
	// only outlines it. A fill is the confirmed state (Accent); an outline is a
	// passing one.
	case AccentOutline:
		return triplet{
			border: borderStyle + css.ColorAccent.EnhancedVar(), borderStatic: borderStyle + css.ColorAccent.LightValue(),
			borderVar: borderStyle + css.ColorAccent.Var(),
			inset:     true,
		}
	// Inverse is the page turned inside out: body ink as the fill, the page
	// colour as the text, in both themes. It is the surface of a message that
	// floats over everything else (a toast): visible on a primary header, on
	// white content and on a dark theme alike, which no brand colour is.
	case Inverse:
		return triplet{
			bg: css.ColorOnSurface.EnhancedVar(), text: css.ColorBackground.EnhancedVar(),
			bgStatic: css.ColorOnSurface.LightValue(), textStatic: css.ColorBackground.LightValue(),
		}
	default:
		return triplet{}
	}
}

// resolvedRadius is the radius a rule gets when it does not call Round().
//
// A button is the exception to "the surface decides": its corner is a property
// of being a button, not of the colour it is painted. Deriving it from the
// surface made shape follow palette — a Primary button came out RadiusMd while
// the Secondary sitting beside it in the same dialog came out RadiusSm, so a
// confirm modal read as if it had been assembled from two products. Every
// component that spelled a button out by hand had already worked around this by
// passing Round(RadiusMd); pinning it here is what lets them stop.
func (r rule) resolvedRadius() Radius {
	if r.buttonBox {
		return RadiusMd
	}
	return r.surface.defaultRadius()
}

// defaultRadius returns the default radius associated with a Surface.
func (s Surface) defaultRadius() Radius {
	switch s {
	case Page, Subtle, Bare, AccentOutline:
		return RadiusNone
	case Panel, Field:
		return RadiusMd
	default:
		return RadiusSm
	}
}

// Interactive declares the family the hover, focus, and press treatments
// derive from. It does NOT paint the resting surface: pair it with As() for
// the resting look — As(Subtle) + Interactive(Page) is "resting apagado,
// estados de la familia Page". A rule with Interactive and no As has states
// but no resting background, by construction rather than by accident.
func Interactive(s Surface) Option {
	return func(r *rule) {
		r.interactive, r.interactiveFamily = true, s
		r.hasInteractive = true
	}
}
