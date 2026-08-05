package ui

// PopupWidget is rendered after normal SingleWindow content and blocks pointer
// input through its panel. Modal popups block the entire viewport.
type PopupWidget struct {
	open           *bool
	title          string
	children       []Widget
	width          int
	height         int
	x              int
	y              int
	positioned     bool
	modal          bool
	closeOnOutside bool
	closable       bool
	explicit       string
}

// Popup creates a non-modal popup. Its panel still blocks underlying controls.
func Popup(open *bool) *PopupWidget {
	return &PopupWidget{open: open, closable: true}
}

// Modal creates a popup that blocks all underlying pointer and keyboard input.
func Modal(open *bool) *PopupWidget {
	return &PopupWidget{open: open, modal: true, closable: true}
}

func (p *PopupWidget) isOverlay()                             {}
func (p *PopupWidget) ID(id string) *PopupWidget              { p.explicit = id; return p }
func (p *PopupWidget) Title(title string) *PopupWidget        { p.title = title; return p }
func (p *PopupWidget) Layout(children ...Widget) *PopupWidget { p.children = children; return p }
func (p *PopupWidget) Size(width, height int) *PopupWidget {
	p.width = width
	p.height = height
	return p
}
func (p *PopupWidget) At(x, y int) *PopupWidget                 { p.x = x; p.y = y; p.positioned = true; return p }
func (p *PopupWidget) CloseOnOutside(enabled bool) *PopupWidget { p.closeOnOutside = enabled; return p }
func (p *PopupWidget) Closable(enabled bool) *PopupWidget       { p.closable = enabled; return p }
func (p *PopupWidget) measure(_ *layoutContext) Size            { return Size{} }

func (p *PopupWidget) layout(ctx *layoutContext, _ Rect, path string) {
	if p.open == nil || !*p.open {
		return
	}
	ctx.ui.queueOverlay(func() { p.layoutOverlay(ctx, path) })
}

func (p *PopupWidget) layoutOverlay(ctx *layoutContext, path string) {
	if p.open == nil || !*p.open {
		return
	}
	u := ctx.ui
	id := explicitPath(path, p.explicit)
	viewport := ctx.viewport
	width := p.width
	height := p.height
	if width <= 0 {
		width = u.theme.PopupWidth
	}
	if height <= 0 {
		height = u.theme.PopupHeight
	}
	width = min(width, viewport.W)
	height = min(height, viewport.H)
	x := viewport.X + (viewport.W-width)/2
	y := viewport.Y + (viewport.H-height)/2
	if p.positioned {
		x = clampInt(viewport.X+p.x, viewport.X, max(viewport.X, viewport.X+viewport.W-width))
		y = clampInt(viewport.Y+p.y, viewport.Y, max(viewport.Y, viewport.Y+viewport.H-height))
	}
	panel := Rect{X: x, Y: y, W: width, H: height}

	if u.input.EscapePressed && p.closable {
		*p.open = false
	}

	if p.modal {
		u.beginModal()
		u.append(Command{Kind: CommandFillRect, Rect: viewport, Color: u.theme.Backdrop})
		u.register(interaction{
			id: id + "/backdrop", rect: viewport, enabled: true, capture: true,
			onClick: func() {
				if p.closeOnOutside {
					*p.open = false
				}
			},
		})
	}

	u.append(Command{Kind: CommandFillRect, Rect: panel, Color: u.theme.PanelBG})
	u.append(Command{Kind: CommandStrokeRect, Rect: panel, Color: u.theme.Border})
	// This interaction is deliberately registered before popup children. Empty
	// panel space consumes input, while child controls remain topmost.
	u.register(interaction{id: id + "/panel", rect: panel, enabled: true, capture: true})

	titleHeight := 0
	if p.title != "" || p.closable {
		titleHeight = u.theme.ControlHeight
		titleRect := Rect{X: panel.X, Y: panel.Y, W: panel.W, H: titleHeight}
		u.append(Command{Kind: CommandFillRect, Rect: titleRect, Color: u.theme.PanelTitleBG})

		textRight := titleRect.X + titleRect.W - u.theme.Padding
		if p.closable {
			closeSize := max(18, titleHeight-4)
			closeRect := Rect{X: titleRect.X + titleRect.W - closeSize - 2, Y: titleRect.Y + 2, W: closeSize, H: closeSize}
			textRight = closeRect.X - u.theme.Spacing
			Button("X").ID("close").Size(closeSize, closeSize).OnClick(func() { *p.open = false }).layout(ctx, closeRect, childPath(id, 0))
		}
		if p.title != "" {
			textRect := Rect{
				X: titleRect.X + u.theme.Padding,
				Y: titleRect.Y,
				W: max(0, textRight-(titleRect.X+u.theme.Padding)),
				H: titleRect.H,
			}
			title := ellipsizeText(p.title, textRuneCapacity(textRect.W, u.theme.GlyphWidth))
			appendClippedText(u, title,
				Point{X: textRect.X, Y: titleRect.Y + max(0, (titleRect.H-u.theme.TextHeight)/2)},
				textRect, u.theme.Text)
		}
	}

	content := Rect{
		X: panel.X + u.theme.Padding,
		Y: panel.Y + titleHeight + u.theme.Padding,
		W: max(0, panel.W-u.theme.Padding*2),
		H: max(0, panel.H-titleHeight-u.theme.Padding*2),
	}
	column := &ColumnWidget{children: p.children, spacing: -1}
	u.append(Command{Kind: CommandPushClip, Rect: content})
	u.pushHitClip(content)
	column.layout(ctx, content, childPath(id, 1))
	u.popHitClip()
	u.append(Command{Kind: CommandPopClip})
}
