package ui

import "unicode"

// TextInputWidget edits a caller-owned string.
type TextInputWidget struct {
	label       string
	value       *string
	placeholder string
	width       int
	explicit    string
	disabled    bool
	maxRunes    int
	onSubmit    func(string)
	onChange    func(string)
}

// TextInput creates a single-line text field. Long values are ellipsized while
// unfocused and horizontally scrolled to keep the edit caret visible while
// focused.
func TextInput(label string, value *string) *TextInputWidget {
	return &TextInputWidget{label: label, value: value}
}

func (t *TextInputWidget) ID(id string) *TextInputWidget             { t.explicit = id; return t }
func (t *TextInputWidget) Placeholder(value string) *TextInputWidget { t.placeholder = value; return t }
func (t *TextInputWidget) Width(width int) *TextInputWidget          { t.width = width; return t }
func (t *TextInputWidget) Disabled(disabled bool) *TextInputWidget   { t.disabled = disabled; return t }
func (t *TextInputWidget) MaxRunes(count int) *TextInputWidget       { t.maxRunes = max(0, count); return t }
func (t *TextInputWidget) OnSubmit(fn func(string)) *TextInputWidget { t.onSubmit = fn; return t }
func (t *TextInputWidget) OnChange(fn func(string)) *TextInputWidget { t.onChange = fn; return t }

func (t *TextInputWidget) measure(ctx *layoutContext) Size {
	width := t.width
	if width <= 0 {
		width = ctx.ui.theme.InputWidth
	}
	if t.label != "" {
		width += ctx.textSize(t.label).W + ctx.ui.theme.Spacing
	}
	return Size{W: width, H: ctx.ui.theme.ControlHeight}
}

func (t *TextInputWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	u := ctx.ui
	id := explicitPath(path, t.explicit)
	x := bounds.X

	fieldTarget := t.width
	if fieldTarget <= 0 {
		fieldTarget = u.theme.InputWidth
	}
	if t.label != "" && bounds.W > 0 {
		minimumField := min(fieldTarget, max(24, bounds.W/3))
		labelWidth := max(0, bounds.W-minimumField-u.theme.Spacing)
		labelText := ellipsizeText(t.label, textRuneCapacity(labelWidth, u.theme.GlyphWidth))
		actualLabelWidth := min(labelWidth, ctx.textSize(labelText).W)
		labelRect := Rect{X: x, Y: bounds.Y, W: labelWidth, H: bounds.H}
		appendClippedText(u, labelText,
			Point{X: x, Y: bounds.Y + max(0, (bounds.H-u.theme.TextHeight)/2)},
			labelRect, u.theme.Text)
		x += actualLabelWidth + u.theme.Spacing
	}

	field := Rect{X: x, Y: bounds.Y, W: max(0, bounds.X+bounds.W-x), H: bounds.H}
	fillIndex := u.append(Command{Kind: CommandFillRect, Rect: field, Color: u.theme.InputBG})
	borderIndex := u.append(Command{Kind: CommandStrokeRect, Rect: field, Color: u.theme.Border})
	textRect := field.InsetXY(max(1, u.theme.Padding/2), 0)

	visibleText := func(focused bool) (string, bool) {
		value := ""
		if t.value != nil {
			value = *t.value
		}
		placeholder := value == "" && t.placeholder != "" && !focused
		if placeholder {
			value = t.placeholder
		}
		capacity := textRuneCapacity(textRect.W, u.theme.GlyphWidth)
		if focused {
			return tailText(value+"|", capacity), false
		}
		return ellipsizeText(value, capacity), placeholder
	}

	initialText, placeholder := visibleText(false)
	textColor := u.theme.Text
	if placeholder {
		textColor = u.theme.TextMuted
	}
	textCommand := appendClippedText(u, initialText,
		Point{X: textRect.X, Y: field.Y + max(0, (field.H-u.theme.TextHeight)/2)},
		textRect, textColor)

	changed := func() {
		if t.onChange != nil && t.value != nil {
			t.onChange(*t.value)
		}
	}
	u.register(interaction{
		id: id, rect: field, enabled: !t.disabled && t.value != nil, capture: true, focusable: true,
		onKey: func(input InputState) {
			if t.value == nil {
				return
			}
			runes := []rune(*t.value)
			modified := false
			if (input.BackspacePressed || input.DeletePressed) && len(runes) > 0 {
				runes = runes[:len(runes)-1]
				modified = true
			}
			for _, r := range input.TypedRunes {
				if unicode.IsControl(r) {
					continue
				}
				if t.maxRunes > 0 && len(runes) >= t.maxRunes {
					break
				}
				runes = append(runes, r)
				modified = true
			}
			if modified {
				*t.value = string(runes)
				changed()
			}
			if input.EnterPressed && t.onSubmit != nil {
				t.onSubmit(*t.value)
			}
		},
		visual: func(hovered, active, focused bool) {
			fill := u.theme.InputBG
			border := u.theme.Border
			if t.disabled {
				fill = u.theme.ButtonDisabled
			} else if hovered || active {
				fill = u.theme.InputHover
			}
			if focused {
				border = u.theme.Accent
			}
			u.commands[fillIndex].Color = fill
			u.commands[borderIndex].Color = border
			if textCommand >= 0 {
				text, isPlaceholder := visibleText(focused)
				u.commands[textCommand].Text = text
				u.commands[textCommand].Color = u.theme.Text
				if isPlaceholder {
					u.commands[textCommand].Color = u.theme.TextMuted
				}
			}
		},
	})
}
