// Package terrain generates deterministic, square-tile island height maps.
package terrain

import "math"

const detailScale = 1.0 / 24.0

// Generate creates a centered size-by-size island. Water is 0 and land is 1
// or greater. Hilliness, river, and lake are clamped to [0, 2]. A non-positive size
// returns an empty map.
//
// The island is anchored at world coordinate (0, 0). Growing it with the same
// seed reveals land around every edge without moving its interior features.
// The coastline is expected to move as the island grows, so shoreline tiles
// are not covered by the feature-stability guarantee.
func Generate(seed int64, hilliness, river, lake float64, size int) [][]int {
	if size <= 0 {
		return [][]int{}
	}

	h := clamp(hilliness, 0, 2)
	r := clamp(river, 0, 2)
	l := clamp(lake, 0, 2)
	start := -size / 2
	heights := make([][]int, size)
	for row := 0; row < size; row++ {
		heights[row] = make([]int, size)
		for col := 0; col < size; col++ {
			x, y := start+col, start+row
			if insideIsland(seed, x, y, size) {
				heights[row][col] = landElevation(seed, h, x, y)
			}
		}
	}

	carveLake(heights, seed, l, start)
	carveRiver(heights, seed, r, start)
	return AddBeaches(heights, seed)
}

// GenerateRegion returns a world-coordinate region of an island with the
// supplied total islandSize. It is useful for chunked rendering while keeping
// the same centered island boundary as Generate.
func GenerateRegion(seed int64, hilliness, river, lake float64, islandSize, startX, startY, width, height int) [][]int {
	if islandSize <= 0 || width <= 0 || height <= 0 {
		return [][]int{}
	}
	whole := Generate(seed, hilliness, river, lake, islandSize)
	islandStart := -islandSize / 2
	region := make([][]int, height)
	for y := range region {
		region[y] = make([]int, width)
		for x := range region[y] {
			wx, wy := startX+x-islandStart, startY+y-islandStart
			if wx >= 0 && wx < islandSize && wy >= 0 && wy < islandSize {
				region[y][x] = whole[wy][wx]
			}
		}
	}
	return region
}

// AddBeaches performs a shoreline post-process and returns a new map. Land
// immediately beside water is changed to elevation 1 in irregular stretches.
// Calling it again with the same seed is idempotent.
func AddBeaches(heights [][]int, seed int64) [][]int {
	result := clone(heights)
	for y, row := range heights {
		for x, elevation := range row {
			if elevation == 0 || !touchesWater(heights, x, y) {
				continue
			}
			// Two scales make beaches form connected stretches but leave some
			// rocky coast. Cardinal tips are always beaches, guaranteeing several
			// useful landing areas on a normal island.
			patch := fbm(seed^0x243f6a8885a308d3, float64(x)/22, float64(y)/22, 3)
			if patch > 0.43 || cardinalTip(heights, x, y) {
				result[y][x] = 1
			}
		}
	}
	return result
}

func insideIsland(seed int64, x, y, size int) bool {
	// A mostly circular falloff produces one coherent island. Low-frequency
	// angular noise breaks up the outline without creating scattered continents.
	radius := math.Max(1, float64(size)*0.44)
	angle := math.Atan2(float64(y), float64(x))
	outline := valueNoise(seed^0x6a09e667f3bcc909, math.Cos(angle)*1.35+2, math.Sin(angle)*1.35+2)
	localRadius := radius * (0.86 + 0.22*outline)
	distance := math.Hypot(float64(x), float64(y))
	return distance <= localRadius
}

func landElevation(seed int64, hilliness float64, x, y int) int {
	if hilliness == 0 {
		return 1
	}
	broad := fbm(seed, float64(x)/72, float64(y)/72, 4)
	detail := fbm(seed^0x5deece66d, float64(x)*detailScale, float64(y)*detailScale, 5)
	ridges := 1 - math.Abs(2*detail-1)
	relief := 0.55*broad + 0.45*ridges
	return 1 + int(math.Round(relief*(2+6*hilliness)*hilliness/2))
}

func carveRiver(heights [][]int, seed int64, river float64, start int) {
	if river <= 0 {
		return
	}
	for row := range heights {
		y := start + row
		if !riverReaches(seed, y) {
			continue
		}
		bend := (valueNoise(seed^int64(-6626703657320631856), float64(y)/90, 0)-0.5)*20
		halfWidth := 0.65 + river*0.9
		variation := (valueNoise(seed^0x082efa98ec4e6c89, float64(y)/19, 0)-0.5)*0.8
		for col := range heights[row] {
			x := start + col
			if heights[row][col] > 0 && math.Abs(float64(x)-bend) <= halfWidth+variation {
				heights[row][col] = 0
			}
		}
	}
}

