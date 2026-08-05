package ui

// flowItem retains the original child index so automatic overlay separation and
// wrapping do not destabilize path-based widget IDs.
type flowItem struct {
	widget Widget
	index  int
	size   Size
}

type rowLine struct {
	items  []flowItem
	width  int
	height int
}

type columnBand struct {
	items  []flowItem
	width  int
	height int
}

// RowWidget lays out children from left to right and wraps onto additional
// lines when a finite width is supplied.
type RowWidget struct {
	children   []Widget
	indices    []int
	spacing    int
	wrap       bool
	fillWidth  bool
	fillHeight bool
}

// Row creates a horizontal container. Rows wrap and request the full available
// width by default.
func Row(children ...Widget) *RowWidget {
	return &RowWidget{children: children, spacing: -1, wrap: true, fillWidth: true}
}

// Layout replaces the row's children.
func (r *RowWidget) Layout(children ...Widget) *RowWidget {
	r.children = children
	r.indices = nil
	return r
}

// Spacing overrides the theme spacing for this row. The same spacing is used
// between items and between wrapped lines.
func (r *RowWidget) Spacing(spacing int) *RowWidget {
	r.spacing = max(0, spacing)
	return r
}

// Wrap controls automatic line wrapping. Calling Wrap() enables it; Wrap(false)
// or NoWrap() preserves one horizontal line and allows horizontal overflow.
func (r *RowWidget) Wrap(enabled ...bool) *RowWidget {
	r.wrap = boolOption(true, enabled)
	return r
}

// NoWrap keeps every child on one horizontal line.
func (r *RowWidget) NoWrap() *RowWidget {
	r.wrap = false
	return r
}

// FillWidth controls whether a parent should give the row remaining horizontal
// space. It is enabled by default.
func (r *RowWidget) FillWidth(enabled ...bool) *RowWidget {
	r.fillWidth = boolOption(true, enabled)
	return r
}

// FillHeight controls whether a parent should give the row remaining vertical
// space. It is disabled by default.
func (r *RowWidget) FillHeight(enabled ...bool) *RowWidget {
	r.fillHeight = boolOption(true, enabled)
	return r
}

// FitWidth makes the row use only its measured content width.
func (r *RowWidget) FitWidth() *RowWidget {
	r.fillWidth = false
	return r
}

// FitHeight makes the row use only its measured content height.
func (r *RowWidget) FitHeight() *RowWidget {
	r.fillHeight = false
	return r
}

func (r *RowWidget) fillsWidth() bool  { return r.fillWidth }
func (r *RowWidget) fillsHeight() bool { return r.fillHeight }

func (r *RowWidget) gap(ctx *layoutContext) int {
	if r.spacing >= 0 {
		return r.spacing
	}
	return ctx.ui.theme.Spacing
}

func (r *RowWidget) sourceIndex(index int) int {
	if index >= 0 && index < len(r.indices) {
		return r.indices[index]
	}
	return index
}

func (r *RowWidget) buildLines(ctx *layoutContext, constraints Constraints) []rowLine {
	gap := r.gap(ctx)
	lines := make([]rowLine, 0, 1)
	line := rowLine{}

	flush := func() {
		if len(line.items) == 0 {
			return
		}
		lines = append(lines, line)
		line = rowLine{}
	}

	for i, child := range r.children {
		if child == nil || isOverlayWidget(child) {
			continue
		}
		size := measureConstrained(ctx, child, Constraints{
			MaxWidth:  constraints.MaxWidth,
			MaxHeight: constraints.MaxHeight,
		})
		if constraints.MaxWidth > 0 {
			size.W = min(size.W, constraints.MaxWidth)
		}

		needed := size.W
		if len(line.items) > 0 {
			needed += gap
		}
		if r.wrap && constraints.MaxWidth > 0 && len(line.items) > 0 && line.width+needed > constraints.MaxWidth {
			flush()
			needed = size.W
		}

		if len(line.items) > 0 {
			line.width += gap
		}
		line.items = append(line.items, flowItem{widget: child, index: r.sourceIndex(i), size: size})
		line.width += size.W
		line.height = max(line.height, size.H)
	}
	flush()
	return lines
}

func rowLinesSize(lines []rowLine, gap int) Size {
	var size Size
	for i, line := range lines {
		if i > 0 {
			size.H += gap
		}
		size.W = max(size.W, line.width)
		size.H += line.height
	}
	return size
}

