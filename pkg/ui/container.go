package ui

// RowWidget lays out children from left to right.
type RowWidget struct {
	children []Widget
	spacing  int
}

// Row creates a horizontal container.
func Row(children ...Widget) *RowWidget {
	return &RowWidget{children: children, spacing: -1}
}

// Layout replaces the row's children.
func (r *RowWidget) Layout(children ...Widget) *RowWidget {
	r.children = children
	return r
}

// Spacing overrides the theme spacing for this row.
func (r *RowWidget) Spacing(spacing int) *RowWidget {
	r.spacing = spacing
	return r
}

func (r *RowWidget) gap(ctx *layoutContext) int {
	if r.spacing >= 0 {
		return r.spacing
	}
	return ctx.ui.theme.Spacing
}

func (r *RowWidget) measure(ctx *layoutContext) Size {
	return r.measureWithin(ctx, 0)
}

func (r *RowWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	var size Size
	gap := r.gap(ctx)
	placed := 0
	remaining := maxWidth
	for _, child := range r.children {
		if child == nil || isOverlayWidget(child) {
			continue
		}
		if placed > 0 {
			size.W += gap
			if remaining > 0 {
				remaining = max(0, remaining-gap)
			}
		}
		childSize := measureWithin(ctx, child, remaining)
		size.W += childSize.W
		size.H = max(size.H, childSize.H)
		if remaining > 0 {
			remaining = max(0, remaining-childSize.W)
		}
		placed++
	}
	if maxWidth > 0 {
		size.W = min(size.W, maxWidth)
	}
	return size
}

func (r *RowWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	x := bounds.X
	gap := r.gap(ctx)
	placed := 0
	for i, child := range r.children {
		if child == nil {
			continue
		}
		if isOverlayWidget(child) {
			child.layout(ctx, ctx.viewport, childPath(path, i))
			continue
		}
		if placed > 0 {
			x += gap
		}
		remaining := max(0, bounds.X+bounds.W-x)
		size := measureWithin(ctx, child, remaining)
		width := size.W
		if bounds.W > 0 {
			width = min(width, remaining)
		}
		child.layout(ctx, Rect{X: x, Y: bounds.Y, W: width, H: size.H}, childPath(path, i))
		x += width
		placed++
	}
}

// ColumnWidget lays out children from top to bottom.
type ColumnWidget struct {
	children []Widget
	spacing  int
}

// Column creates a vertical container.
func Column(children ...Widget) *ColumnWidget {
	return &ColumnWidget{children: children, spacing: -1}
}

// Layout replaces the column's children. This mirrors giu's builder style.
func (c *ColumnWidget) Layout(children ...Widget) *ColumnWidget {
	c.children = children
	return c
}

// Spacing overrides the theme spacing for this column.
func (c *ColumnWidget) Spacing(spacing int) *ColumnWidget {
	c.spacing = spacing
	return c
}

func (c *ColumnWidget) gap(ctx *layoutContext) int {
	if c.spacing >= 0 {
		return c.spacing
	}
	return ctx.ui.theme.Spacing
}

func (c *ColumnWidget) measure(ctx *layoutContext) Size {
	return c.measureWithin(ctx, 0)
}

func (c *ColumnWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	var size Size
	gap := c.gap(ctx)
	placed := 0
	for _, child := range c.children {
		if child == nil || isOverlayWidget(child) {
			continue
		}
		childSize := measureWithin(ctx, child, maxWidth)
		if placed > 0 {
			size.H += gap
		}
		size.H += childSize.H
		size.W = max(size.W, childSize.W)
		placed++
	}
	if maxWidth > 0 {
		size.W = min(size.W, maxWidth)
	}
	return size
}

func (c *ColumnWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	y := bounds.Y
	gap := c.gap(ctx)
	placed := 0
	for i, child := range c.children {
		if child == nil {
			continue
		}
		if isOverlayWidget(child) {
			child.layout(ctx, ctx.viewport, childPath(path, i))
			continue
		}
		if placed > 0 {
			y += gap
		}
		size := measureWithin(ctx, child, bounds.W)
		width := size.W
		if bounds.W > 0 {
			width = min(width, bounds.W)
		}
		child.layout(ctx, Rect{X: bounds.X, Y: y, W: width, H: size.H}, childPath(path, i))
		y += size.H
		placed++
	}
}

