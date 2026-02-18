package geometry

import (
	"math"
	"testing"
)

const eps = 1e-9

func approxEqual(a, b, tolerance float64) bool {
	return math.Abs(a-b) < tolerance
}

func TestPointInPolygon_InsideSquare(t *testing.T) {
	square := []Point2D{{0, 0}, {4, 0}, {4, 4}, {0, 4}}
	if !PointInPolygon(Point2D{2, 2}, square) {
		t.Error("center point should be inside square")
	}
}

func TestPointInPolygon_OutsideSquare(t *testing.T) {
	square := []Point2D{{0, 0}, {4, 0}, {4, 4}, {0, 4}}
	if PointInPolygon(Point2D{5, 5}, square) {
		t.Error("point outside should not be inside square")
	}
}

func TestPointInPolygon_OnEdge(t *testing.T) {
	square := []Point2D{{0, 0}, {4, 0}, {4, 4}, {0, 4}}
	// Edge behavior is implementation-defined for ray casting; just ensure no panic
	_ = PointInPolygon(Point2D{0, 2}, square)
}

func TestPointInPolygon_Triangle(t *testing.T) {
	tri := []Point2D{{0, 0}, {10, 0}, {5, 10}}
	if !PointInPolygon(Point2D{5, 3}, tri) {
		t.Error("point should be inside triangle")
	}
	if PointInPolygon(Point2D{0, 10}, tri) {
		t.Error("point should be outside triangle")
	}
}

func TestPointInPolygon_LessThan3Vertices(t *testing.T) {
	if PointInPolygon(Point2D{0, 0}, []Point2D{{0, 0}, {1, 1}}) {
		t.Error("polygon with 2 vertices should always return false")
	}
	if PointInPolygon(Point2D{0, 0}, nil) {
		t.Error("nil polygon should return false")
	}
}

func TestPointInPolygon_ConcavePolygon(t *testing.T) {
	// L-shaped polygon
	lShape := []Point2D{{0, 0}, {4, 0}, {4, 2}, {2, 2}, {2, 4}, {0, 4}}
	if !PointInPolygon(Point2D{1, 1}, lShape) {
		t.Error("point in bottom-left of L should be inside")
	}
	if !PointInPolygon(Point2D{1, 3}, lShape) {
		t.Error("point in top-left of L should be inside")
	}
	if PointInPolygon(Point2D{3, 3}, lShape) {
		t.Error("point in notch of L should be outside")
	}
}

func TestPointInPolygon_NegativeCoordinates(t *testing.T) {
	poly := []Point2D{{-5, -5}, {5, -5}, {5, 5}, {-5, 5}}
	if !PointInPolygon(Point2D{0, 0}, poly) {
		t.Error("origin should be inside polygon spanning negative coords")
	}
	if !PointInPolygon(Point2D{-3, -3}, poly) {
		t.Error("negative point inside should be detected")
	}
}

func TestBoundingBox_Square(t *testing.T) {
	poly := []Point2D{{1, 2}, {5, 2}, {5, 6}, {1, 6}}
	min, max := BoundingBox(poly)
	if min.X != 1 || min.Y != 2 || max.X != 5 || max.Y != 6 {
		t.Errorf("expected min(1,2) max(5,6), got min(%v,%v) max(%v,%v)", min.X, min.Y, max.X, max.Y)
	}
}

func TestBoundingBox_Empty(t *testing.T) {
	min, max := BoundingBox(nil)
	if min.X != 0 || min.Y != 0 || max.X != 0 || max.Y != 0 {
		t.Error("empty polygon should return zero bounding box")
	}
}

func TestBoundingBox_SinglePoint(t *testing.T) {
	min, max := BoundingBox([]Point2D{{3, 7}})
	if min.X != 3 || min.Y != 7 || max.X != 3 || max.Y != 7 {
		t.Error("single point bbox should be the point itself")
	}
}

func TestBoundingBox_NegativeCoords(t *testing.T) {
	poly := []Point2D{{-3, -1}, {2, 4}, {-1, 5}}
	min, max := BoundingBox(poly)
	if min.X != -3 || min.Y != -1 || max.X != 2 || max.Y != 5 {
		t.Errorf("got min(%v,%v) max(%v,%v)", min.X, min.Y, max.X, max.Y)
	}
}

func TestCentroid_Square(t *testing.T) {
	poly := []Point2D{{0, 0}, {4, 0}, {4, 4}, {0, 4}}
	c := Centroid(poly)
	if !approxEqual(c.X, 2, eps) || !approxEqual(c.Y, 2, eps) {
		t.Errorf("expected centroid (2,2), got (%v,%v)", c.X, c.Y)
	}
}

func TestCentroid_Triangle(t *testing.T) {
	poly := []Point2D{{0, 0}, {6, 0}, {3, 6}}
	c := Centroid(poly)
	if !approxEqual(c.X, 3, eps) || !approxEqual(c.Y, 2, eps) {
		t.Errorf("expected centroid (3,2), got (%v,%v)", c.X, c.Y)
	}
}

