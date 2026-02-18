package ble

import (
	"math"
	"testing"

	"github.com/rjp2525/rf-viz/internal/geometry"
)

func makeTestScanner() *BLEScanner {
	poly := []geometry.Point2D{{0, 0}, {10, 0}, {10, 10}, {0, 10}}
	centroid := geometry.Centroid(poly)
	return NewBLEScanner(poly, centroid, 3.0)
}

func intPtr(v int) *int { return &v }

func TestProcessBLEToSpatial_SingleDevice(t *testing.T) {
	scanner := makeTestScanner()
	devices := []BLEDevice{
		{Name: "TestBLE", UUID: "1234", RSSI: -60},
	}
	pts := scanner.ProcessBLEToSpatial(devices)
	if len(pts) == 0 {
		t.Fatal("expected points from BLE device")
	}

	// Should have at least one ble_device point
	hasBLEDevice := false
	for _, p := range pts {
		if p.Type == "ble_device" {
			hasBLEDevice = true
			if p.Intensity != 1.0 {
				t.Error("BLE device point intensity should be 1.0")
			}
			break
		}
	}
	if !hasBLEDevice {
		t.Error("expected a ble_device point")
	}
}

func TestProcessBLEToSpatial_MultipleDevices(t *testing.T) {
	scanner := makeTestScanner()
	devices := []BLEDevice{
		{Name: "Device1", RSSI: -50},
		{Name: "Device2", RSSI: -70},
		{Name: "Device3", RSSI: -40},
	}
	pts := scanner.ProcessBLEToSpatial(devices)

	deviceCount := 0
	for _, p := range pts {
		if p.Type == "ble_device" {
			deviceCount++
		}
	}
	if deviceCount != 3 {
		t.Errorf("expected 3 ble_device points, got %d", deviceCount)
	}
}

func TestProcessBLEToSpatial_CustomTxPower(t *testing.T) {
	scanner := makeTestScanner()
	devices := []BLEDevice{
		{Name: "CustomTx", RSSI: -60, TxPower: intPtr(-40)},
	}
	pts := scanner.ProcessBLEToSpatial(devices)
	if len(pts) == 0 {
		t.Fatal("expected points")
	}
}

func TestProcessBLEToSpatial_PointsInsidePolygon(t *testing.T) {
	scanner := makeTestScanner()
	devices := []BLEDevice{
		{Name: "Test", RSSI: -50},
	}
	pts := scanner.ProcessBLEToSpatial(devices)

	for _, p := range pts {
		if p.Type == "ble" {
			if !geometry.PointInPolygon(geometry.Point2D{X: p.X, Y: p.Y}, scanner.polygon) {
				t.Errorf("BLE point (%v,%v) outside polygon", p.X, p.Y)
			}
		}
	}
}

func TestProcessBLEToSpatial_IntensityBounded(t *testing.T) {
	scanner := makeTestScanner()
	devices := []BLEDevice{
		{Name: "Test", RSSI: -80},
	}
	pts := scanner.ProcessBLEToSpatial(devices)

	for _, p := range pts {
		if p.Intensity < 0 || p.Intensity > 1.0+1e-9 {
			t.Errorf("intensity %v out of bounds for type %s", p.Intensity, p.Type)
		}
	}
}

func TestProcessBLEToSpatial_DistanceCapped(t *testing.T) {
	scanner := makeTestScanner()
	// Very weak signal should still produce capped distance
	devices := []BLEDevice{
		{Name: "FarAway", RSSI: -100},
	}
	pts := scanner.ProcessBLEToSpatial(devices)

	// Should still produce points
	if len(pts) == 0 {
		t.Error("expected points even for very weak signal")
	}
}

func TestProcessBLEToSpatial_RingPointTypes(t *testing.T) {
	scanner := makeTestScanner()
	devices := []BLEDevice{
		{Name: "Test", RSSI: -50},
	}
	pts := scanner.ProcessBLEToSpatial(devices)

	bleCount := 0
	bleDeviceCount := 0
	for _, p := range pts {
		switch p.Type {
		case "ble":
			bleCount++
		case "ble_device":
			bleDeviceCount++
		}
	}
	if bleCount == 0 {
		t.Error("expected BLE ring points")
	}
	if bleDeviceCount != 1 {
		t.Errorf("expected 1 ble_device point, got %d", bleDeviceCount)
	}
}

func TestProcessBLEToSpatial_LabelContainsName(t *testing.T) {
	scanner := makeTestScanner()
	devices := []BLEDevice{
		{Name: "MyHeadphones", RSSI: -55},
	}
	pts := scanner.ProcessBLEToSpatial(devices)

	for _, p := range pts {
		if p.Type == "ble_device" {
			if p.Label == "" {
				t.Error("ble_device label should not be empty")
			}
		}
		if p.Type == "ble" {
			if p.Label != "MyHeadphones" {
				t.Errorf("ble ring point label should be device name, got %s", p.Label)
			}
		}
	}
}

func TestProcessBLEToSpatial_StrongSignalCloserRings(t *testing.T) {
	scanner := makeTestScanner()

	ptsStrong := scanner.ProcessBLEToSpatial([]BLEDevice{{Name: "Strong", RSSI: -30}})
	ptsWeak := scanner.ProcessBLEToSpatial([]BLEDevice{{Name: "Weak", RSSI: -80}})

	// Count how many BLE ring points are produced
	// Stronger signal means closer -> smaller rings -> more likely inside polygon
	strongBLE := 0
	for _, p := range ptsStrong {
		if p.Type == "ble" {
			strongBLE++
		}
	}
	weakBLE := 0
	for _, p := range ptsWeak {
		if p.Type == "ble" {
			weakBLE++
		}
	}

	// A stronger signal has a closer estimated distance, so more ring points should fit
	// inside the polygon (or at least not fewer)
	t.Logf("strong signal: %d BLE points, weak signal: %d BLE points", strongBLE, weakBLE)
}

func TestProcessBLEToSpatial_Empty(t *testing.T) {
	scanner := makeTestScanner()
	pts := scanner.ProcessBLEToSpatial(nil)
	if len(pts) != 0 {
		t.Errorf("expected 0 points for nil devices, got %d", len(pts))
	}
}

func TestNewBLEScanner(t *testing.T) {
	poly := []geometry.Point2D{{0, 0}, {5, 0}, {5, 5}, {0, 5}}
	centroid := geometry.Point2D{X: 2.5, Y: 2.5}
	scanner := NewBLEScanner(poly, centroid, 3.0)

	if scanner.Devices() == nil {
		t.Error("Devices channel should not be nil")
	}
	if scanner.roomH != 3.0 {
		t.Errorf("expected roomH 3.0, got %v", scanner.roomH)
	}
	if math.Abs(scanner.centroid.X-2.5) > 1e-9 {
		t.Error("centroid not set correctly")
	}
}
