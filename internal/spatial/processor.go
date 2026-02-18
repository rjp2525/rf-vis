package spatial

import (
	"fmt"
	"math"
	"math/cmplx"
	"sync"

	"github.com/rjp2525/rf-viz/internal/csi"
	"github.com/rjp2525/rf-viz/internal/geometry"
)

type SignalProcessor struct {
	mu           sync.Mutex
	roomH        float64
	Polygon      []geometry.Point2D
	Centroid     geometry.Point2D
	prevSamples  []csi.CSISample
	speedOfLight float64
	subSpacing   float64
	apPositions  map[string][3]float64
	apHistory    map[string][]float64
}

func NewSignalProcessor(w, l, h float64, polygon []geometry.Point2D) *SignalProcessor {
	if len(polygon) == 0 {
		polygon = geometry.RectToPolygon(w, l)
	}
	c := geometry.Centroid(polygon)
	return &SignalProcessor{
		roomH:        h,
		Polygon:      polygon,
		Centroid:     c,
		speedOfLight: 299792458.0,
		subSpacing:   312.5e3,
		apPositions:  make(map[string][3]float64),
		apHistory:    make(map[string][]float64),
	}
}

func (sp *SignalProcessor) ProcessToSpatial(samples []csi.CSISample) []SpatialPoint {
	sp.mu.Lock()
	defer sp.mu.Unlock()

	var points []SpatialPoint

	for _, s := range samples {
		if len(s.Subcarriers) > 1 {
			points = append(points, sp.processCSI(s)...)
		} else {
			points = append(points, sp.processRSSI(s, len(samples))...)
		}
	}

	points = append(points, sp.generateRoomStructure()...)
	sp.detectMotion(&points)
	sp.prevSamples = samples

	return points
}

func (sp *SignalProcessor) processCSI(s csi.CSISample) []SpatialPoint {
	var pts []SpatialPoint
	n := len(s.Subcarriers)

	for i := 1; i < n; i++ {
		p1 := cmplx.Phase(s.Subcarriers[i-1])
		p2 := cmplx.Phase(s.Subcarriers[i])
		dp := p2 - p1

		for dp > math.Pi {
			dp -= 2 * math.Pi
		}
		for dp < -math.Pi {
			dp += 2 * math.Pi
		}

		delay := math.Abs(dp) / (2 * math.Pi * sp.subSpacing)
		dist := delay * sp.speedOfLight

		if dist < 0.1 || dist > 20.0 {
			continue
		}

		phase := cmplx.Phase(s.Subcarriers[i])
		az := phase
		el := phase * 0.3

		x := sp.Centroid.X + dist*math.Cos(el)*math.Cos(az)
		y := sp.Centroid.Y + dist*math.Cos(el)*math.Sin(az)
		z := max(0, min(sp.roomH, dist*math.Sin(el)+1.0))

		amp := cmplx.Abs(s.Subcarriers[i])

		if geometry.PointInPolygon(geometry.Point2D{X: x, Y: y}, sp.Polygon) {
			pts = append(pts, SpatialPoint{
				X: x, Y: y, Z: z,
				Intensity: min(1.0, amp/50.0),
				Type:      "csi",
			})
		}
	}

	return pts
}

