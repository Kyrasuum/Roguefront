package ui

// SelectableWidget is a full-width list/menu item.
type SelectableWidget struct {
	text     string
	selected bool
	onClick  func()
	explicit string
	width    int
	disabled bool
}

// Selectable creates a list item suitable for inventories and menus.
func Selectable(text string, selected bool) *SelectableWidget {
	return &SelectableWidget{text: text, selected: selected}
}
func (s *SelectableWidget) ID(id string) *SelectableWidget           { s.explicit = id; return s }
func (s *SelectableWidget) Width(width int) *SelectableWidget        { s.width = width; return s }
func (s *SelectableWidget) Disabled(disabled bool) *SelectableWidget { s.disabled = disabled; return s }
func (s *SelectableWidget) OnClick(fn func()) *SelectableWidget      { s.onClick = fn; return s }
func (s *SelectableWidget) measure(ctx *layoutContext) Size {
	width := s.width
	if width <= 0 {
		width = max(140, ctx.textSize(s.text).W+ctx.ui.theme.Padding*2)
	}
	return Size{W: width, H: ctx.ui.theme.ControlHeight}
}
func (s *SelectableWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	u := ctx.ui
	id := explicitPath(path, s.explicit)
	base := u.theme.PanelBG
	if s.selected {
		base = u.theme.Selection
	}
	if s.disabled {
		base = u.theme.ButtonDisabled
	}
	fillIndex := u.append(Command{Kind: CommandFillRect, Rect: bounds, Color: base})
	color := u.theme.Text
	if s.disabled {
		color = u.theme.TextMuted
	}
	textRect := bounds.InsetXY(u.theme.Padding, 0)
	visibleText := ellipsizeText(s.text, textRuneCapacity(textRect.W, u.theme.GlyphWidth))
	appendClippedText(u, visibleText,
		Point{X: textRect.X, Y: bounds.Y + max(0, (bounds.H-u.theme.TextHeight)/2)},
		textRect, color)
	u.register(interaction{
		id: id, rect: bounds, enabled: !s.disabled, capture: true, focusable: true, onClick: s.onClick,
		visual: func(hovered, active, focused bool) {
			fill := base
			if !s.disabled && active {
				fill = u.theme.ButtonActive
			} else if !s.disabled && (hovered || focused) {
				fill = u.theme.ButtonHover
			}
			u.commands[fillIndex].Color = fill
		},
	})
}

// TabBarWidget selects one index from a set of labels.
type TabBarWidget struct {
	active *int
	labels []string
}

// TabBar creates a horizontal tab selector.
func TabBar(active *int, labels ...string) *TabBarWidget {
	return &TabBarWidget{active: active, labels: labels}
}
func (t *TabBarWidget) row() Widget {
	children := make([]Widget, 0, len(t.labels))
	for i, label := range t.labels {
		index := i
		selected := t.active != nil && *t.active == index
		children = append(children, Button(label).ID(label).Selected(selected).OnClick(func() {
			if t.active != nil {
				*t.active = index
			}
		}))
	}
	return Row(children...)
}
func (t *TabBarWidget) measure(ctx *layoutContext) Size { return t.row().measure(ctx) }
func (t *TabBarWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	t.row().layout(ctx, bounds, path)
}
