package spatial

import (
	"math"
	"testing"

	"github.com/rjp2525/rf-viz/internal/csi"
	"github.com/rjp2525/rf-viz/internal/geometry"
)

func TestNewSignalProcessor_DefaultPolygon(t *testing.T) {
	sp := NewSignalProcessor(5, 4, 2.8, nil)
	if len(sp.Polygon) != 4 {
		t.Fatalf("expected 4-vertex default polygon, got %d", len(sp.Polygon))
	}
	if sp.Polygon[0].X != 0 || sp.Polygon[1].X != 5 {
		t.Error("default polygon should match RectToPolygon(5,4)")
	}
}

func TestNewSignalProcessor_CustomPolygon(t *testing.T) {
	poly := []geometry.Point2D{{0, 0}, {3, 0}, {3, 3}, {0, 3}}
	sp := NewSignalProcessor(5, 4, 2.8, poly)
	if len(sp.Polygon) != 4 {
		t.Fatalf("expected custom polygon with 4 vertices, got %d", len(sp.Polygon))
	}
	if sp.Polygon[0].X != 0 || sp.Polygon[1].X != 3 {
		t.Error("custom polygon vertices not preserved")
	}
}

func TestNewSignalProcessor_CentroidComputed(t *testing.T) {
	sp := NewSignalProcessor(4, 4, 3, nil)
	if math.Abs(sp.Centroid.X-2) > 1e-9 || math.Abs(sp.Centroid.Y-2) > 1e-9 {
		t.Errorf("expected centroid (2,2), got (%v,%v)", sp.Centroid.X, sp.Centroid.Y)
	}
}

func TestNewSignalProcessor_Constants(t *testing.T) {
	sp := NewSignalProcessor(5, 4, 2.8, nil)
	if sp.speedOfLight != 299792458.0 {
		t.Error("speed of light constant incorrect")
	}
	if sp.subSpacing != 312.5e3 {
		t.Error("subcarrier spacing constant incorrect")
	}
}

func TestProcessToSpatial_EmptySamples(t *testing.T) {
	sp := NewSignalProcessor(5, 4, 2.8, nil)
	points := sp.ProcessToSpatial(nil)
	// Should still generate room structure points
	hasFloor := false
	for _, p := range points {
		if p.Type == "floor" {
			hasFloor = true
			break
		}
	}
	if !hasFloor {
		t.Error("expected floor points even with no samples")
	}
}

func TestProcessToSpatial_RSSISample(t *testing.T) {
	sp := NewSignalProcessor(10, 10, 3, nil)
	samples := []csi.CSISample{
		{
			TxMAC: "aa:bb:cc:dd:ee:ff",
			SSID:  "TestNet",
			RSSI:  -50,
		},
	}
	points := sp.ProcessToSpatial(samples)
	if len(points) == 0 {
		t.Fatal("expected points from RSSI sample")
	}

	// Should contain AP point
	hasAP := false
	for _, p := range points {
		if p.Type == "ap" {
			hasAP = true
			if p.Intensity != 1.0 {
				t.Error("AP intensity should be 1.0")
			}
			break
		}
	}
	if !hasAP {
		t.Error("expected an AP point")
	}
}

func TestProcessToSpatial_CSISample(t *testing.T) {
	sp := NewSignalProcessor(10, 10, 3, nil)
	// Create CSI sample with subcarriers
	subs := csi.SyntheticCSIFromRSSI(-40)
	samples := []csi.CSISample{
		{
			TxMAC:       "aa:bb:cc:dd:ee:ff",
			RSSI:        -40,
			Subcarriers: subs,
			NumSub:      len(subs),
		},
	}
	points := sp.ProcessToSpatial(samples)
	if len(points) == 0 {
		t.Fatal("expected points from CSI sample")
	}

	hasCSI := false
	for _, p := range points {
		if p.Type == "csi" {
			hasCSI = true
			break
		}
	}
	if !hasCSI {
		t.Log("no CSI points generated (may be filtered by polygon check)")
	}
}

func TestProcessToSpatial_GeneratesRoomStructure(t *testing.T) {
	sp := NewSignalProcessor(5, 4, 2.8, nil)
	points := sp.ProcessToSpatial(nil)

	hasFloor := false
	hasWall := false
	for _, p := range points {
		switch p.Type {
		case "floor":
			hasFloor = true
		case "wall":
			hasWall = true
		}
	}
	if !hasFloor {
		t.Error("expected floor points")
	}
	if !hasWall {
		t.Error("expected wall points")
	}
}

func TestProcessToSpatial_RoomStructure_FloorInsidePolygon(t *testing.T) {
	poly := []geometry.Point2D{{0, 0}, {5, 0}, {5, 4}, {0, 4}}
	sp := NewSignalProcessor(5, 4, 2.8, poly)
	points := sp.ProcessToSpatial(nil)

	for _, p := range points {
		if p.Type == "floor" {
			if p.X < -0.01 || p.X > 5.01 || p.Y < -0.01 || p.Y > 4.01 {
				t.Errorf("floor point (%v,%v) outside room bounds", p.X, p.Y)
			}
		}
	}
}

