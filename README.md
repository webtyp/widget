# `webtyp/widget`
<img src="docs/img/badges.svg">

## Why This Exists

The signature of a visual component: its name, its parts, its states and its kind. It reaches the browser, so the markup and the stylesheet derive their classes from the same constants and can never disagree.

- **Without it:** each component writes `class="rangeslider__track"` by hand, and a rename breaks the look silently.
- **With it:** `NameRangeSlider.Class(PartTrack)` is the class in the markup and in the stylesheet, checked by the compiler.

The stylesheet itself is written with [`webtyp/widgetstyle`](https://github.com/webtyp/widgetstyle), a separate repository of build-time code: this one depends only on [`webtyp/fmt`](https://github.com/webtyp/fmt).

## Before You Start

- A widget declares `WidgetName()` and `WidgetKind()`; the [kind](kind.go) decides its ARIA role, its stacking layer and the states it may take.
- States are set with `dom` (typed state writer), never with a hand-written attribute.

## Step-by-Step Guide

```go
package rangeslider

import (
	"webtyp.com/widget"
)

const NameRangeSlider = widget.Name("rangeslider")
const PartTrack = widget.Part("track")

var clsRoot, clsTrack = NameRangeSlider.Root(), NameRangeSlider.Class(PartTrack)

type RangeSlider struct{}

func (c *RangeSlider) WidgetName() widget.Name { return NameRangeSlider }
func (c *RangeSlider) WidgetKind() widget.Kind { return widget.Region }
```

1. Name and parts: [widget.go](widget.go). 2. Kinds and their allowed states: [kind.go](kind.go), [state.go](state.go). 3. Capabilities a widget may implement (`Selectable`, `Dismissible`…): [capability.go](capability.go).

## Documentation Map

| Document | What it holds |
|---|---|
| [AGENTS.md](AGENTS.md) | constraints for anyone changing this library |
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | anatomy, state contract, why kind is load-bearing |
| [docs/SPECS.md](docs/SPECS.md) | class derivation, state attributes, kind → role, layer and states |
