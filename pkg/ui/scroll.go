package ui

// ScrollAreaWidget clips one child to a fixed-height viewport and edits a
// caller-owned vertical pixel offset.
type ScrollAreaWidget struct {
	height   int
	offset   *int
	child    Widget
	width    int
	explicit string
}

// ScrollArea creates a vertically scrollable region.
func ScrollArea(height int, offset *int, child Widget) *ScrollAreaWidget {
	return &ScrollAreaWidget{height: max(0, height), offset: offset, child: child}
}
func (s *ScrollAreaWidget) ID(id string) *ScrollAreaWidget    { s.explicit = id; return s }
func (s *ScrollAreaWidget) Width(width int) *ScrollAreaWidget { s.width = width; return s }
func (s *ScrollAreaWidget) measure(ctx *layoutContext) Size {
	return s.measureWithin(ctx, 0)
}
func (s *ScrollAreaWidget) measureWithin(ctx *layoutContext, maxWidth int) Size {
	width := s.width
	if width <= 0 {
		if maxWidth > 0 {
			width = maxWidth
		} else if s.child != nil {
			width = s.child.measure(ctx).W
		}
	}
	if maxWidth > 0 {
		width = min(width, maxWidth)
	}
	return Size{W: width, H: s.height}
}
func (s *ScrollAreaWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	if s.child == nil {
		return
	}
	u := ctx.ui
	id := explicitPath(path, s.explicit)
	contentSize := measureWithin(ctx, s.child, bounds.W)
	maxOffset := max(0, contentSize.H-bounds.H)
	current := 0
	if s.offset != nil {
		*s.offset = clampInt(*s.offset, 0, maxOffset)
		current = *s.offset
	}

	u.append(Command{Kind: CommandFillRect, Rect: bounds, Color: u.theme.PanelBG})
	// Register the scroll surface before its children so child controls stay
	// topmost. onUpdate still observes the cursor anywhere inside this region.
	u.register(interaction{
		id: id, rect: bounds, enabled: s.offset != nil, capture: true,
		onUpdate: func(input InputState, inside, _ bool) {
			if !inside || s.offset == nil || input.ScrollY == 0 {
				return
			}
			*s.offset = clampInt(*s.offset-int(input.ScrollY*24), 0, maxOffset)
		},
	})
	u.append(Command{Kind: CommandPushClip, Rect: bounds})
	u.pushHitClip(bounds)
	s.child.layout(ctx, Rect{X: bounds.X, Y: bounds.Y - current, W: bounds.W, H: contentSize.H}, childPath(path, 0))
	u.popHitClip()
	u.append(Command{Kind: CommandPopClip})
	u.append(Command{Kind: CommandStrokeRect, Rect: bounds, Color: u.theme.Border})

	if maxOffset > 0 {
		track := Rect{X: bounds.X + bounds.W - 5, Y: bounds.Y + 1, W: 4, H: max(1, bounds.H-2)}
		thumbHeight := max(12, int(float64(track.H)*float64(bounds.H)/float64(contentSize.H)))
		thumbTravel := max(0, track.H-thumbHeight)
		thumbY := track.Y
		if maxOffset > 0 {
			thumbY += int(float64(thumbTravel) * float64(current) / float64(maxOffset))
		}
		u.append(Command{Kind: CommandFillRect, Rect: track, Color: u.theme.ProgressBG})
		u.append(Command{Kind: CommandFillRect, Rect: Rect{X: track.X, Y: thumbY, W: track.W, H: thumbHeight}, Color: u.theme.Accent})
	}
}