func (r *RowWidget) measure(ctx *layoutContext) Size {
	return r.measureConstrained(ctx, Constraints{})
}

func (r *RowWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	return r.measureConstrained(ctx, Constraints{MaxWidth: maxWidth})
}

func (r *RowWidget) measureConstrained(ctx *layoutContext, constraints Constraints) Size {
	return rowLinesSize(r.buildLines(ctx, constraints), r.gap(ctx))
}

func (r *RowWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	constraints := Constraints{MaxHeight: bounds.H}
	if r.wrap {
		constraints.MaxWidth = bounds.W
	}
	lines := r.buildLines(ctx, constraints)
	gap := r.gap(ctx)
	total := rowLinesSize(lines, gap)

	lineExtra := max(0, bounds.H-total.H)
	lineShare := 0
	lineRemainder := 0
	if r.fillHeight && len(lines) > 0 {
		lineShare = lineExtra / len(lines)
		lineRemainder = lineExtra % len(lines)
	}

	y := bounds.Y
	for lineIndex, line := range lines {
		lineHeight := line.height + lineShare
		if lineIndex < lineRemainder {
			lineHeight++
		}

		growers := 0
		for _, item := range line.items {
			if fillsWidth(item.widget) {
				growers++
			}
		}
		extra := max(0, bounds.W-line.width)
		share := 0
		remainder := 0
		if growers > 0 {
			share = extra / growers
			remainder = extra % growers
		}

		x := bounds.X
		grown := 0
		for itemIndex, item := range line.items {
			if itemIndex > 0 {
				x += gap
			}
			width := item.size.W
			if fillsWidth(item.widget) && growers > 0 {
				width += share
				if grown < remainder {
					width++
				}
				grown++
			}
			height := item.size.H
			if fillsHeight(item.widget) {
				height = max(height, lineHeight)
			}
			item.widget.layout(ctx, Rect{X: x, Y: y, W: width, H: height}, childPath(path, item.index))
			x += width
		}
		y += lineHeight + gap
	}

	for i, child := range r.children {
		if child != nil && isOverlayWidget(child) {
			child.layout(ctx, ctx.viewport, childPath(path, r.sourceIndex(i)))
		}
	}
}

// ColumnWidget lays out children from top to bottom and, when given a finite
// height, can wrap overflowing children into additional columns.
type ColumnWidget struct {
	children   []Widget
	indices    []int
	spacing    int
	wrap       bool
	fillWidth  bool
	fillHeight bool
}

// Column creates a vertical container. Columns request the full available
// width and height and wrap against finite heights by default.
func Column(children ...Widget) *ColumnWidget {
	return &ColumnWidget{children: children, spacing: -1, wrap: true, fillWidth: true, fillHeight: true}
}

// Layout replaces the column's children. This mirrors giu's builder style.
func (c *ColumnWidget) Layout(children ...Widget) *ColumnWidget {
	c.children = children
	c.indices = nil
	return c
}

// Spacing overrides the theme spacing for this column. The same spacing is
// used between children and between wrapped columns.
func (c *ColumnWidget) Spacing(spacing int) *ColumnWidget {
	c.spacing = max(0, spacing)
	return c
}

// Wrap controls vertical wrapping. Calling Wrap() enables it; Wrap(false) or
// NoWrap() keeps one column and permits vertical overflow for scrolling.
func (c *ColumnWidget) Wrap(enabled ...bool) *ColumnWidget {
	c.wrap = boolOption(true, enabled)
	return c
}

// NoWrap keeps every child in one vertical column.
func (c *ColumnWidget) NoWrap() *ColumnWidget {
	c.wrap = false
	return c
}

// FillHeight controls whether a parent should give the column remaining
// vertical space. It is enabled by default.
func (c *ColumnWidget) FillHeight(enabled ...bool) *ColumnWidget {
	c.fillHeight = boolOption(true, enabled)
	return c
}

// FillWidth controls whether a parent should give the column remaining
// horizontal space. It is enabled by default.
func (c *ColumnWidget) FillWidth(enabled ...bool) *ColumnWidget {
	c.fillWidth = boolOption(true, enabled)
	return c
}

// FitHeight makes the column use only its measured content height.
func (c *ColumnWidget) FitHeight() *ColumnWidget {
	c.fillHeight = false
	return c
}

// FitWidth makes the column use only its measured content width.
func (c *ColumnWidget) FitWidth() *ColumnWidget {
	c.fillWidth = false
	return c
}