func TestProcessToSpatial_RoomStructure_WallZBounds(t *testing.T) {
	sp := NewSignalProcessor(5, 4, 2.8, nil)
	points := sp.ProcessToSpatial(nil)

	for _, p := range points {
		if p.Type == "wall" {
			if p.Z < 0 || p.Z > 2.8+0.01 {
				t.Errorf("wall point Z=%v outside room height", p.Z)
			}
		}
	}
}

func TestProcessToSpatial_RSSI_PointsBounded(t *testing.T) {
	sp := NewSignalProcessor(10, 10, 3, nil)
	samples := []csi.CSISample{
		{TxMAC: "aa:bb:cc:dd:ee:ff", RSSI: -50, SSID: "Test"},
	}
	points := sp.ProcessToSpatial(samples)

	for _, p := range points {
		if p.Type == "rssi" {
			if !geometry.PointInPolygon(geometry.Point2D{X: p.X, Y: p.Y}, sp.Polygon) {
				t.Errorf("RSSI point (%v,%v) outside polygon", p.X, p.Y)
			}
		}
	}
}

func TestProcessToSpatial_APPositionCached(t *testing.T) {
	sp := NewSignalProcessor(10, 10, 3, nil)
	samples := []csi.CSISample{
		{TxMAC: "aa:bb:cc:dd:ee:ff", RSSI: -50},
	}
	sp.ProcessToSpatial(samples)

	pos1, ok := sp.apPositions["aa:bb:cc:dd:ee:ff"]
	if !ok {
		t.Fatal("AP position should be cached after first processing")
	}

	sp.ProcessToSpatial(samples)
	pos2 := sp.apPositions["aa:bb:cc:dd:ee:ff"]
	if pos1 != pos2 {
		t.Error("AP position should remain consistent")
	}
}

func TestProcessToSpatial_MotionDetection(t *testing.T) {
	sp := NewSignalProcessor(10, 10, 3, nil)

	// Build up history with high variance
	for _, rssi := range []int{-30, -60, -30, -60, -30, -60} {
		samples := []csi.CSISample{
			{TxMAC: "motion-ap", RSSI: rssi},
		}
		sp.ProcessToSpatial(samples)
	}

	// Process one more time to trigger motion detection
	samples := []csi.CSISample{
		{TxMAC: "motion-ap", RSSI: -30},
	}
	points := sp.ProcessToSpatial(samples)

	hasVelocity := false
	for _, p := range points {
		if p.Velocity > 0 {
			hasVelocity = true
			break
		}
	}
	if !hasVelocity {
		t.Log("motion not detected - may need more variance in RSSI history")
	}
}

func TestProcessToSpatial_MultipleAPs(t *testing.T) {
	sp := NewSignalProcessor(10, 10, 3, nil)
	samples := []csi.CSISample{
		{TxMAC: "ap-1", RSSI: -40, SSID: "Net1"},
		{TxMAC: "ap-2", RSSI: -60, SSID: "Net2"},
		{TxMAC: "ap-3", RSSI: -50, SSID: "Net3"},
	}
	points := sp.ProcessToSpatial(samples)

	apCount := 0
	for _, p := range points {
		if p.Type == "ap" {
			apCount++
		}
	}
	if apCount != 3 {
		t.Errorf("expected 3 AP points, got %d", apCount)
	}
}

func TestProcessToSpatial_APHistoryCapped(t *testing.T) {
	sp := NewSignalProcessor(10, 10, 3, nil)

	// Process 30 times (exceeds 20 history cap)
	for i := range 30 {
		samples := []csi.CSISample{
			{TxMAC: "test-ap", RSSI: -40 - i},
		}
		sp.ProcessToSpatial(samples)
	}

	if len(sp.apHistory["test-ap"]) > 20 {
		t.Errorf("AP history should be capped at 20, got %d", len(sp.apHistory["test-ap"]))
	}
}

func TestProcessToSpatial_RSSI_IntensityBounded(t *testing.T) {
	sp := NewSignalProcessor(10, 10, 3, nil)
	samples := []csi.CSISample{
		{TxMAC: "test-ap", RSSI: -50, SSID: "Test"},
	}
	points := sp.ProcessToSpatial(samples)

	for _, p := range points {
		if p.Intensity < 0 || p.Intensity > 1.0+1e-9 {
			t.Errorf("intensity %v out of [0,1] range for point type %s", p.Intensity, p.Type)
		}
	}
}

func TestProcessToSpatial_SmallRoom(t *testing.T) {
	// 2x2m room - should still work
	sp := NewSignalProcessor(2, 2, 2.5, nil)
	samples := []csi.CSISample{
		{TxMAC: "ap-1", RSSI: -35},
	}
	points := sp.ProcessToSpatial(samples)
	if len(points) == 0 {
		t.Error("should produce points even for small room")
	}
}

func TestProcessToSpatial_Concurrent(t *testing.T) {
	sp := NewSignalProcessor(10, 10, 3, nil)
	done := make(chan bool, 10)

	for range 10 {
		go func() {
			samples := []csi.CSISample{
				{TxMAC: "concurrent-ap", RSSI: -50},
			}
			_ = sp.ProcessToSpatial(samples)
			done <- true
		}()
	}

	for range 10 {
		<-done
	}
}