func TestCentroid_Empty(t *testing.T) {
	c := Centroid(nil)
	if c.X != 0 || c.Y != 0 {
		t.Error("empty polygon centroid should be (0,0)")
	}
}

func TestCentroid_DegenerateCollinear(t *testing.T) {
	// Collinear points -> zero area -> fallback to average
	poly := []Point2D{{0, 0}, {1, 0}, {2, 0}}
	c := Centroid(poly)
	if !approxEqual(c.X, 1, eps) || !approxEqual(c.Y, 0, eps) {
		t.Errorf("collinear centroid should be average, got (%v,%v)", c.X, c.Y)
	}
}

func TestCentroid_Rectangle(t *testing.T) {
	poly := []Point2D{{0, 0}, {10, 0}, {10, 5}, {0, 5}}
	c := Centroid(poly)
	if !approxEqual(c.X, 5, eps) || !approxEqual(c.Y, 2.5, eps) {
		t.Errorf("expected (5,2.5), got (%v,%v)", c.X, c.Y)
	}
}

func TestPerimeter_Square(t *testing.T) {
	poly := []Point2D{{0, 0}, {3, 0}, {3, 3}, {0, 3}}
	p := Perimeter(poly)
	if !approxEqual(p, 12.0, eps) {
		t.Errorf("expected perimeter 12, got %v", p)
	}
}

func TestPerimeter_Triangle(t *testing.T) {
	// 3-4-5 right triangle
	poly := []Point2D{{0, 0}, {3, 0}, {0, 4}}
	p := Perimeter(poly)
	expected := 3.0 + 5.0 + 4.0
	if !approxEqual(p, expected, eps) {
		t.Errorf("expected %v, got %v", expected, p)
	}
}

func TestPerimeter_Empty(t *testing.T) {
	p := Perimeter(nil)
	if p != 0 {
		t.Error("empty polygon perimeter should be 0")
	}
}

func TestPerimeterPoint_Start(t *testing.T) {
	poly := []Point2D{{0, 0}, {4, 0}, {4, 3}, {0, 3}}
	pt := PerimeterPoint(poly, 0)
	if !approxEqual(pt.X, 0, eps) || !approxEqual(pt.Y, 0, eps) {
		t.Errorf("fraction 0 should be first vertex, got (%v,%v)", pt.X, pt.Y)
	}
}

func TestPerimeterPoint_Quarter(t *testing.T) {
	// Square 4x4: perimeter = 16, quarter = 4 -> should be at (4,0)
	poly := []Point2D{{0, 0}, {4, 0}, {4, 4}, {0, 4}}
	pt := PerimeterPoint(poly, 0.25)
	if !approxEqual(pt.X, 4, eps) || !approxEqual(pt.Y, 0, eps) {
		t.Errorf("quarter should be (4,0), got (%v,%v)", pt.X, pt.Y)
	}
}

func TestPerimeterPoint_Half(t *testing.T) {
	poly := []Point2D{{0, 0}, {4, 0}, {4, 4}, {0, 4}}
	pt := PerimeterPoint(poly, 0.5)
	if !approxEqual(pt.X, 4, eps) || !approxEqual(pt.Y, 4, eps) {
		t.Errorf("half should be (4,4), got (%v,%v)", pt.X, pt.Y)
	}
}

func TestPerimeterPoint_MidEdge(t *testing.T) {
	// Square 4x4: perimeter = 16, fraction 0.125 = 2m along first edge -> (2,0)
	poly := []Point2D{{0, 0}, {4, 0}, {4, 4}, {0, 4}}
	pt := PerimeterPoint(poly, 0.125)
	if !approxEqual(pt.X, 2, eps) || !approxEqual(pt.Y, 0, eps) {
		t.Errorf("1/8 should be (2,0), got (%v,%v)", pt.X, pt.Y)
	}
}

func TestPerimeterPoint_SinglePoint(t *testing.T) {
	pt := PerimeterPoint([]Point2D{{5, 7}}, 0.5)
	if pt.X != 5 || pt.Y != 7 {
		t.Error("single point should always return that point")
	}
}

func TestPerimeterPoint_Empty(t *testing.T) {
	pt := PerimeterPoint(nil, 0.5)
	if pt.X != 0 || pt.Y != 0 {
		t.Error("empty polygon should return zero point")
	}
}

func TestEdges_Triangle(t *testing.T) {
	poly := []Point2D{{0, 0}, {1, 0}, {0, 1}}
	edges := Edges(poly)
	if len(edges) != 3 {
		t.Fatalf("expected 3 edges, got %d", len(edges))
	}
	// First edge: (0,0) -> (1,0)
	if edges[0].A.X != 0 || edges[0].B.X != 1 {
		t.Error("first edge incorrect")
	}
	// Last edge closes: (0,1) -> (0,0)
	if edges[2].A.Y != 1 || edges[2].B.X != 0 {
		t.Error("last edge should close polygon")
	}
}

func TestEdges_Empty(t *testing.T) {
	edges := Edges(nil)
	if len(edges) != 0 {
		t.Error("empty polygon should have 0 edges")
	}
}

