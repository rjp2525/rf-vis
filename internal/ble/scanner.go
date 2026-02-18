package ble

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"os/exec"
	"time"

	"github.com/rjp2525/rf-viz/internal/geometry"
	"github.com/rjp2525/rf-viz/internal/spatial"
)

type BLEDevice struct {
	Name         string   `json:"name"`
	UUID         string   `json:"uuid"`
	RSSI         int      `json:"rssi"`
	TxPower      *int     `json:"txPower"`
	Services     []string `json:"services"`
	Manufacturer *string  `json:"manufacturer"`
}

type BLEScanner struct {
	ch          chan []BLEDevice
	stop        chan struct{}
	swiftBinary string
	polygon     []geometry.Point2D
	centroid    geometry.Point2D
	roomH       float64
}

func NewBLEScanner(polygon []geometry.Point2D, centroid geometry.Point2D, roomH float64) *BLEScanner {
	return &BLEScanner{
		ch:       make(chan []BLEDevice, 20),
		stop:     make(chan struct{}),
		polygon:  polygon,
		centroid: centroid,
		roomH:    roomH,
	}
}

func (b *BLEScanner) Start() error {
	swiftSrc := "swift/ble_scan.swift"
	swiftBin := "/tmp/ble_scan"

	if info, err := os.Stat(swiftBin); err == nil && info.ModTime().After(time.Now().Add(-24*time.Hour)) {
		b.swiftBinary = swiftBin
	} else {
		if _, err := os.Stat(swiftSrc); os.IsNotExist(err) {
			return fmt.Errorf("swift/ble_scan.swift not found")
		}
		log.Println("   Compiling BLE scanner...")
		cmd := exec.Command("swiftc", swiftSrc, "-o", swiftBin, "-framework", "CoreBluetooth", "-framework", "Foundation")
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("BLE swift compile failed: %w", err)
		}
		b.swiftBinary = swiftBin
	}

	go b.scanLoop()
	return nil
}

func (b *BLEScanner) scanLoop() {
	for {
		select {
		case <-b.stop:
			return
		default:
		}

		out, err := exec.Command(b.swiftBinary).Output()
		if err != nil {
			time.Sleep(5 * time.Second)
			continue
		}

		var devices []BLEDevice
		if err := json.Unmarshal(out, &devices); err != nil || len(devices) == 0 {
			time.Sleep(5 * time.Second)
			continue
		}

		select {
		case b.ch <- devices:
		default:
		}

		time.Sleep(5 * time.Second)
	}
}

func (b *BLEScanner) Devices() <-chan []BLEDevice { return b.ch }

func (b *BLEScanner) Close() { close(b.stop) }

func (b *BLEScanner) ProcessBLEToSpatial(devices []BLEDevice) []spatial.SpatialPoint {
	var pts []spatial.SpatialPoint

	for i, dev := range devices {
		txPower := -59.0
		if dev.TxPower != nil {
			txPower = float64(*dev.TxPower)
		}
		n := 2.0
		dist := math.Pow(10, (txPower-float64(dev.RSSI))/(10*n))
		dist = min(dist, 10.0)

		frac := float64(i) / max(1, float64(len(devices)))
		pp := geometry.PerimeterPoint(b.polygon, frac)
		dx := b.centroid.X - pp.X
		dy := b.centroid.Y - pp.Y
		d := math.Sqrt(dx*dx + dy*dy)
		if d > 0 {
			pp.X += 0.3 * dx / d
			pp.Y += 0.3 * dy / d
		}

		intensity := max(0.2, min(1.0, 1.0-dist/10.0))

		numRings := 3
		ptsPerRing := 16
		for ring := 1; ring <= numRings; ring++ {
			r := dist * float64(ring) / float64(numRings)
			ringIntensity := intensity * (1.0 - float64(ring-1)*0.2)
			for j := range ptsPerRing {
				theta := float64(j) * (2 * math.Pi / float64(ptsPerRing))
				x := pp.X + r*math.Cos(theta)
				y := pp.Y + r*math.Sin(theta)
				if geometry.PointInPolygon(geometry.Point2D{X: x, Y: y}, b.polygon) {
					pts = append(pts, spatial.SpatialPoint{
						X: x, Y: y, Z: 1.0,
						Intensity: ringIntensity,
						Type:      "ble",
						Label:     dev.Name,
					})
				}
			}
		}

		pts = append(pts, spatial.SpatialPoint{
			X: pp.X, Y: pp.Y, Z: 1.5,
			Intensity: 1.0,
			Type:      "ble_device",
			Label:     fmt.Sprintf("%s (%ddBm, ~%.1fm)", dev.Name, dev.RSSI, dist),
		})
	}

	return pts
}
