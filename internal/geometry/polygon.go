package geometry

import "math"

type Point2D struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Edge struct {
	A, B Point2D
}

func PointInPolygon(p Point2D, poly []Point2D) bool {
	n := len(poly)
	if n < 3 {
		return false
	}
	inside := false
	j := n - 1
	for i := range n {
		if (poly[i].Y > p.Y) != (poly[j].Y > p.Y) &&
			p.X < (poly[j].X-poly[i].X)*(p.Y-poly[i].Y)/(poly[j].Y-poly[i].Y)+poly[i].X {
			inside = !inside
		}
		j = i
	}
	return inside
}

func BoundingBox(poly []Point2D) (min, max Point2D) {
	if len(poly) == 0 {
		return
	}
	min = Point2D{poly[0].X, poly[0].Y}
	max = Point2D{poly[0].X, poly[0].Y}
	for _, p := range poly[1:] {
		if p.X < min.X {
			min.X = p.X
		}
		if p.Y < min.Y {
			min.Y = p.Y
		}
		if p.X > max.X {
			max.X = p.X
		}
		if p.Y > max.Y {
			max.Y = p.Y
		}
	}
	return
}

func Centroid(poly []Point2D) Point2D {
	n := len(poly)
	if n == 0 {
		return Point2D{}
	}
	var cx, cy, a float64
	for i := range n {
		j := (i + 1) % n
		cross := poly[i].X*poly[j].Y - poly[j].X*poly[i].Y
		a += cross
		cx += (poly[i].X + poly[j].X) * cross
		cy += (poly[i].Y + poly[j].Y) * cross
	}
	a *= 0.5
	if math.Abs(a) < 1e-12 {
		cx, cy = 0, 0
		for _, p := range poly {
			cx += p.X
			cy += p.Y
		}
		return Point2D{cx / float64(n), cy / float64(n)}
	}
	cx /= 6 * a
	cy /= 6 * a
	return Point2D{cx, cy}
}

func Perimeter(poly []Point2D) float64 {
	n := len(poly)
	total := 0.0
	for i := range n {
		j := (i + 1) % n
		dx := poly[j].X - poly[i].X
		dy := poly[j].Y - poly[i].Y
		total += math.Sqrt(dx*dx + dy*dy)
	}
	return total
}

// fraction (0..1) of total perimeter length
func PerimeterPoint(poly []Point2D, fraction float64) Point2D {
	n := len(poly)
	if n < 2 {
		if n == 1 {
			return poly[0]
		}
		return Point2D{}
	}

	perim := Perimeter(poly)
	target := fraction * perim
	walked := 0.0

	for i := range n {
		j := (i + 1) % n
		dx := poly[j].X - poly[i].X
		dy := poly[j].Y - poly[i].Y
		edgeLen := math.Sqrt(dx*dx + dy*dy)
		if walked+edgeLen >= target {
			t := (target - walked) / edgeLen
			return Point2D{
				X: poly[i].X + t*dx,
				Y: poly[i].Y + t*dy,
			}
		}
		walked += edgeLen
	}
	return poly[0]
}

func Edges(poly []Point2D) []Edge {
	n := len(poly)
	edges := make([]Edge, n)
	for i := range n {
		edges[i] = Edge{poly[i], poly[(i+1)%n]}
	}
	return edges
}

func NearestEdgePoint(p Point2D, poly []Point2D) Point2D {
	bestDist := math.MaxFloat64
	best := Point2D{}

	for _, e := range Edges(poly) {
		cp := ClosestPointOnSegment(p, e.A, e.B)
		dx := cp.X - p.X
		dy := cp.Y - p.Y
		d := dx*dx + dy*dy
		if d < bestDist {
			bestDist = d
			best = cp
		}
	}
	return best
}

func ClosestPointOnSegment(p, a, b Point2D) Point2D {
	dx := b.X - a.X
	dy := b.Y - a.Y
	lenSq := dx*dx + dy*dy
	if lenSq < 1e-12 {
		return a
	}
	t := max(0, min(1, ((p.X-a.X)*dx+(p.Y-a.Y)*dy)/lenSq))
	return Point2D{a.X + t*dx, a.Y + t*dy}
}

func RectToPolygon(w, l float64) []Point2D {
	return []Point2D{
		{0, 0}, {w, 0}, {w, l}, {0, l},
	}
}