func TestClosestPointOnSegment_MidPoint(t *testing.T) {
	cp := ClosestPointOnSegment(Point2D{2, 3}, Point2D{0, 0}, Point2D{4, 0})
	if !approxEqual(cp.X, 2, eps) || !approxEqual(cp.Y, 0, eps) {
		t.Errorf("expected (2,0), got (%v,%v)", cp.X, cp.Y)
	}
}

func TestClosestPointOnSegment_ClampStart(t *testing.T) {
	cp := ClosestPointOnSegment(Point2D{-5, 0}, Point2D{0, 0}, Point2D{4, 0})
	if !approxEqual(cp.X, 0, eps) || !approxEqual(cp.Y, 0, eps) {
		t.Errorf("expected clamped to (0,0), got (%v,%v)", cp.X, cp.Y)
	}
}

func TestClosestPointOnSegment_ClampEnd(t *testing.T) {
	cp := ClosestPointOnSegment(Point2D{10, 0}, Point2D{0, 0}, Point2D{4, 0})
	if !approxEqual(cp.X, 4, eps) || !approxEqual(cp.Y, 0, eps) {
		t.Errorf("expected clamped to (4,0), got (%v,%v)", cp.X, cp.Y)
	}
}

func TestClosestPointOnSegment_DegenerateZeroLength(t *testing.T) {
	cp := ClosestPointOnSegment(Point2D{5, 5}, Point2D{1, 1}, Point2D{1, 1})
	if !approxEqual(cp.X, 1, eps) || !approxEqual(cp.Y, 1, eps) {
		t.Error("zero-length segment should return the point itself")
	}
}

func TestClosestPointOnSegment_DiagonalSegment(t *testing.T) {
	cp := ClosestPointOnSegment(Point2D{0, 1}, Point2D{0, 0}, Point2D{1, 1})
	// Closest point on y=x to (0,1) is (0.5, 0.5)
	if !approxEqual(cp.X, 0.5, eps) || !approxEqual(cp.Y, 0.5, eps) {
		t.Errorf("expected (0.5,0.5), got (%v,%v)", cp.X, cp.Y)
	}
}

func TestNearestEdgePoint_InsideSquare(t *testing.T) {
	poly := []Point2D{{0, 0}, {4, 0}, {4, 4}, {0, 4}}
	pt := NearestEdgePoint(Point2D{1, 2}, poly)
	// Nearest wall is x=0 edge at distance 1
	if !approxEqual(pt.X, 0, eps) || !approxEqual(pt.Y, 2, eps) {
		t.Errorf("expected (0,2), got (%v,%v)", pt.X, pt.Y)
	}
}

func TestNearestEdgePoint_CenterOfSquare(t *testing.T) {
	poly := []Point2D{{0, 0}, {4, 0}, {4, 4}, {0, 4}}
	pt := NearestEdgePoint(Point2D{2, 2}, poly)
	// Distance to each edge is 2, so any edge point at distance 2 is valid
	dx := pt.X - 2
	dy := pt.Y - 2
	dist := math.Sqrt(dx*dx + dy*dy)
	if !approxEqual(dist, 2, eps) {
		t.Errorf("center should be distance 2 from nearest edge, got %v", dist)
	}
}

func TestRectToPolygon(t *testing.T) {
	poly := RectToPolygon(5, 3)
	if len(poly) != 4 {
		t.Fatalf("expected 4 vertices, got %d", len(poly))
	}
	expected := []Point2D{{0, 0}, {5, 0}, {5, 3}, {0, 3}}
	for i, p := range poly {
		if p.X != expected[i].X || p.Y != expected[i].Y {
			t.Errorf("vertex %d: expected (%v,%v), got (%v,%v)", i, expected[i].X, expected[i].Y, p.X, p.Y)
		}
	}
}

func TestRectToPolygon_IsValidPolygon(t *testing.T) {
	poly := RectToPolygon(10, 8)
	// Center should be inside
	if !PointInPolygon(Point2D{5, 4}, poly) {
		t.Error("center of rectangle should be inside")
	}
	// Outside should be outside
	if PointInPolygon(Point2D{11, 4}, poly) {
		t.Error("point outside rectangle should be outside")
	}
}

func TestPerimeterPoint_FullLoop(t *testing.T) {
	poly := []Point2D{{0, 0}, {4, 0}, {4, 4}, {0, 4}}
	// Walking the full perimeter should return to start
	pt := PerimeterPoint(poly, 1.0)
	if !approxEqual(pt.X, 0, eps) || !approxEqual(pt.Y, 0, eps) {
		t.Errorf("fraction 1.0 should return to start, got (%v,%v)", pt.X, pt.Y)
	}
}

func TestBoundingBoxMatchesRect(t *testing.T) {
	poly := RectToPolygon(7, 3)
	min, max := BoundingBox(poly)
	if min.X != 0 || min.Y != 0 || max.X != 7 || max.Y != 3 {
		t.Error("RectToPolygon bounding box should match dimensions")
	}
}
