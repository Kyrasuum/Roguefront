package ui

// LabelWidget displays text using an explicit overflow policy.
type LabelWidget struct {
	text     string
	width    int
	overflow TextOverflow
	maxLines int
}

// Label creates a text label. Labels expand to their natural size by default.
func Label(text string) *LabelWidget {
	return &LabelWidget{text: text, overflow: TextOverflowExpand}
}

// Width sets a preferred or maximum text width depending on the overflow mode.
// Wrap and Ellipsis treat it as the available width. Expand uses it as a hard
// viewport and clips any text that does not fit.
func (l *LabelWidget) Width(width int) *LabelWidget {
	l.width = max(0, width)
	return l
}

// Overflow selects the label overflow policy.
func (l *LabelWidget) Overflow(mode TextOverflow) *LabelWidget {
	l.overflow = mode
	return l
}

// Expand keeps the text at its natural size and allows auto-sized parents to
// grow around it. It is the default policy.
func (l *LabelWidget) Expand() *LabelWidget {
	l.overflow = TextOverflowExpand
	return l
}

// Wrap wraps text to the width supplied by Width or by the parent. The label's
// height automatically expands to contain the resulting lines.
func (l *LabelWidget) Wrap() *LabelWidget {
	l.overflow = TextOverflowWrap
	return l
}

// Ellipsis keeps the label on one line and shortens its suffix with … when it
// cannot fit in the supplied width.
func (l *LabelWidget) Ellipsis() *LabelWidget {
	l.overflow = TextOverflowEllipsis
	return l
}

// MaxLines limits wrapped text to a maximum number of lines. The final visible
// line receives an ellipsis when additional lines are hidden. Zero is unlimited.
func (l *LabelWidget) MaxLines(lines int) *LabelWidget {
	l.maxLines = max(0, lines)
	return l
}

func (l *LabelWidget) availableWidth(maxWidth int) int {
	if l.width > 0 && maxWidth > 0 {
		return min(l.width, maxWidth)
	}
	if l.width > 0 {
		return l.width
	}
	return maxWidth
}

func (l *LabelWidget) measure(ctx *layoutContext) Size {
	return l.measureWithin(ctx, 0)
}

func (l *LabelWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	natural := textLinesSize(naturalTextLines(l.text), ctx.ui.theme.GlyphWidth, ctx.ui.theme.TextHeight)
	available := l.availableWidth(maxWidth)

	switch l.overflow {
	case TextOverflowWrap:
		if available <= 0 {
			return natural
		}
		lines := labelLines(l.text, l.overflow, available, ctx.ui.theme.GlyphWidth, l.maxLines)
		size := textLinesSize(lines, ctx.ui.theme.GlyphWidth, ctx.ui.theme.TextHeight)
		if l.width > 0 {
			size.W = available
		} else {
			size.W = min(natural.W, available)
		}
		return size
	case TextOverflowEllipsis:
		if available <= 0 {
			available = natural.W
		}
		width := min(natural.W, available)
		if l.width > 0 {
			width = available
		}
		return Size{W: width, H: ctx.ui.theme.TextHeight}
	default:
		if l.width > 0 {
			natural.W = l.width
		} else if maxWidth > 0 {
			natural.W = min(natural.W, maxWidth)
		}
		if l.maxLines > 0 {
			natural.H = min(natural.H, l.maxLines*ctx.ui.theme.TextHeight)
		}
		return natural
	}
}

func (l *LabelWidget) layout(ctx *layoutContext, bounds Rect, _ string) {
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	available := bounds.W
	if l.width > 0 {
		available = min(available, l.width)
	}
	lines := labelLines(l.text, l.overflow, available, ctx.ui.theme.GlyphWidth, l.maxLines)
	if l.overflow == TextOverflowExpand {
		lines = limitTextLines(lines, l.maxLines, textRuneCapacity(available, ctx.ui.theme.GlyphWidth))
	}
	clip := Rect{X: bounds.X, Y: bounds.Y, W: available, H: bounds.H}
	for i, line := range lines {
		y := bounds.Y + i*ctx.ui.theme.TextHeight
		if y >= clip.Y+clip.H {
			break
		}
		appendClippedText(ctx.ui, line, Point{X: bounds.X, Y: y}, clip, ctx.ui.theme.Text)
	}
}
