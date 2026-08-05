package ui

import "fmt"

// SliderFloatWidget edits a caller-owned floating point value.
type SliderFloatWidget struct {
	label    string
	value    *float64
	min      float64
	max      float64
	width    int
	explicit string
	disabled bool
	onChange func(float64)
	format   string
}

// SliderFloat creates a horizontal slider.
func SliderFloat(label string, value *float64, minValue, maxValue float64) *SliderFloatWidget {
	if maxValue < minValue {
		minValue, maxValue = maxValue, minValue
	}
	return &SliderFloatWidget{label: label, value: value, min: minValue, max: maxValue, format: "%.2f"}
}

func (s *SliderFloatWidget) ID(id string) *SliderFloatWidget    { s.explicit = id; return s }
func (s *SliderFloatWidget) Width(width int) *SliderFloatWidget { s.width = width; return s }
func (s *SliderFloatWidget) Disabled(disabled bool) *SliderFloatWidget {
	s.disabled = disabled
	return s
}
func (s *SliderFloatWidget) OnChange(fn func(float64)) *SliderFloatWidget { s.onChange = fn; return s }
func (s *SliderFloatWidget) Format(format string) *SliderFloatWidget {
	if format != "" {
		s.format = format
	}
	return s
}

func (s *SliderFloatWidget) measure(ctx *layoutContext) Size {
	width := s.width
	if width <= 0 {
		width = ctx.ui.theme.SliderWidth
	}
	labelWidth := 0
	if s.label != "" {
		labelWidth = ctx.textSize(s.label).W + ctx.ui.theme.Spacing
	}
	valueWidth := ctx.textSize(fmt.Sprintf(s.format, s.max)).W + ctx.ui.theme.Spacing
	return Size{W: labelWidth + width + valueWidth, H: ctx.ui.theme.ControlHeight}
}

func (s *SliderFloatWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	u := ctx.ui
	id := explicitPath(path, s.explicit)
	x := bounds.X
	if s.label != "" {
		labelSize := ctx.textSize(s.label)
		labelRect := Rect{X: x, Y: bounds.Y, W: min(labelSize.W, bounds.W), H: bounds.H}
		label := ellipsizeText(s.label, textRuneCapacity(labelRect.W, u.theme.GlyphWidth))
		appendClippedText(u, label,
			Point{X: x, Y: bounds.Y + max(0, (bounds.H-u.theme.TextHeight)/2)},
			labelRect, u.theme.Text)
		x += labelRect.W + u.theme.Spacing
	}
	trackWidth := s.width
	if trackWidth <= 0 {
		trackWidth = u.theme.SliderWidth
	}
	track := Rect{X: x, Y: bounds.Y + bounds.H/2 - 3, W: trackWidth, H: 6}
	hit := Rect{X: x, Y: bounds.Y, W: trackWidth, H: bounds.H}
	u.append(Command{Kind: CommandFillRect, Rect: track, Color: u.theme.ProgressBG})

	value := s.min
	if s.value != nil {
		value = clampFloat(*s.value, s.min, s.max)
	}
	ratio := 0.0
	if s.max > s.min {
		ratio = (value - s.min) / (s.max - s.min)
	}
	filled := track
	filled.W = int(float64(track.W) * ratio)
	u.append(Command{Kind: CommandFillRect, Rect: filled, Color: u.theme.Accent})
	knobX := track.X + int(float64(track.W-8)*ratio)
	knob := Rect{X: knobX, Y: bounds.Y + 2, W: 8, H: max(4, bounds.H-4)}
	knobIndex := u.append(Command{Kind: CommandFillRect, Rect: knob, Color: u.theme.Button})
	u.append(Command{Kind: CommandStrokeRect, Rect: knob, Color: u.theme.Border})

	valueText := fmt.Sprintf(s.format, value)
	valueX := hit.X + hit.W + u.theme.Spacing
	valueRect := Rect{X: valueX, Y: bounds.Y, W: max(0, bounds.X+bounds.W-valueX), H: bounds.H}
	valueText = ellipsizeText(valueText, textRuneCapacity(valueRect.W, u.theme.GlyphWidth))
	appendClippedText(u, valueText,
		Point{X: valueRect.X, Y: bounds.Y + max(0, (bounds.H-u.theme.TextHeight)/2)},
		valueRect, u.theme.Text)

	setFromCursor := func(point Point) {
		if s.value == nil || s.max <= s.min {
			return
		}
		r := clampFloat(float64(point.X-track.X)/float64(max(1, track.W)), 0, 1)
		newValue := s.min + (s.max-s.min)*r
		if newValue != *s.value {
			*s.value = newValue
			if s.onChange != nil {
				s.onChange(newValue)
			}
		}
	}
	u.register(interaction{
		id: id, rect: hit, enabled: !s.disabled && s.value != nil, capture: true, focusable: true,
		onDrag: setFromCursor,
		onKey: func(input InputState) {
			if s.value == nil || s.max <= s.min {
				return
			}
			step := (s.max - s.min) / 100
			newValue := *s.value
			if input.LeftPressed {
				newValue -= step
			}
			if input.RightPressed {
				newValue += step
			}
			newValue = clampFloat(newValue, s.min, s.max)
			if newValue != *s.value {
				*s.value = newValue
				if s.onChange != nil {
					s.onChange(newValue)
				}
			}
		},
		visual: func(hovered, active, focused bool) {
			color := u.theme.Button
			if s.disabled {
				color = u.theme.ButtonDisabled
			} else if active {
				color = u.theme.ButtonActive
			} else if hovered || focused {
				color = u.theme.AccentHover
			}
			u.commands[knobIndex].Color = color
		},
	})
}
