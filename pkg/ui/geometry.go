package ui

// Point is an integer point in logical screen coordinates.
type Point struct {
	X int
	Y int
}

// Size is an integer width and height in logical screen coordinates.
type Size struct {
	W int
	H int
}

// Rect is a half-open rectangle: [X, X+W) by [Y, Y+H).
type Rect struct {
	X int
	Y int
	W int
	H int
}

// Contains reports whether p is inside r.
func (r Rect) Contains(p Point) bool {
	return r.W > 0 && r.H > 0 && p.X >= r.X && p.Y >= r.Y && p.X < r.X+r.W && p.Y < r.Y+r.H
}

// Inset returns r reduced by the supplied amount on every side.
func (r Rect) Inset(amount int) Rect {
	return r.InsetXY(amount, amount)
}

// InsetXY reduces the horizontal and vertical axes independently.
func (r Rect) InsetXY(horizontal, vertical int) Rect {
	return Rect{
		X: r.X + horizontal,
		Y: r.Y + vertical,
		W: max(0, r.W-horizontal*2),
		H: max(0, r.H-vertical*2),
	}
}

// Intersect returns the overlap between r and other.
func (r Rect) Intersect(other Rect) Rect {
	x1 := max(r.X, other.X)
	y1 := max(r.Y, other.Y)
	x2 := min(r.X+r.W, other.X+other.W)
	y2 := min(r.Y+r.H, other.Y+other.H)
	if x2 <= x1 || y2 <= y1 {
		return Rect{}
	}
	return Rect{X: x1, Y: y1, W: x2 - x1, H: y2 - y1}
}