func (c *ColumnWidget) fillsWidth() bool  { return c.fillWidth }
func (c *ColumnWidget) fillsHeight() bool { return c.fillHeight }

func (c *ColumnWidget) gap(ctx *layoutContext) int {
	if c.spacing >= 0 {
		return c.spacing
	}
	return ctx.ui.theme.Spacing
}

func (c *ColumnWidget) sourceIndex(index int) int {
	if index >= 0 && index < len(c.indices) {
		return c.indices[index]
	}
	return index
}

func (c *ColumnWidget) buildColumns(ctx *layoutContext, constraints Constraints) []columnBand {
	gap := c.gap(ctx)
	columns := make([]columnBand, 0, 1)
	column := columnBand{}

	flush := func() {
		if len(column.items) == 0 {
			return
		}
		columns = append(columns, column)
		column = columnBand{}
	}

	for i, child := range c.children {
		if child == nil || isOverlayWidget(child) {
			continue
		}
		size := measureConstrained(ctx, child, constraints)
		needed := size.H
		if len(column.items) > 0 {
			needed += gap
		}
		if c.wrap && constraints.MaxHeight > 0 && len(column.items) > 0 && column.height+needed > constraints.MaxHeight {
			flush()
			needed = size.H
		}

		if len(column.items) > 0 {
			column.height += gap
		}
		column.items = append(column.items, flowItem{widget: child, index: c.sourceIndex(i), size: size})
		column.height += size.H
		column.width = max(column.width, size.W)
	}
	flush()
	return columns
}

func columnBandsSize(columns []columnBand, gap int) Size {
	var size Size
	for i, column := range columns {
		if i > 0 {
			size.W += gap
		}
		size.W += column.width
		size.H = max(size.H, column.height)
	}
	return size
}

func (c *ColumnWidget) measure(ctx *layoutContext) Size {
	return c.measureConstrained(ctx, Constraints{})
}

func (c *ColumnWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	return c.measureConstrained(ctx, Constraints{MaxWidth: maxWidth})
}

func (c *ColumnWidget) measureConstrained(ctx *layoutContext, constraints Constraints) Size {
	return columnBandsSize(c.buildColumns(ctx, constraints), c.gap(ctx))
}

func (c *ColumnWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	constraints := Constraints{MaxWidth: bounds.W}
	if c.wrap {
		constraints.MaxHeight = bounds.H
	}
	columns := c.buildColumns(ctx, constraints)
	gap := c.gap(ctx)

	x := bounds.X
	for columnIndex, column := range columns {
		columnWidth := column.width
		if len(columns) == 1 {
			columnWidth = max(columnWidth, bounds.W)
		}

		growers := 0
		for _, item := range column.items {
			if fillsHeight(item.widget) {
				growers++
			}
		}
		extra := max(0, bounds.H-column.height)
		share := 0
		remainder := 0
		if growers > 0 {
			share = extra / growers
			remainder = extra % growers
		}

		y := bounds.Y
		grown := 0
		for itemIndex, item := range column.items {
			if itemIndex > 0 {
				y += gap
			}
			height := item.size.H
			if fillsHeight(item.widget) && growers > 0 {
				height += share
				if grown < remainder {
					height++
				}
				grown++
			}
			width := item.size.W
			if fillsWidth(item.widget) {
				width = max(width, columnWidth)
			}
			item.widget.layout(ctx, Rect{X: x, Y: y, W: width, H: height}, childPath(path, item.index))
			y += height
		}
		x += columnWidth
		if columnIndex+1 < len(columns) {
			x += gap
		}
	}

	for i, child := range c.children {
		if child != nil && isOverlayWidget(child) {
			child.layout(ctx, ctx.viewport, childPath(path, c.sourceIndex(i)))
		}
	}
}

// SingleWindowWidget fills the logical screen and vertically lays out content.
type SingleWindowWidget struct {
	children       []Widget
	clearBG        bool
	capturePointer bool
	scrollable     bool
	showScrollbars bool
	scrollOffset   *Point
}