// SingleWindowWidget fills the logical screen and vertically lays out content.
type SingleWindowWidget struct {
	children       []Widget
	clearBG        bool
	capturePointer bool
}

// SingleWindow creates a borderless root window that fills the screen.
func SingleWindow() *SingleWindowWidget {
	return &SingleWindowWidget{clearBG: true}
}

// Layout sets the widgets inside the root window.
func (w *SingleWindowWidget) Layout(children ...Widget) *SingleWindowWidget {
	w.children = children
	return w
}

// Transparent keeps the root from painting WindowBG, useful for HUD overlays.
func (w *SingleWindowWidget) Transparent(transparent bool) *SingleWindowWidget {
	w.clearBG = !transparent
	return w
}

// CapturePointer makes the root consume pointer input even over empty space.
// This is useful for full-screen menus; HUD overlays usually leave it false.
func (w *SingleWindowWidget) CapturePointer(capture bool) *SingleWindowWidget {
	w.capturePointer = capture
	return w
}

func (w *SingleWindowWidget) measure(_ *layoutContext) Size { return Size{} }

func (w *SingleWindowWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	if w.clearBG {
		ctx.ui.append(Command{Kind: CommandFillRect, Rect: bounds, Color: ctx.ui.theme.WindowBG})
	}
	if w.capturePointer {
		ctx.ui.register(interaction{id: path + "/window", rect: bounds, enabled: true, capture: true})
	}

	padding := ctx.ui.theme.Padding
	content := bounds.Inset(padding)

	normal := make([]Widget, 0, len(w.children))
	normalIndices := make([]int, 0, len(w.children))
	overlays := make([]Widget, 0, len(w.children))
	overlayIndices := make([]int, 0, len(w.children))
	for i, child := range w.children {
		if child == nil {
			continue
		}
		if _, ok := child.(overlayWidget); ok {
			overlays = append(overlays, child)
			overlayIndices = append(overlayIndices, i)
		} else {
			normal = append(normal, child)
			normalIndices = append(normalIndices, i)
		}
	}

	// Preserve original child paths even though overlays are rendered last.
	ctx.ui.pushHitClip(bounds)
	y := content.Y
	placed := 0
	for i, child := range normal {
		if placed > 0 {
			y += ctx.ui.theme.Spacing
		}
		size := measureWithin(ctx, child, content.W)
		child.layout(ctx, Rect{X: content.X, Y: y, W: min(size.W, content.W), H: size.H}, childPath(path, normalIndices[i]))
		y += size.H
		placed++
	}
	ctx.ui.popHitClip()
	for i, child := range overlays {
		child.layout(ctx, bounds, childPath(path, overlayIndices[i]))
	}
}

// SpacerWidget inserts fixed empty vertical space.
type SpacerWidget struct{ height int }

// Spacer inserts fixed empty vertical space.
func Spacer(height int) *SpacerWidget                             { return &SpacerWidget{height: max(0, height)} }
func (s *SpacerWidget) measure(_ *layoutContext) Size             { return Size{H: s.height} }
func (s *SpacerWidget) layout(_ *layoutContext, _ Rect, _ string) {}

// HSpacerWidget inserts fixed horizontal space in a Row.
type HSpacerWidget struct{ width int }

// HSpacer inserts fixed empty horizontal space.
func HSpacer(width int) *HSpacerWidget                             { return &HSpacerWidget{width: max(0, width)} }
func (s *HSpacerWidget) measure(_ *layoutContext) Size             { return Size{W: s.width} }
func (s *HSpacerWidget) layout(_ *layoutContext, _ Rect, _ string) {}

// SeparatorWidget draws a horizontal separator.
type SeparatorWidget struct{ width int }

// Separator creates a horizontal line. A non-positive width uses 120 pixels.
func Separator(width int) *SeparatorWidget { return &SeparatorWidget{width: width} }
func (s *SeparatorWidget) measure(_ *layoutContext) Size {
	width := s.width
	if width <= 0 {
		width = 120
	}
	return Size{W: width, H: 1}
}
func (s *SeparatorWidget) layout(ctx *layoutContext, bounds Rect, _ string) {
	ctx.ui.append(Command{Kind: CommandFillRect, Rect: bounds, Color: ctx.ui.theme.Separator})
}
