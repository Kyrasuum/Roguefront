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

type widthMeasurable interface {
	measureWithin(*layoutContext, int) Size
}

func measureWithin(ctx *layoutContext, widget Widget, maxWidth int) Size {
	if widget == nil {
		return Size{}
	}
	if constrained, ok := widget.(widthMeasurable); ok {
		return constrained.measureWithin(ctx, max(0, maxWidth))
	}
	size := widget.measure(ctx)
	if maxWidth > 0 {
		size.W = min(size.W, maxWidth)
	}
	return size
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