// SingleWindow creates a borderless root window that fills the screen. Root
// content automatically scrolls when it is larger than the page.
func SingleWindow() *SingleWindowWidget {
	return &SingleWindowWidget{clearBG: true, scrollable: true, showScrollbars: true}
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

// Scrollable controls automatic root-page scrolling. Calling Scrollable()
// enables it. Scrollable(false) or NoScroll() restores clipped fixed-page
// behavior.
func (w *SingleWindowWidget) Scrollable(enabled ...bool) *SingleWindowWidget {
	w.scrollable = boolOption(true, enabled)
	return w
}

// NoScroll disables automatic root-page scrolling.
func (w *SingleWindowWidget) NoScroll() *SingleWindowWidget {
	w.scrollable = false
	return w
}

// Scrollbars controls whether automatic page scrollbars are visible. Scrolling
// can remain enabled while bars are hidden.
func (w *SingleWindowWidget) Scrollbars(visible ...bool) *SingleWindowWidget {
	w.showScrollbars = boolOption(true, visible)
	return w
}

// ScrollOffset supplies caller-owned page scroll state. When omitted, UI keeps
// persistent state keyed by the root widget path.
func (w *SingleWindowWidget) ScrollOffset(offset *Point) *SingleWindowWidget {
	w.scrollOffset = offset
	return w
}

func (w *SingleWindowWidget) measure(_ *layoutContext) Size { return Size{} }

func (w *SingleWindowWidget) splitChildren() (normal []Widget, indices []int, overlays []Widget, overlayIndices []int) {
	for i, child := range w.children {
		if child == nil {
			continue
		}
		if isOverlayWidget(child) {
			overlays = append(overlays, child)
			overlayIndices = append(overlayIndices, i)
			continue
		}
		normal = append(normal, child)
		indices = append(indices, i)
	}
	return
}

func (w *SingleWindowWidget) currentOffset(u *UI, id string) Point {
	if w.scrollOffset != nil {
		return *w.scrollOffset
	}
	if u.scrollOffsets == nil {
		u.scrollOffsets = make(map[string]Point)
	}
	return u.scrollOffsets[id]
}

func (w *SingleWindowWidget) setOffset(u *UI, id string, offset Point) {
	if w.scrollOffset != nil {
		*w.scrollOffset = offset
		return
	}
	if u.scrollOffsets == nil {
		u.scrollOffsets = make(map[string]Point)
	}
	u.scrollOffsets[id] = offset
}

func (w *SingleWindowWidget) measurePage(ctx *layoutContext, column *ColumnWidget, viewport Rect) Size {
	return column.measureConstrained(ctx, Constraints{MaxWidth: viewport.W})
}

func (w *SingleWindowWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	u := ctx.ui
	if w.clearBG {
		u.append(Command{Kind: CommandFillRect, Rect: bounds, Color: u.theme.WindowBG})
	}
	if w.capturePointer {
		u.register(interaction{id: path + "/window", rect: bounds, enabled: true, capture: true})
	}

	normal, indices, overlays, overlayIndices := w.splitChildren()
	page := &ColumnWidget{
		children:   normal,
		indices:    indices,
		spacing:    -1,
		wrap:       false,
		fillWidth:  true,
		fillHeight: true,
	}

	padding := u.theme.Padding
	baseViewport := bounds.Inset(padding)
	viewport := baseViewport
	barSize := max(6, u.theme.ScrollbarSize)

	contentSize := w.measurePage(ctx, page, viewport)
	needVertical := false
	needHorizontal := false
	if w.scrollable {
		// Width changes can cause rows and wrapped labels to become taller, so
		// resolve scrollbar presence until the viewport stabilizes.
		for range 3 {
			needVertical = contentSize.H > viewport.H
			needHorizontal = contentSize.W > viewport.W
			next := baseViewport
			if w.showScrollbars && needVertical {
				next.W = max(0, next.W-barSize)
			}
			if w.showScrollbars && needHorizontal {
				next.H = max(0, next.H-barSize)
			}
			if next == viewport {
				break
			}
			viewport = next
			contentSize = w.measurePage(ctx, page, viewport)
		}
	}

	maxOffset := Point{}
	if w.scrollable {
		maxOffset.X = max(0, contentSize.W-viewport.W)
		maxOffset.Y = max(0, contentSize.H-viewport.H)
	}
	id := path + "/page-scroll"
	current := w.currentOffset(u, id)
	current.X = clampInt(current.X, 0, maxOffset.X)
	current.Y = clampInt(current.Y, 0, maxOffset.Y)
	w.setOffset(u, id, current)

	setOffset := func(next Point) {
		next.X = clampInt(next.X, 0, maxOffset.X)
		next.Y = clampInt(next.Y, 0, maxOffset.Y)
		w.setOffset(u, id, next)
	}

	if w.scrollable && (maxOffset.X > 0 || maxOffset.Y > 0) {
		u.register(interaction{
			id: id, rect: viewport, enabled: true, capture: false,
			onUpdate: func(input InputState, inside, _ bool) {
				if !inside || input.ScrollY == 0 {
					return
				}
				next := w.currentOffset(u, id)
				if input.ShiftDown && maxOffset.X > 0 {
					next.X -= int(input.ScrollY * 24)
				} else {
					next.Y -= int(input.ScrollY * 24)
				}
				setOffset(next)
				u.pointerCaptured = true
			},
		})
	}

	layoutSize := Size{W: viewport.W, H: max(contentSize.H, viewport.H)}
	u.append(Command{Kind: CommandPushClip, Rect: viewport})
	u.pushHitClip(viewport)
	page.layout(ctx, Rect{
		X: viewport.X - current.X,
		Y: viewport.Y - current.Y,
		W: layoutSize.W,
		H: layoutSize.H,
	}, path+"/content")
	u.popHitClip()
	u.append(Command{Kind: CommandPopClip})

	if w.scrollable && w.showScrollbars {
		if maxOffset.Y > 0 {
			track := Rect{X: baseViewport.X + baseViewport.W - barSize, Y: viewport.Y, W: barSize, H: viewport.H}
			drawVerticalScrollbar(u, id+"/vertical", track, viewport.H, contentSize.H, current.Y, maxOffset.Y, func(value int) {
				next := w.currentOffset(u, id)
				next.Y = value
				setOffset(next)
			})
		}
		if maxOffset.X > 0 {
			track := Rect{X: viewport.X, Y: baseViewport.Y + baseViewport.H - barSize, W: viewport.W, H: barSize}
			drawHorizontalScrollbar(u, id+"/horizontal", track, viewport.W, contentSize.W, current.X, maxOffset.X, func(value int) {
				next := w.currentOffset(u, id)
				next.X = value
				setOffset(next)
			})
		}
	}

	for i, child := range overlays {
		child.layout(ctx, bounds, childPath(path, overlayIndices[i]))
	}
}

func drawVerticalScrollbar(u *UI, id string, track Rect, viewportSize, contentSize, current, maxOffset int, set func(int)) {
	if track.W <= 0 || track.H <= 0 || maxOffset <= 0 {
		return
	}
	u.append(Command{Kind: CommandFillRect, Rect: track, Color: u.theme.ProgressBG})
	thumbHeight := max(track.W, int(float64(track.H)*float64(viewportSize)/float64(max(1, contentSize))))
	thumbHeight = min(thumbHeight, track.H)
	travel := max(0, track.H-thumbHeight)
	thumbY := track.Y
	if travel > 0 {
		thumbY += int(float64(travel) * float64(current) / float64(maxOffset))
	}
	thumb := Rect{X: track.X, Y: thumbY, W: track.W, H: thumbHeight}
	u.append(Command{Kind: CommandFillRect, Rect: thumb, Color: u.theme.Accent})
	u.register(interaction{
		id: id, rect: track, enabled: true, capture: true,
		onDrag: func(cursor Point) {
			if travel <= 0 {
				set(0)
				return
			}
			position := clampInt(cursor.Y-track.Y-thumbHeight/2, 0, travel)
			set(int(float64(position) * float64(maxOffset) / float64(travel)))
		},
	})
}

func drawHorizontalScrollbar(u *UI, id string, track Rect, viewportSize, contentSize, current, maxOffset int, set func(int)) {
	if track.W <= 0 || track.H <= 0 || maxOffset <= 0 {
		return
	}
	u.append(Command{Kind: CommandFillRect, Rect: track, Color: u.theme.ProgressBG})
	thumbWidth := max(track.H, int(float64(track.W)*float64(viewportSize)/float64(max(1, contentSize))))
	thumbWidth = min(thumbWidth, track.W)
	travel := max(0, track.W-thumbWidth)
	thumbX := track.X
	if travel > 0 {
		thumbX += int(float64(travel) * float64(current) / float64(maxOffset))
	}
	thumb := Rect{X: thumbX, Y: track.Y, W: thumbWidth, H: track.H}
	u.append(Command{Kind: CommandFillRect, Rect: thumb, Color: u.theme.Accent})
	u.register(interaction{
		id: id, rect: track, enabled: true, capture: true,
		onDrag: func(cursor Point) {
			if travel <= 0 {
				set(0)
				return
			}
			position := clampInt(cursor.X-track.X-thumbWidth/2, 0, travel)
			set(int(float64(position) * float64(maxOffset) / float64(travel)))
		},
	})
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
