package ui

import (
	"strconv"
	"strings"
)

// Widget is a node in the transient widget tree built each update.
type Widget interface {
	measure(*layoutContext) Size
	layout(*layoutContext, Rect, string)
}

// Constraints describes the finite space offered by a parent. A zero value on
// either axis means that axis is unbounded while measuring.
type Constraints struct {
	MaxWidth  int
	MaxHeight int
}

type widthMeasurable interface {
	measureWithin(*layoutContext, int) Size
}

type constrainedMeasurable interface {
	measureConstrained(*layoutContext, Constraints) Size
}

// fillPolicy is intentionally separate from measurement. Containers report
// their natural content size while measuring, then a parent may give them
// remaining space on the requested axes during layout.
type fillPolicy interface {
	fillsWidth() bool
	fillsHeight() bool
}

func measureConstrained(ctx *layoutContext, widget Widget, constraints Constraints) Size {
	if widget == nil {
		return Size{}
	}
	constraints.MaxWidth = max(0, constraints.MaxWidth)
	constraints.MaxHeight = max(0, constraints.MaxHeight)

	if constrained, ok := widget.(constrainedMeasurable); ok {
		return constrained.measureConstrained(ctx, constraints)
	}
	if constrained, ok := widget.(widthMeasurable); ok {
		return constrained.measureWithin(ctx, constraints.MaxWidth)
	}

	size := widget.measure(ctx)
	if constraints.MaxWidth > 0 {
		size.W = min(size.W, constraints.MaxWidth)
	}
	return size
}

func measureWithin(ctx *layoutContext, widget Widget, maxWidth int) Size {
	return measureConstrained(ctx, widget, Constraints{MaxWidth: maxWidth})
}

func fillsWidth(widget Widget) bool {
	policy, ok := widget.(fillPolicy)
	return ok && policy.fillsWidth()
}

func fillsHeight(widget Widget) bool {
	policy, ok := widget.(fillPolicy)
	return ok && policy.fillsHeight()
}

func boolOption(defaultValue bool, values []bool) bool {
	if len(values) == 0 {
		return defaultValue
	}
	return values[0]
}

type overlayWidget interface {
	Widget
	isOverlay()
}

func isOverlayWidget(widget Widget) bool {
	_, ok := widget.(overlayWidget)
	return ok
}

type layoutContext struct {
	ui       *UI
	viewport Rect
}

func (c *layoutContext) textSize(value string) Size {
	lines := naturalTextLines(value)
	return textLinesSize(lines, c.ui.theme.GlyphWidth, c.ui.theme.TextHeight)
}

func childPath(parent string, index int) string {
	if parent == "" {
		return strconv.Itoa(index)
	}
	return parent + "/" + strconv.Itoa(index)
}

func explicitPath(path, id string) string {
	if id == "" {
		return path
	}
	return path + "#" + strings.ReplaceAll(id, "#", "##")
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func clampFloat(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
