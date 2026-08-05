# roguefront/ui

An Ebitengine-oriented immediate/declarative UI package with a builder API modeled after giu.

```go
gui.Update(width, height,
    ui.SingleWindow().Transparent(true).Layout(
        ui.Label("Hello world from roguefront/ui"),
        ui.Row(
            ui.Button("Click Me").OnClick(onClickMe),
            ui.Button("I'm so cute").OnClick(onImSoCute),
        ),
    ),
)
```

Build widgets during `Update`, then draw the generated command list during `Draw`.
Callbacks run during `Update`, never during rendering.

## Game UI widgets included

### Layout and surfaces

- `SingleWindow`
- `Row` and `Column`
- `Overlay` — later children are visually and interactively topmost
- `Grid` — intended for inventories, hotbars, and icon menus
- `Panel` with optional title bar and pointer capture
- `Padding`, `Sized`, and `Place`
- `Spacer`, `HSpacer`, and `Separator`
- `ScrollArea` with clipping and a vertical wheel offset
- automatic root-page scrolling with wheel and draggable scrollbars

### Controls and display

- `Label` with expand, wrapping, maximum-line, and ellipsis policies
- `Button` and `ToggleButton`
- `Image` and `ImageButton`
- `Checkbox`
- `SliderFloat`
- `ProgressBar`
- `TextInput`
- `Selectable`
- `TabBar`
- `Popup` and `Modal`

The renderer-independent `Image` command accepts a backend-owned image. The included Ebitengine renderer expects `*ebiten.Image`.



## Automatic container sizing, wrapping, and page scrolling

Containers separate their natural measured size from the space they request
from a parent. This lets the UI fill useful space without forcing every child
to pretend its content is larger than it really is.

### Defaults

- `Row` requests the full available width and wraps children onto new lines.
- `Column` requests the full available width and height and wraps into additional columns
  only when a parent gives it a finite height.
- `Overlay` requests both available axes.
- `SingleWindow` measures page content without a vertical limit and adds page
  scrolling when that content is larger than the screen.

A root-level column therefore occupies at least the full usable screen height,
while a root-level row occupies the full usable screen width:

```go
ui.SingleWindow().Layout(
    ui.Column(
        ui.Label("Top"),
        ui.Row(
            ui.Button("One"),
            ui.Button("Two"),
            ui.Button("Three"),
        ),
    ),
)
```

The row automatically reflows as the window narrows. The root column remains a
single vertical page, and `SingleWindow` supplies a vertical scrollbar when the
page becomes taller than the viewport.

### Controlling fill behavior

Use the chainable fill and fit methods when a container should not use its
default expansion policy:

```go
ui.Row(...).FillWidth()       // default
ui.Row(...).FitWidth()        // natural content width
ui.Row(...).FillHeight()      // also consume remaining row height

ui.Column(...).FillHeight()   // default
ui.Column(...).FitHeight()    // natural content height
ui.Column(...).FillWidth()    // default
ui.Column(...).FitWidth()     // natural content width

ui.Panel().FillWidth().Layout(...)
ui.Panel().FillHeight().Layout(...)
```

Calling `FillWidth(false)` or `FillHeight(false)` is equivalent to the matching
`Fit` method.

### Controlling wrapping

Rows and columns wrap by default when their main axis is finite:

```go
ui.Row(actionButtons...).Wrap()
ui.Row(actionButtons...).NoWrap()

ui.Sized(420, 180,
    ui.Column(unitCards...).Wrap(),
)
```

A wrapped row starts another line when the next child will not fit. A wrapped
column starts another column when the next child will not fit in the available
height. Use `NoWrap` when overflow should remain on one axis for a surrounding
scroll container to handle.

`Wrap(false)` is equivalent to `NoWrap()`.

### Root page scrolling

Root page scrolling is enabled by default. The wheel scrolls vertically;
Shift+wheel scrolls horizontally when horizontal overflow exists. Visible root
scrollbar thumbs can also be dragged.

```go
var pageScroll ui.Point

ui.SingleWindow().
    ScrollOffset(&pageScroll).
    Scrollbars(true).
    Layout(
        ui.Column(pageWidgets...).NoWrap(),
    )
```

`ScrollOffset` is optional. Without it, `UI` retains page scroll state using the
root widget path. These methods control the behavior:

```go
ui.SingleWindow().Scrollable()       // enabled, the default
ui.SingleWindow().Scrollable(false)  // disable scrolling
ui.SingleWindow().NoScroll()         // same as Scrollable(false)
ui.SingleWindow().Scrollbars(false)  // keep scrolling, hide the bars
```

Normal page content is clipped to the scroll viewport for both drawing and hit
testing. Popups and modals remain viewport-relative and render above the page,
so scrolling never moves or exposes controls behind an overlay.

## Text sizing and overflow

Text never renders outside the clip assigned by its widget or enclosing panel.
`Panel`, `Popup`, `ScrollArea`, buttons, list items, progress labels, checkboxes,
and text fields all establish clipping bounds. Fixed-width control captions are
ellipsized automatically.

### Natural expansion

`Label` uses `TextOverflowExpand` by default. Its natural width and height are
reported to auto-sized parents, so a panel with no fixed dimensions grows to
contain it.

