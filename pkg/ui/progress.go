package ui

import "fmt"

// ProgressBarWidget displays a normalized value.
type ProgressBarWidget struct {
	value     float64
	width     int
	height    int
	showValue bool
	text      string
}

// ProgressBar creates a normalized progress bar. Values are clamped to [0,1].
func ProgressBar(value float64) *ProgressBarWidget {
	return &ProgressBarWidget{value: value, width: 180, height: 18}
}

func (p *ProgressBarWidget) Size(width, height int) *ProgressBarWidget {
	if width > 0 {
		p.width = width
	}
	if height > 0 {
		p.height = height
	}
	return p
}

// ShowValue overlays a percentage label.
func (p *ProgressBarWidget) ShowValue(show bool) *ProgressBarWidget {
	p.showValue = show
	return p
}

// Text overlays a custom label instead of a percentage.
func (p *ProgressBarWidget) Text(text string) *ProgressBarWidget {
	p.text = text
	return p
}

func (p *ProgressBarWidget) measure(_ *layoutContext) Size { return Size{W: p.width, H: p.height} }
func (p *ProgressBarWidget) layout(ctx *layoutContext, bounds Rect, _ string) {
	value := clampFloat(p.value, 0, 1)
	ctx.ui.append(Command{Kind: CommandFillRect, Rect: bounds, Color: ctx.ui.theme.ProgressBG})
	fill := bounds
	fill.W = int(float64(bounds.W) * value)
	ctx.ui.append(Command{Kind: CommandFillRect, Rect: fill, Color: ctx.ui.theme.Accent})
	ctx.ui.append(Command{Kind: CommandStrokeRect, Rect: bounds, Color: ctx.ui.theme.Border})
	if p.showValue || p.text != "" {
		text := p.text
		if text == "" {
			text = fmt.Sprintf("%.0f%%", value*100)
		}
		textRect := bounds.InsetXY(max(1, ctx.ui.theme.BorderWidth), 0)
		text = ellipsizeText(text, textRuneCapacity(textRect.W, ctx.ui.theme.GlyphWidth))
		size := ctx.textSize(text)
		appendClippedText(ctx.ui, text,
			Point{X: textRect.X + max(0, (textRect.W-size.W)/2), Y: bounds.Y + max(0, (bounds.H-size.H)/2)},
			textRect, ctx.ui.theme.Text)
	}
}