func (sp *SignalProcessor) processRSSI(s csi.CSISample, total int) []SpatialPoint {
	var pts []SpatialPoint

	key := s.TxMAC
	sp.apHistory[key] = append(sp.apHistory[key], float64(s.RSSI))
	if len(sp.apHistory[key]) > 20 {
		sp.apHistory[key] = sp.apHistory[key][len(sp.apHistory[key])-20:]
	}

	smoothedRSSI := 0.0
	for _, r := range sp.apHistory[key] {
		smoothedRSSI += r
	}
	smoothedRSSI /= float64(len(sp.apHistory[key]))

	rssiRef := -35.0
	pathLossExp := 2.7
	dist := math.Pow(10, (rssiRef-smoothedRSSI)/(10*pathLossExp))
	dist = min(dist, 30.0)

	if _, exists := sp.apPositions[key]; !exists {
		frac := float64(len(sp.apPositions)) / max(1, float64(total))
		pp := geometry.PerimeterPoint(sp.Polygon, frac)
		inward := 0.3
		dx := sp.Centroid.X - pp.X
		dy := sp.Centroid.Y - pp.Y
		d := math.Sqrt(dx*dx + dy*dy)
		if d > 0 {
			pp.X += inward * dx / d
			pp.Y += inward * dy / d
		}
		sp.apPositions[key] = [3]float64{pp.X, pp.Y, 2.2}
	}
	apPos := sp.apPositions[key]

	intensity := max(0.2, min(1.0, 1.0-dist/15.0))
	numRings := 5
	ptsPerRing := 24
	for ring := 1; ring <= numRings; ring++ {
		r := dist * float64(ring) / float64(numRings)
		ringIntensity := intensity * (1.0 - float64(ring-1)*0.15)
		for j := range ptsPerRing {
			theta := float64(j) * (2 * math.Pi / float64(ptsPerRing))
			for _, zOff := range []float64{0.3, 1.0, 1.7, 2.3} {
				x := apPos[0] + r*math.Cos(theta)
				y := apPos[1] + r*math.Sin(theta)

				if geometry.PointInPolygon(geometry.Point2D{X: x, Y: y}, sp.Polygon) && zOff <= sp.roomH {
					pts = append(pts, SpatialPoint{
						X: x, Y: y, Z: zOff,
						Intensity: ringIntensity * (0.7 + 0.3*math.Cos(theta*3)),
						Type:      "rssi",
						Label:     s.SSID,
					})
				}
			}
		}
	}

	numRays := 12
	for j := range numRays {
		theta := float64(j) * (2 * math.Pi / float64(numRays))
		for step := 0.3; step < dist*1.2; step += 0.25 {
			x := apPos[0] + step*math.Cos(theta)
			y := apPos[1] + step*math.Sin(theta)
			if geometry.PointInPolygon(geometry.Point2D{X: x, Y: y}, sp.Polygon) {
				rayIntensity := intensity * max(0.1, 1.0-step/(dist*1.5))
				pts = append(pts, SpatialPoint{
					X: x, Y: y, Z: apPos[2] * (1.0 - step/(dist*3)),
					Intensity: rayIntensity,
					Type:      "rssi",
				})
			}
		}
	}

	numReflRays := 12
	for j := range numReflRays {
		angle := float64(j) * (2 * math.Pi / float64(numReflRays))
		rayPt := geometry.Point2D{
			X: apPos[0] + dist*2*math.Cos(angle),
			Y: apPos[1] + dist*2*math.Sin(angle),
		}
		wpt := geometry.NearestEdgePoint(rayPt, sp.Polygon)
		dx := wpt.X - apPos[0]
		dy := wpt.Y - apPos[1]
		reflDist := math.Sqrt(dx*dx + dy*dy)
		if reflDist >= dist*2 {
			continue
		}
		for z := 0.0; z <= sp.roomH; z += 0.3 {
			pts = append(pts, SpatialPoint{
				X: wpt.X, Y: wpt.Y, Z: z,
				Intensity: intensity * 0.4 * max(0.1, 1.0-reflDist/(dist*2)),
				Type:      "wall",
			})
		}
	}

	pts = append(pts, SpatialPoint{
		X: apPos[0], Y: apPos[1], Z: apPos[2],
		Intensity: 1.0,
		Type:      "ap",
		Label:     fmt.Sprintf("%s (%.0fdBm, ~%.1fm)", s.SSID, smoothedRSSI, dist),
	})

	return pts
}

func (sp *SignalProcessor) generateRoomStructure() []SpatialPoint {
	var pts []SpatialPoint
	step := 0.4

	bboxMin, bboxMax := geometry.BoundingBox(sp.Polygon)
	for x := bboxMin.X; x <= bboxMax.X; x += step {
		for y := bboxMin.Y; y <= bboxMax.Y; y += step {
			if geometry.PointInPolygon(geometry.Point2D{X: x, Y: y}, sp.Polygon) {
				pts = append(pts, SpatialPoint{X: x, Y: y, Z: 0, Intensity: 0.15, Type: "floor"})
			}
		}
	}

	for z := 0.0; z <= sp.roomH; z += 0.3 {
		for _, v := range sp.Polygon {
			pts = append(pts, SpatialPoint{X: v.X, Y: v.Y, Z: z, Intensity: 0.25, Type: "wall"})
		}
	}

	for _, e := range geometry.Edges(sp.Polygon) {
		dx := e.B.X - e.A.X
		dy := e.B.Y - e.A.Y
		edgeLen := math.Sqrt(dx*dx + dy*dy)
		steps := max(1, int(edgeLen/(step*2)))
		for i := 0; i <= steps; i++ {
			t := float64(i) / float64(steps)
			wx := e.A.X + t*dx
			wy := e.A.Y + t*dy
			for z := 0.0; z <= sp.roomH; z += step * 2 {
				pts = append(pts, SpatialPoint{X: wx, Y: wy, Z: z, Intensity: 0.12, Type: "wall"})
			}
		}
	}

	return pts
}

func (sp *SignalProcessor) detectMotion(pts *[]SpatialPoint) {
	if len(sp.prevSamples) == 0 {
		return
	}

	for _, s := range sp.prevSamples {
		key := s.TxMAC
		hist := sp.apHistory[key]
		if len(hist) < 5 {
			continue
		}

		var mean, variance float64
		for _, v := range hist[len(hist)-5:] {
			mean += v
		}
		mean /= 5
		for _, v := range hist[len(hist)-5:] {
			d := v - mean
			variance += d * d
		}
		variance /= 5

		if variance > 4.0 {
			for i := range *pts {
				if (*pts)[i].Type == "rssi" || (*pts)[i].Type == "csi" {
					(*pts)[i].Velocity = variance / 10.0
				}
			}
		}
	}
}
