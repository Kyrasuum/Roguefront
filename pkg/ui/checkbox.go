package ui

// CheckboxWidget toggles a caller-owned boolean.
type CheckboxWidget struct {
	text     string
	value    *bool
	onChange func(bool)
	explicit string
	disabled bool
}

// Checkbox creates a labeled checkbox.
func Checkbox(text string, value *bool) *CheckboxWidget {
	return &CheckboxWidget{text: text, value: value}
}

func (c *CheckboxWidget) ID(id string) *CheckboxWidget {
	c.explicit = id
	return c
}

func (c *CheckboxWidget) Disabled(disabled bool) *CheckboxWidget {
	c.disabled = disabled
	return c
}

func (c *CheckboxWidget) OnChange(fn func(bool)) *CheckboxWidget {
	c.onChange = fn
	return c
}

func (c *CheckboxWidget) measure(ctx *layoutContext) Size {
	text := ctx.textSize(c.text)
	return Size{W: ctx.ui.theme.ControlHeight + ctx.ui.theme.Spacing + text.W, H: ctx.ui.theme.ControlHeight}
}

func (c *CheckboxWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	u := ctx.ui
	id := explicitPath(path, c.explicit)
	boxSize := min(bounds.H, u.theme.ControlHeight)
	box := Rect{X: bounds.X, Y: bounds.Y + (bounds.H-boxSize)/2, W: boxSize, H: boxSize}

	fillIndex := u.append(Command{Kind: CommandFillRect, Rect: box, Color: u.theme.InputBG})
	u.append(Command{Kind: CommandStrokeRect, Rect: box, Color: u.theme.Border})
	if c.value != nil && *c.value {
		mark := box.Inset(max(3, box.W/4))
		u.append(Command{Kind: CommandFillRect, Rect: mark, Color: u.theme.Accent})
	}
	textColor := u.theme.Text
	if c.disabled {
		textColor = u.theme.TextMuted
	}
	textRect := Rect{
		X: box.X + box.W + u.theme.Spacing,
		Y: bounds.Y,
		W: max(0, bounds.X+bounds.W-(box.X+box.W+u.theme.Spacing)),
		H: bounds.H,
	}
	visibleText := ellipsizeText(c.text, textRuneCapacity(textRect.W, u.theme.GlyphWidth))
	appendClippedText(u, visibleText,
		Point{X: textRect.X, Y: bounds.Y + max(0, (bounds.H-u.theme.TextHeight)/2)},
		textRect, textColor)

	u.register(interaction{
		id:        id,
		rect:      bounds,
		enabled:   !c.disabled && c.value != nil,
		capture:   true,
		focusable: true,
		onClick: func() {
			*c.value = !*c.value
			if c.onChange != nil {
				c.onChange(*c.value)
			}
		},
		visual: func(hovered, active, focused bool) {
			fill := u.theme.InputBG
			if c.disabled {
				fill = u.theme.ButtonDisabled
			} else if active {
				fill = u.theme.ButtonActive
			} else if hovered || focused {
				fill = u.theme.InputHover
			}
			u.commands[fillIndex].Color = fill
		},
	})
}

// ToggleButton creates a button that reflects and toggles a boolean value.
func ToggleButton(text string, value *bool) *ButtonWidget {
	selected := value != nil && *value
	return Button(text).Selected(selected).OnClick(func() {
		if value != nil {
			*value = !*value
		}
	})
}
