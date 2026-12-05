# Specification — `webtyp/widget`

Strict functional requirements: exact public surface, exact scale mappings, exact
emitted output, exact failure conditions. Structure and reasoning are not repeated
here — see [ARCHITECTURE.md](ARCHITECTURE.md) and [DESIGN.md](DESIGN.md).

Every table below is a test assertion. An implementation is correct when it
matches these tables byte for byte.

---

## 1. Package `widget` (WASM-compatible)

```go
type Name string
type Part string
type Class string   // no public constructor

func (n Name) Root() Class
func (n Name) Class(p Part) Class
func (c Class) String() string
func (c Class) AsAttr() fmt.KeyValue

type Kind uint8
const (Region, Listbox, Menu, Dialog, Disclosure, Tabs, Toolbar, Grid, Combobox, Form, Alert)
func (k Kind) Role() fmt.KeyValue
func (k Kind) Layer() Layer        // stacking level of the pattern
func (k Kind) Allows(s State) bool

// Layer is the stacking level of a pattern. It is an enum, not a css.Token:
// this package travels inside the WASM binary and must not import css.
// widget/style maps it to the --z-* catalog.
type Layer uint8
const (LayerBase, LayerDropdown, LayerSticky, LayerModal, LayerToast, LayerTooltip)

type State uint8
const (Selected, Disabled, Locked, Invalid, Busy, Open, Current)

// StateAttr is the DOM projection of a State. Unexported fields; the only
// source is State.Attr(). Key()/Value() exist for dom and widget/style.
type StateAttr struct{ /* key, value */ }
func (a StateAttr) Key() string
func (a StateAttr) Value() string
func (s State) Attr() StateAttr
func (s State) Key() string   // = Attr().Key() — lets a State itself be passed to dom.BindState
func (s State) Value() string // = Attr().Value()

type Cue uint8
const (Hover, Focus, Press, Target)

type Widget interface {
    WidgetName() Name
    WidgetKind() Kind
}

type Selectable   interface{ Select(id string) }
type Dismissible  interface{ Dismiss() }
type Expandable   interface{ Expand(open bool) }
type Filterable   interface{ OnFilterChange(func(term string)) }
```

### 1.1 Class derivation

| Call | Result |
|---|---|
| `Name("targetlist").Root()` | `targetlist` |
| `Name("targetlist").Class("row")` | `targetlist__row` |

### 1.2 State attributes

| `State` | attribute |
|---|---|
| `Selected` | `data-selected="true"` |
| `Disabled` | `data-disabled="true"` |
| `Locked` | `data-locked="true"` |
| `Invalid` | `data-invalid="true"` |
| `Busy` | `data-busy="true"` |
| `Open` | `data-open="true"` |
| `Current` | `data-current="true"` |

### 1.3 `Kind` → role, stacking level, allowed states

| `Kind` | `Role()` | `Layer()` | states beyond the universal set |
|---|---|---|---|
| `Region` | `role="region"` | `LayerBase` | — |
| `Listbox` | `role="listbox"` | `LayerBase` | `Selected`, `Current` |
| `Menu` | `role="menu"` | `LayerDropdown` | `Open`, `Current` |
| `Dialog` | `role="dialog"` | `LayerModal` | `Open` |
| `Disclosure` | `role="group"` | `LayerDropdown` | `Open` |
| `Tabs` | `role="tablist"` | `LayerBase` | `Selected`, `Current` |
| `Toolbar` | `role="toolbar"` | `LayerBase` | — |
| `Grid` | `role="grid"` | `LayerBase` | `Selected`, `Current` |
| `Combobox` | `role="combobox"` | `LayerDropdown` | `Open`, `Selected`, `Invalid` |
| `Form` | `role="form"` | `LayerBase` | `Invalid`, `Busy` |
| `Alert` | `role="alert"` | `LayerToast` | `Open` |

Universal set, allowed for every `Kind`: `Disabled`, `Locked`, `Busy`.

`widget/style` maps `Layer` onto the catalog: `LayerBase`→`--z-base`,
`LayerDropdown`→`--z-dropdown`, `LayerSticky`→`--z-sticky`,
`LayerModal`→`--z-modal`, `LayerToast`→`--z-toast`,
`LayerTooltip`→`--z-tooltip`.

**Three stacking levels, one rule.** The screen's fixed structure — the
`ExpandOnHover` rail — sits on `--z-chrome` (50): above the content, below every
overlay, so a `Flyout` of the same `Kind` (the user menu) opens over it instead
of tying with it and losing on DOM order. Any other out-of-flow element either claims the
overlay level its `Kind` owns (`Flyout`, `Drawer`, `Backdrop(Viewport)`,
`Docked(Viewport)` → `z-index:var(<Kind layer>)`) or — when it stays inside its
own box (`OnEdge`, `Backdrop(Parent)`, `Docked(Parent)`) — declares the local
level `z-index:1`: enough to order it against unpositioned siblings (Safari
otherwise paints a sibling form control over the legend), never a claim on a
layer it does not own. `stackingFor` (`emit_helpers.go`) is the only source of a `z-index` value; `TestZIndexOnlyInStackingHelpers` fails on any other file that writes one.

---

The stylesheet engine that reads this contract is [`webtyp/widgetstyle`](https://github.com/webtyp/widgetstyle/blob/main/docs/SPECS.md).
