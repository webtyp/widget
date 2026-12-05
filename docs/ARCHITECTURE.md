# Architecture of `webtyp/widget`

Defines the **what** and **why** of visual contracts, anatomy, states, layout, and
the style system. Abstract structure only — exact values, signatures and emission
tables live in [SPECS.md](SPECS.md); the reasoning behind each choice and the
alternatives rejected live in [DESIGN.md](DESIGN.md).

---

## 1. What `webtyp/widget` is

The module governing the **structure** of visual components. It names the pieces a
component is made of, the states it can occupy, and how those pieces are laid
out — independent of data, transport, DOM, or free CSS text.

It exists to make one claim true: **someone who does not know design can build a
correct, accessible component without reading this library's source.** Every
constraint below serves that claim. Where a decision requires design judgement,
the library makes it; where it requires product judgement, the author makes it.

---

## 2. Position in the suite

Three modules divide one problem. The boundary is what keeps each of them small.

| Module | Owns | Never does |
|---|---|---|
| `webtyp/css` | **Values** — what a colour, space, duration or z-level *is*; light/dark switching; contrast guarantees | Know anything about components |
| `webtyp/widget` | **Decisions** — which token applies to which part, in which state | Invent a value |
| `webtyp/ssr` | **Delivery** — collect the sheets actually used, order and deduplicate them | Know what a widget is |

See [diagrams/BOUNDARIES.md](diagrams/BOUNDARIES.md).

`webtyp/css` is a hard dependency and is meant to stay one. This module emits
*references* (`var(--color-primary, …)`); something must declare those variables
and switch them for dark mode, and that is `css`. More importantly, `css` owns the
contrast guarantee across the palette — which is what makes a surface safe to hand
to an author who cannot evaluate contrast themselves. Rationale in
[DESIGN.md §1](DESIGN.md#1-why-webtypcss-stays).

---

## 3. Package boundaries

Two packages with opposing constraints.

**`webtyp.com/widget` (root, WASM-compatible).** Identity, anatomy,
states, browser cues, ARIA kinds. It **travels inside the WASM binary**, so it
carries zero style logic and zero emission.

**`webtyp.com/widget/style` (stylesheet engine, WASM-exempt).** Closed
scales, surfaces, flow primitives, and deterministic CSS emission. It imports the marker
`webtyp.com/buildassets`, so `sitec` refuses a page or edge module that reaches it
(BUILD_DESTINATIONS D34); a test keeps it out of the `widget` root's graph.

---

## 4. Anatomy and state contract

- **`Name`** identifies a widget and prefixes every class it emits, so two widgets
  cannot collide even if they choose the same part name.
- **`Part`** is a named local slot of the anatomy (Open UI vocabulary): `"row"`,
  `"menu"`, `"header"`. Local to its widget; never prefixed by the author.
- **`Class`** is derived deterministically from a `Name` and a `Part`. It has **no
  public constructor**: the only way to obtain one is to derive it. This is what
  makes markup and stylesheet agree by construction rather than by discipline.
- **`State`** is a state the **widget owns**: written by Go, read by the sheet. It
  maps to a data attribute (`data-selected="true"`). A state is written **only**
  through `dom.BindState`/`BindStateFunc`/`SetState` — `State.Attr()` returns a
  `StateAttr` whose `Key()`/`Value()` exist for `dom` and `widget/style` and for
  nobody else. The accessors exist because the two halves have to meet somewhere,
  but the type is deliberately not an `fmt.KeyValue`: a string pair fits every
  attribute method `dom` exposes, including the ones that write the wrong value
  (`BindAttrBool("data-x", …)` landed as `data-x=""` while the sheet selects
  `data-x="true"` — a silent no-op that shipped once and is now a compile error).
- **`Cue`** is a state the **browser owns**. It can only be styled, never written
  from Go — which is why it is a separate type with no attribute method and no
  writer of any kind.

`State` and `Cue` are distinct types because confusing them is the most common way
to produce a stylesheet that cannot be driven from the application.

---

## 5. Kind is load-bearing

A widget declares its WAI-ARIA pattern once. The library derives from it:

- the **ARIA role** the markup must carry,
- the **stacking level** an overlay of that pattern belongs at,
- which **states are meaningful** for that pattern, used to reject nonsense.

This is the central mechanism for removing decisions from the author. Someone who
declares "this is a Dialog" should not additionally be asked to choose a role, a
z-index, and a set of valid states — those follow from the pattern, and getting
them wrong is exactly what a non-specialist cannot detect.

`Kind` is closed on purpose: a component that fits none of the patterns is almost
always two components.

---

## 6. Who styles it

The stylesheet of a widget is written with [`webtyp/widgetstyle`](https://github.com/webtyp/widgetstyle), a separate repository: `widget` is the signature (identity, parts, states, kinds) that reaches the browser; `widgetstyle` is build-time code that reads it while `sitec` builds the site. `widget` depends only on `webtyp/fmt`.
