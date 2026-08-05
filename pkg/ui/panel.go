package ui

// PanelWidget groups widgets on a framed background.
type PanelWidget struct {
	title          string
	children       []Widget
	width          int
	height         int
	padding        int
	explicit       string
	capturePointer bool
}

// Panel creates a framed game UI panel. With no fixed size, the panel expands
// to fit its contents.
func Panel(children ...Widget) *PanelWidget {
	return &PanelWidget{children: children, padding: -1, capturePointer: true}
}

// ID gives the panel a stable semantic suffix.
func (p *PanelWidget) ID(id string) *PanelWidget {
	p.explicit = id
	return p
}

// CapturePointer controls whether blank panel space consumes pointer input.
func (p *PanelWidget) CapturePointer(capture bool) *PanelWidget {
	p.capturePointer = capture
	return p
}

// Title adds a title bar. Long titles are automatically ellipsized.
func (p *PanelWidget) Title(title string) *PanelWidget {
	p.title = title
	return p
}

// Layout replaces panel content.
func (p *PanelWidget) Layout(children ...Widget) *PanelWidget {
	p.children = children
	return p
}

// Size sets a fixed dimension when the corresponding value is positive. A
// zero height keeps automatic vertical expansion, which is useful with Wrap.
func (p *PanelWidget) Size(width, height int) *PanelWidget {
	p.width = width
	p.height = height
	return p
}

// Width fixes the panel width while keeping automatic height unless Height is
// also specified.
func (p *PanelWidget) Width(width int) *PanelWidget {
	p.width = width
	return p
}

// Height fixes the panel height. Content outside it is clipped; use ScrollArea
// for content that should remain accessible.
func (p *PanelWidget) Height(height int) *PanelWidget {
	p.height = height
	return p
}

// Padding overrides the theme padding.
func (p *PanelWidget) Padding(padding int) *PanelWidget {
	p.padding = max(0, padding)
	return p
}

func (p *PanelWidget) pad(ctx *layoutContext) int {
	if p.padding >= 0 {
		return p.padding
	}
	return ctx.ui.theme.Padding
}

func (p *PanelWidget) titleHeight(ctx *layoutContext) int {
	if p.title == "" {
		return 0
	}
	return ctx.ui.theme.ControlHeight
}

func (p *PanelWidget) measure(ctx *layoutContext) Size {
	return p.measureWithin(ctx, 0)
}

func (p *PanelWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	pad := p.pad(ctx)
	titleHeight := p.titleHeight(ctx)
	available := 0
	if p.width > 0 {
		available = max(0, p.width-pad*2)
		if maxWidth > 0 {
			available = max(0, min(p.width, maxWidth)-pad*2)
		}
	} else if maxWidth > 0 {
		available = max(0, maxWidth-pad*2)
	}

	column := &ColumnWidget{children: p.children, spacing: -1}
	content := column.measureWithin(ctx, available)
	size := Size{W: content.W + pad*2, H: content.H + pad*2 + titleHeight}
	if p.width > 0 {
		size.W = p.width
	}
	if maxWidth > 0 {
		size.W = min(size.W, maxWidth)
	}
	if p.height > 0 {
		size.H = p.height
	}
	return size
}

func (p *PanelWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	id := explicitPath(path, p.explicit)
	ctx.ui.append(Command{Kind: CommandFillRect, Rect: bounds, Color: ctx.ui.theme.PanelBG})
	if p.capturePointer {
		// Register before children so child controls remain topmost.
		ctx.ui.register(interaction{id: id + "/panel", rect: bounds, enabled: true, capture: true})
	}
	ctx.ui.append(Command{Kind: CommandStrokeRect, Rect: bounds, Color: ctx.ui.theme.Border})

	titleHeight := p.titleHeight(ctx)
	if titleHeight > 0 {
		titleRect := Rect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: titleHeight}
		ctx.ui.append(Command{Kind: CommandFillRect, Rect: titleRect, Color: ctx.ui.theme.PanelTitleBG})
		textRect := titleRect.InsetXY(ctx.ui.theme.Padding, 0)
		title := ellipsizeText(p.title, textRuneCapacity(textRect.W, ctx.ui.theme.GlyphWidth))
		appendClippedText(ctx.ui, title,
			Point{X: textRect.X, Y: titleRect.Y + max(0, (titleRect.H-ctx.ui.theme.TextHeight)/2)},
			textRect, ctx.ui.theme.Text)
	}

	pad := p.pad(ctx)
	content := Rect{
		X: bounds.X + pad,
		Y: bounds.Y + titleHeight + pad,
		W: max(0, bounds.W-pad*2),
		H: max(0, bounds.H-titleHeight-pad*2),
	}
	column := &ColumnWidget{children: p.children, spacing: -1}
	ctx.ui.append(Command{Kind: CommandPushClip, Rect: content})
	ctx.ui.pushHitClip(content)
	column.layout(ctx, content, childPath(path, 0))
	ctx.ui.popHitClip()
	ctx.ui.append(Command{Kind: CommandPopClip})
}
