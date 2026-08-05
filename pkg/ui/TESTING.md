# Validation performed

## Core package

The following commands passed:

```sh
gofmt -w ./pkg/ui/*.go ./pkg/ui/ebitenui/*.go ./cmd/ui-demo/*.go
go test ./pkg/ui
go test -race ./pkg/ui
go vet ./pkg/ui
```

The core suite currently covers:

- basic layout command generation
- click-on-release behavior
- cancellation when released outside
- two overlapping buttons, with only the top button firing
- popup panel blocking an underlying button
- popup child controls winning over underlying controls
- modal backdrop blocking controls outside the modal panel
- modal removal of underlying keyboard focus
- nested popup queuing above its containing panel and the rest of the UI
- scroll clipping of child hit regions
- clickable controls inside a scroll area remaining above the scroll surface
- wheel scrolling while the cursor is over a scroll child
- normal panel blank-space capture and clickable panel children
- natural label expansion in auto-sized panels
- wrapped labels increasing fixed-width panel height
- short wrapped labels retaining natural width
- per-line text clipping within panel bounds
- single-line ellipsis fitting the available width
- fixed-width button caption ellipsis
- text input ellipsis and focused horizontal caret scrolling
- wrapped text scrolling inside a clipped viewport
- fixed panel clipping of overflowing child hit regions
- root columns filling the complete available page height
- root rows filling the complete available page width
- `FitWidth` opting a row out of automatic expansion
- automatic row line wrapping under finite width
- `Row.NoWrap` preserving horizontal overflow for scrolling
- automatic column wrapping under finite height
- `Column.NoWrap` preserving vertical overflow for scrolling
- automatic root-page wheel scrolling and visible scrollbars
- `SingleWindow.NoScroll` disabling and resetting page scrolling
- horizontal root-page scrolling with Shift+wheel
- draggable root-page scrollbar tracks
- controls remaining clickable after page translation
- rows nested in root columns retaining the full page width

## Ebitengine adapter and demo

`go test ./...` and `go vet ./...` passed in a validation copy using local API-compatible stubs for Ebitengine v2.8 and bitmapfont. This verifies the package boundaries, imports, method calls, demo, and renderer command switch without requiring a display server.

The actual Ebitengine modules could not be downloaded in this execution environment because outbound DNS/network access was unavailable. The graphical demo therefore was not launched here.

The adapter's Ebitengine v2.8.8 input names and text API were checked against the upstream source, including `AppendInputChars`, `Wheel`, the key constants used by the driver, and `text/v2.DrawOptions` embedding `ebiten.DrawImageOptions`.