```go
ui.Panel().Layout(
    ui.Label("This panel expands to fit this text"),
)
```

A panel can fix only its width and retain automatic height. A wrapped label then
causes the panel to expand vertically:

```go
ui.Panel().Width(280).Layout(
    ui.Label(longDescription).Wrap(),
)
```

`Panel().Size(280, 0)` has the same fixed-width, automatic-height behavior.

### Ellipsis

Use `Ellipsis` for quest objectives, inventory names, tabs, and HUD values that
must remain on one line:

```go
ui.Label(objective).Ellipsis().Width(240)
```

The label uses the width supplied by `Width`, or the width constrained by its
parent when no explicit width is supplied. `MaxLines` can cap wrapped text and
adds an ellipsis to the final visible line:

```go
ui.Label(description).Wrap().MaxLines(3)
```

### Scrolling text

Compose a wrapped label with `ScrollArea` for dialogue history, combat logs,
mission descriptions, and other bounded text regions:

```go
var logScrollY int

ui.ScrollArea(96, &logScrollY,
    ui.Label(combatLog).Wrap(),
).Width(320)
```

The label measures itself using the scroll viewport width, expands to its full
wrapped height, and the scroll area clips both drawing and pointer hit regions.
Single-line `TextInput` fields also scroll horizontally to keep the end caret
visible while focused and show an ellipsis while unfocused.

## Popup example

A popup can be declared anywhere inside the transient widget tree. It is queued and rendered after normal content, including when it is nested inside a panel.

```go
var inventoryOpen bool

ui.SingleWindow().Transparent(true).Layout(
    ui.Panel().Title("HUD").Layout(
        ui.Button("Inventory").OnClick(func() {
            inventoryOpen = true
        }),

        ui.Popup(&inventoryOpen).
            ID("inventory-popup").
            Title("Inventory").
            At(120, 80).
            Size(360, 260).
            Layout(
                ui.Grid(6, inventorySlots...),
                ui.Button("Close").OnClick(func() {
                    inventoryOpen = false
                }),
            ),
    ),
)
```

Use `ui.Modal` instead of `ui.Popup` for pause menus and confirmations that must block the entire interface.

```go
ui.Modal(&pauseOpen).
    ID("pause-menu").
    Title("Paused").
    Size(320, 180).
    Layout(
        ui.Button("Resume").OnClick(func() { pauseOpen = false }),
        ui.Button("Quit").OnClick(quit),
    )
```

## Overlap and input behavior

Input is not dispatched while widgets are laid out. Each interactive widget first registers a hit region. After the complete tree and all queued overlays have been built, the UI resolves input from the last registered region backward.

That produces these rules:

1. The last control drawn at a point is the only control that can receive the click.
2. Popup panel space consumes clicks before controls behind the popup.
3. Popup child controls are registered after the panel and remain clickable.
4. A modal creates an interaction floor, so controls behind it cannot receive pointer or keyboard input.
5. Scroll clipping also clips child hit regions, not only rendering.
6. A press captured by one control cannot be released into another control.

`Panel` captures blank panel space by default. Disable that when intentionally creating a click-through decorative panel:

```go
ui.Panel().CapturePointer(false).Layout(...)
```

For a full-screen menu, the root can capture all pointer input:

```go
ui.SingleWindow().CapturePointer(true).Layout(...)
```

For a HUD, use a transparent, non-capturing root and let its panels and controls capture only their own regions:

```go
ui.SingleWindow().Transparent(true).Layout(...)
```

## Preventing the game world from receiving UI input

After `Driver.Update`, query the ownership flags before routing the same input into the world:

```go
gui.Update(width, height, buildUI())

if !gui.WantsPointer() {
    updateWorldPointerInput()
}
if !gui.WantsKeyboard() {
    updateWorldKeyboardInput()
}
```

A modal always captures the pointer through its full-screen backdrop and clears keyboard focus owned by controls below the modal.

## Copy into Roguefront

Copy `pkg/ui` into the existing repository. The package imports already use the `roguefront` module path.

The included `go.mod` only makes this folder independently runnable. Do not overwrite Roguefront's existing `go.mod`; use the Ebitengine dependency already present in the project.

The uploaded `app.go` integration is represented in:

- `integration/app.go.example`
- `integration/app.go.patch`
- `integration/app.go.ui-example`

For production, the UI tree should normally live in the active stage rather than in the application root.

## Run

```sh
go mod tidy # only needed when running this folder as a standalone module
go test ./pkg/ui
go test -race ./pkg/ui
go run ./cmd/ui-demo
```

The demo includes automatic full-axis containers, responsive row wrapping, root-page scrolling, settings, health progress, tabs, inventory slots, a clipped mission list, text overflow examples, a popup positioned over another button, and a modal pause menu.

## Current limitations

- `TextInput` is single-line and edits at the end of the string. It keeps the end caret visible, but selection and a movable internal cursor are not implemented yet.
- Keyboard focus supports pointer focus and Tab/Shift+Tab traversal. Full directional/gamepad navigation is not implemented yet.
- `ScrollArea` currently supports wheel scrolling; its local thumb is not draggable yet. Root-page scrollbar thumbs are draggable.
- The default font is the Ebitengine bitmap font. A custom font/measurement provider should be the next rendering API extension.
