package ui

// ButtonWidget is a clickable push button.
type ButtonWidget struct {
	text     string
	onClick  func()
	explicit string
	width    int
	height   int
	disabled bool
	selected bool
}

// Button creates a push button.
func Button(text string) *ButtonWidget {
	return &ButtonWidget{text: text}
}

// OnClick sets the function called when the button is pressed and released
// while the cursor remains inside it.
func (b *ButtonWidget) OnClick(fn func()) *ButtonWidget {
	b.onClick = fn
	return b
}

// ID gives the widget a stable semantic suffix.
func (b *ButtonWidget) ID(id string) *ButtonWidget {
	b.explicit = id
	return b
}

// Size overrides the preferred button size. Non-positive values keep defaults.
func (b *ButtonWidget) Size(width, height int) *ButtonWidget {
	b.width = width
	b.height = height
	return b
}

// Disabled controls whether the button can receive input.
func (b *ButtonWidget) Disabled(disabled bool) *ButtonWidget {
	b.disabled = disabled
	return b
}

// Selected draws the button with the accent color. It is useful for tabs and
// toggle groups.
func (b *ButtonWidget) Selected(selected bool) *ButtonWidget {
	b.selected = selected
	return b
}

func (b *ButtonWidget) measure(ctx *layoutContext) Size {
	text := ctx.textSize(b.text)
	width := max(ctx.ui.theme.MinButtonWidth, text.W+ctx.ui.theme.Padding*2)
	height := ctx.ui.theme.ButtonHeight
	if b.width > 0 {
		width = b.width
	}
	if b.height > 0 {
		height = b.height
	}
	return Size{W: width, H: height}
}

func (b *ButtonWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	u := ctx.ui
	id := explicitPath(path, b.explicit)

	base := u.theme.Button
	if b.selected {
		base = u.theme.Accent
	}
	if b.disabled {
		base = u.theme.ButtonDisabled
	}
	fillIndex := u.append(Command{Kind: CommandFillRect, Rect: bounds, Color: base})
	if u.theme.BorderWidth > 0 {
		u.append(Command{Kind: CommandStrokeRect, Rect: bounds, Color: u.theme.Border})
	}

	textColor := u.theme.Text
	if b.disabled {
		textColor = u.theme.TextMuted
	}
	textRect := bounds.InsetXY(max(u.theme.BorderWidth, u.theme.Padding/2), 0)
	visibleText := ellipsizeText(b.text, textRuneCapacity(textRect.W, u.theme.GlyphWidth))
	textSize := ctx.textSize(visibleText)
	appendClippedText(u, visibleText, Point{
		X: textRect.X + max(0, (textRect.W-textSize.W)/2),
		Y: bounds.Y + max(0, (bounds.H-textSize.H)/2),
	}, textRect, textColor)

	u.register(interaction{
		id:        id,
		rect:      bounds,
		enabled:   !b.disabled,
		capture:   true,
		focusable: true,
		onClick:   b.onClick,
		visual: func(hovered, active, focused bool) {
			fill := base
			if b.disabled {
				fill = u.theme.ButtonDisabled
			} else if active {
				fill = u.theme.ButtonActive
			} else if hovered || focused {
				if b.selected {
					fill = u.theme.AccentHover
				} else {
					fill = u.theme.ButtonHover
				}
			}
			u.commands[fillIndex].Color = fill
		},
	})
}