// riverReaches selects one of two seed-stable river shapes. Roughly half of
// seeds cross the whole island. The rest enter from either the north or south
// coast and stop at a fixed inland world coordinate.
func riverReaches(seed int64, y int) bool {
	shape := lattice(seed^int64(-3335678366873096957), 0, 0)
	if shape < 0.5 {
		return true
	}
	endpoint := int(math.Round((lattice(seed^0x13198a2e03707344, 0, 0) - 0.5) * 12))
	fromNorth := lattice(seed^0x3c6ef372fe94f82b, 0, 0) < 0.5
	if fromNorth {
		return y <= endpoint
	}
	return y >= endpoint
}

func carveLake(heights [][]int, seed int64, lake float64, start int) {
	if lake <= 0 {
		return
	}

	// The center is expressed in world coordinates, so it does not move when
	// the island grows. Two noise samples keep it near, but not at, the center.
	cx := (lattice(seed^0x510e527fade682d1, 0, 0) - 0.5) * 18
	cy := (lattice(seed^int64(-4942790177534073029), 0, 0) - 0.5) * 18
	radius := 2.25 + lake*2.25
	for row := range heights {
		y := float64(start + row)
		for col := range heights[row] {
			if heights[row][col] == 0 {
				continue
			}
			x := float64(start + col)
			// Low-frequency noise makes the bank organic while preserving one
			// compact lake. The large lake strictly contains the small lake.
			bank := (valueNoise(seed^0x1f83d9abfb41bd6b, x/13, y/13) - 0.5) * 1.3
			if math.Hypot(x-cx, y-cy) <= radius+bank {
				heights[row][col] = 0
			}
		}
	}
}

func touchesWater(h [][]int, x, y int) bool {
	for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		nx, ny := x+d[0], y+d[1]
		if ny < 0 || ny >= len(h) || nx < 0 || nx >= len(h[ny]) || h[ny][nx] == 0 {
			return true
		}
	}
	return false
}

func cardinalTip(h [][]int, x, y int) bool {
	if len(h) == 0 || len(h[y]) == 0 {
		return false
	}
	cx, cy := float64(len(h[y])-1)/2, float64(len(h)-1)/2
	dx, dy := math.Abs(float64(x)-cx), math.Abs(float64(y)-cy)
	return dx > dy*2.5 || dy > dx*2.5
}

func clone(src [][]int) [][]int {
	dst := make([][]int, len(src))
	for y := range src {
		dst[y] = append([]int(nil), src[y]...)
	}
	return dst
}

func fbm(seed int64, x, y float64, octaves int) float64 {
	value, amplitude, total := 0.0, 1.0, 0.0
	for octave := 0; octave < octaves; octave++ {
		value += valueNoise(seed+int64(octave)*-7046029254386353131, x, y) * amplitude
		total += amplitude
		x, y, amplitude = x*2, y*2, amplitude*0.5
	}
	return value / total
}

func valueNoise(seed int64, x, y float64) float64 {
	x0, y0 := int64(math.Floor(x)), int64(math.Floor(y))
	tx, ty := smooth(x-float64(x0)), smooth(y-float64(y0))
	a := lerp(lattice(seed, x0, y0), lattice(seed, x0+1, y0), tx)
	b := lerp(lattice(seed, x0, y0+1), lattice(seed, x0+1, y0+1), tx)
	return lerp(a, b, ty)
}

func lattice(seed, x, y int64) float64 {
	v := uint64(seed) ^ uint64(x)*0x9e3779b185ebca87 ^ uint64(y)*0xc2b2ae3d27d4eb4f
	v ^= v >> 30
	v *= 0xbf58476d1ce4e5b9
	v ^= v >> 27
	v *= 0x94d049bb133111eb
	v ^= v >> 31
	return float64(v>>11) / float64(uint64(1)<<53)
}

func smooth(t float64) float64              { return t * t * (3 - 2*t) }
func lerp(a, b, t float64) float64          { return a + (b-a)*t }
func clamp(v, low, high float64) float64    { return math.Max(low, math.Min(high, v)) }
