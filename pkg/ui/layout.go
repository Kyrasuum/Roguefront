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
	return p.measureConstrained(ctx, Constraints{})
}

func (p *PaddingWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	return p.measureConstrained(ctx, Constraints{MaxWidth: maxWidth})
}

func (p *PaddingWidget) measureConstrained(ctx *layoutContext, constraints Constraints) Size {
	if p.child == nil {
		return Size{W: p.amount * 2, H: p.amount * 2}
	}
	childConstraints := Constraints{}
	if constraints.MaxWidth > 0 {
		childConstraints.MaxWidth = max(0, constraints.MaxWidth-p.amount*2)
	}
	if constraints.MaxHeight > 0 {
		childConstraints.MaxHeight = max(0, constraints.MaxHeight-p.amount*2)
	}
	size := measureConstrained(ctx, p.child, childConstraints)
	return Size{W: size.W + p.amount*2, H: size.H + p.amount*2}
}

func (p *PaddingWidget) fillsWidth() bool  { return fillsWidth(p.child) }
func (p *PaddingWidget) fillsHeight() bool { return fillsHeight(p.child) }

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
	return s.measureConstrained(ctx, Constraints{})
}

func (s *SizedWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	return s.measureConstrained(ctx, Constraints{MaxWidth: maxWidth})
}

func (s *SizedWidget) measureConstrained(ctx *layoutContext, constraints Constraints) Size {
	childConstraints := constraints
	if s.width > 0 {
		childConstraints.MaxWidth = s.width
	}
	if s.height > 0 {
		childConstraints.MaxHeight = s.height
	}
	var size Size
	if s.child != nil {
		size = measureConstrained(ctx, s.child, childConstraints)
	}
	if s.width > 0 {
		size.W = s.width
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
	size := s.measureConstrained(ctx, Constraints{MaxWidth: bounds.W, MaxHeight: bounds.H})
	if s.width <= 0 && fillsWidth(s.child) {
		size.W = max(size.W, bounds.W)
	}
	if s.height <= 0 && fillsHeight(s.child) {
		size.H = max(size.H, bounds.H)
	}
	s.child.layout(ctx, Rect{X: bounds.X, Y: bounds.Y, W: size.W, H: size.H}, childPath(path, 0))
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
	return p.measureConstrained(ctx, Constraints{})
}

func (p *PlaceWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	return p.measureConstrained(ctx, Constraints{MaxWidth: maxWidth})
}

func (p *PlaceWidget) measureConstrained(ctx *layoutContext, constraints Constraints) Size {
	if p.child == nil {
		return Size{}
	}
	childConstraints := Constraints{}
	if constraints.MaxWidth > 0 {
		childConstraints.MaxWidth = max(0, constraints.MaxWidth-max(0, p.x))
	}
	if constraints.MaxHeight > 0 {
		childConstraints.MaxHeight = max(0, constraints.MaxHeight-max(0, p.y))
	}
	size := measureConstrained(ctx, p.child, childConstraints)
	return Size{W: max(0, p.x) + size.W, H: max(0, p.y) + size.H}
}

func (p *PlaceWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	if p.child == nil {
		return
	}
	size := measureConstrained(ctx, p.child, Constraints{MaxWidth: max(0, bounds.W-p.x), MaxHeight: max(0, bounds.H-p.y)})
	p.child.layout(ctx, Rect{X: bounds.X + p.x, Y: bounds.Y + p.y, W: size.W, H: size.H}, childPath(path, 0))
}

// OverlayWidget places every child at the same origin. Later children render
// above earlier children and therefore receive pointer input first.
type OverlayWidget struct {
	children   []Widget
	fillWidth  bool
	fillHeight bool
}

// Overlay stacks children in drawing order. The last child is topmost. It fills
// both axes by default so it can be used for full-screen HUD composition.
func Overlay(children ...Widget) *OverlayWidget {
	return &OverlayWidget{children: children, fillWidth: true, fillHeight: true}
}

// FillWidth controls horizontal expansion.
func (o *OverlayWidget) FillWidth(enabled ...bool) *OverlayWidget {
	o.fillWidth = boolOption(true, enabled)
	return o
}

// FillHeight controls vertical expansion.
func (o *OverlayWidget) FillHeight(enabled ...bool) *OverlayWidget {
	o.fillHeight = boolOption(true, enabled)
	return o
}

// Fit uses only the overlay's measured child bounds.
func (o *OverlayWidget) Fit() *OverlayWidget {
	o.fillWidth = false
	o.fillHeight = false
	return o
}

func (o *OverlayWidget) fillsWidth() bool  { return o.fillWidth }
func (o *OverlayWidget) fillsHeight() bool { return o.fillHeight }

func (o *OverlayWidget) measure(ctx *layoutContext) Size {
	return o.measureConstrained(ctx, Constraints{})
}

func (o *OverlayWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	return o.measureConstrained(ctx, Constraints{MaxWidth: maxWidth})
}

func (o *OverlayWidget) measureConstrained(ctx *layoutContext, constraints Constraints) Size {
	var size Size
	for _, child := range o.children {
		if child == nil || isOverlayWidget(child) {
			continue
		}
		childSize := measureConstrained(ctx, child, constraints)
		size.W = max(size.W, childSize.W)
		size.H = max(size.H, childSize.H)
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
		size := measureConstrained(ctx, child, Constraints{MaxWidth: bounds.W, MaxHeight: bounds.H})
		if fillsWidth(child) {
			size.W = max(size.W, bounds.W)
		}
		if fillsHeight(child) {
			size.H = max(size.H, bounds.H)
		}
		child.layout(ctx, Rect{X: bounds.X, Y: bounds.Y, W: size.W, H: size.H}, childPath(path, i))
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
	g.spacing = max(0, spacing)
	return g
}

func (g *GridWidget) gap(ctx *layoutContext) int {
	if g.spacing >= 0 {
		return g.spacing
	}
	return ctx.ui.theme.Spacing
}

func (g *GridWidget) cellSize(ctx *layoutContext, constraints Constraints) Size {
	var cell Size
	cellWidth := 0
	if constraints.MaxWidth > 0 {
		gap := g.gap(ctx)
		cellWidth = max(0, (constraints.MaxWidth-max(0, g.columns-1)*gap)/g.columns)
	}
	for _, child := range g.children {
		if child == nil || isOverlayWidget(child) {
			continue
		}
		size := measureConstrained(ctx, child, Constraints{MaxWidth: cellWidth, MaxHeight: constraints.MaxHeight})
		cell.W = max(cell.W, size.W)
		cell.H = max(cell.H, size.H)
	}
	if cellWidth > 0 {
		cell.W = cellWidth
	}
	return cell
}

func (g *GridWidget) measure(ctx *layoutContext) Size {
	return g.measureConstrained(ctx, Constraints{})
}

func (g *GridWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	return g.measureConstrained(ctx, Constraints{MaxWidth: maxWidth})
}

func (g *GridWidget) measureConstrained(ctx *layoutContext, constraints Constraints) Size {
	cell := g.cellSize(ctx, constraints)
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
	return Size{
		W: columns*cell.W + max(0, columns-1)*gap,
		H: rows*cell.H + max(0, rows-1)*gap,
	}
}

func (g *GridWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	cell := g.cellSize(ctx, Constraints{MaxWidth: bounds.W, MaxHeight: bounds.H})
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
