package ui

// PaddingWidget adds equal padding around one child.
type PaddingWidget struct {
	amount int
	child  Widget
}

// Padding wraps child with equal padding on every side.
func Padding(amount int, child Widget) *PaddingWidget {
	return &PaddingWidget{amount: max(0, amount), child: child}
}

func (p *PaddingWidget) measure(ctx *layoutContext) Size {
	return p.measureWithin(ctx, 0)
}

func (p *PaddingWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	if p.child == nil {
		return Size{W: p.amount * 2, H: p.amount * 2}
	}
	childWidth := 0
	if maxWidth > 0 {
		childWidth = max(0, maxWidth-p.amount*2)
	}
	size := measureWithin(ctx, p.child, childWidth)
	result := Size{W: size.W + p.amount*2, H: size.H + p.amount*2}
	if maxWidth > 0 {
		result.W = min(result.W, maxWidth)
	}
	return result
}

func (p *PaddingWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	if p.child == nil {
		return
	}
	p.child.layout(ctx, bounds.Inset(p.amount), childPath(path, 0))
}

// SizedWidget forces a child to receive a fixed size.
type SizedWidget struct {
	width  int
	height int
	child  Widget
}

// Sized forces child to receive width and height when those values are positive.
func Sized(width, height int, child Widget) *SizedWidget {
	return &SizedWidget{width: width, height: height, child: child}
}

func (s *SizedWidget) measure(ctx *layoutContext) Size {
	return s.measureWithin(ctx, 0)
}

func (s *SizedWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	childWidth := maxWidth
	if s.width > 0 {
		childWidth = s.width
		if maxWidth > 0 {
			childWidth = min(childWidth, maxWidth)
		}
	}
	var size Size
	if s.child != nil {
		size = measureWithin(ctx, s.child, childWidth)
	}
	if s.width > 0 {
		size.W = s.width
	}
	if maxWidth > 0 {
		size.W = min(size.W, maxWidth)
	}
	if s.height > 0 {
		size.H = s.height
	}
	return size
}

func (s *SizedWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	if s.child == nil {
		return
	}
	size := s.measureWithin(ctx, bounds.W)
	s.child.layout(ctx, Rect{X: bounds.X, Y: bounds.Y, W: min(size.W, bounds.W), H: size.H}, childPath(path, 0))
}

// PlaceWidget positions a child relative to its incoming bounds.
type PlaceWidget struct {
	x, y  int
	child Widget
}

// Place positions child at an offset. It is primarily useful inside Overlay.
func Place(x, y int, child Widget) *PlaceWidget {
	return &PlaceWidget{x: x, y: y, child: child}
}

func (p *PlaceWidget) measure(ctx *layoutContext) Size {
	return p.measureWithin(ctx, 0)
}

func (p *PlaceWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	if p.child == nil {
		return Size{}
	}
	childWidth := 0
	if maxWidth > 0 {
		childWidth = max(0, maxWidth-max(0, p.x))
	}
	size := measureWithin(ctx, p.child, childWidth)
	result := Size{W: max(0, p.x) + size.W, H: max(0, p.y) + size.H}
	if maxWidth > 0 {
		result.W = min(result.W, maxWidth)
	}
	return result
}

func (p *PlaceWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	if p.child == nil {
		return
	}
	size := p.child.measure(ctx)
	p.child.layout(ctx, Rect{X: bounds.X + p.x, Y: bounds.Y + p.y, W: size.W, H: size.H}, childPath(path, 0))
}

// OverlayWidget places every child at the same origin. Later children render
// above earlier children and therefore receive pointer input first.
type OverlayWidget struct {
	children []Widget
}

// Overlay stacks children in drawing order. The last child is topmost.
func Overlay(children ...Widget) *OverlayWidget {
	return &OverlayWidget{children: children}
}

func (o *OverlayWidget) measure(ctx *layoutContext) Size {
	return o.measureWithin(ctx, 0)
}

func (o *OverlayWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	var size Size
	for _, child := range o.children {
		if child == nil || isOverlayWidget(child) {
			continue
		}
		childSize := measureWithin(ctx, child, maxWidth)
		size.W = max(size.W, childSize.W)
		size.H = max(size.H, childSize.H)
	}
	if maxWidth > 0 {
		size.W = min(size.W, maxWidth)
	}
	return size
}

func (o *OverlayWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	for i, child := range o.children {
		if child == nil {
			continue
		}
		if isOverlayWidget(child) {
			child.layout(ctx, ctx.viewport, childPath(path, i))
			continue
		}
		size := measureWithin(ctx, child, bounds.W)
		child.layout(ctx, Rect{X: bounds.X, Y: bounds.Y, W: min(size.W, bounds.W), H: size.H}, childPath(path, i))
	}
}

// GridWidget lays out equally sized inventory/menu cells.
type GridWidget struct {
	columns  int
	children []Widget
	spacing  int
}

// Grid creates a fixed-column grid.
func Grid(columns int, children ...Widget) *GridWidget {
	return &GridWidget{columns: max(1, columns), children: children, spacing: -1}
}

// Spacing overrides the theme spacing.
func (g *GridWidget) Spacing(spacing int) *GridWidget {
	g.spacing = spacing
	return g
}

func (g *GridWidget) gap(ctx *layoutContext) int {
	if g.spacing >= 0 {
		return g.spacing
	}
	return ctx.ui.theme.Spacing
}

func (g *GridWidget) cellSize(ctx *layoutContext, maxWidth int) Size {
	var cell Size
	cellWidth := 0
	if maxWidth > 0 {
		gap := g.gap(ctx)
		cellWidth = max(0, (maxWidth-max(0, g.columns-1)*gap)/g.columns)
	}
	for _, child := range g.children {
		if child == nil || isOverlayWidget(child) {
			continue
		}
		size := measureWithin(ctx, child, cellWidth)
		cell.W = max(cell.W, size.W)
		cell.H = max(cell.H, size.H)
	}
	if cellWidth > 0 {
		cell.W = cellWidth
	}
	return cell
}

func (g *GridWidget) measure(ctx *layoutContext) Size {
	return g.measureWithin(ctx, 0)
}

func (g *GridWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	cell := g.cellSize(ctx, maxWidth)
	count := 0
	for _, child := range g.children {
		if child != nil && !isOverlayWidget(child) {
			count++
		}
	}
	if count == 0 {
		return Size{}
	}
	columns := min(g.columns, count)
	rows := (count + g.columns - 1) / g.columns
	gap := g.gap(ctx)
	result := Size{
		W: columns*cell.W + max(0, columns-1)*gap,
		H: rows*cell.H + max(0, rows-1)*gap,
	}
	if maxWidth > 0 {
		result.W = min(result.W, maxWidth)
	}
	return result
}

func (g *GridWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	cell := g.cellSize(ctx, bounds.W)
	gap := g.gap(ctx)
	placed := 0
	for i, child := range g.children {
		if child == nil {
			continue
		}
		if isOverlayWidget(child) {
			child.layout(ctx, ctx.viewport, childPath(path, i))
			continue
		}
		column := placed % g.columns
		row := placed / g.columns
		rect := Rect{
			X: bounds.X + column*(cell.W+gap),
			Y: bounds.Y + row*(cell.H+gap),
			W: cell.W,
			H: cell.H,
		}
		child.layout(ctx, rect, childPath(path, i))
		placed++
	}
}
