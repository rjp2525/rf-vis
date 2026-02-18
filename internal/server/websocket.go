package server

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rjp2525/rf-viz/internal/ble"
	"github.com/rjp2525/rf-viz/internal/csi"
	"github.com/rjp2525/rf-viz/internal/spatial"
)

var wsUpgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

func HandleWS(source csi.CSISource, proc *spatial.SignalProcessor, bounds spatial.RoomBounds, bleScan *ble.BLEScanner) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := wsUpgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("ws upgrade: %v", err)
			return
		}
		defer conn.Close()

		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()

		log.Println("Client connected")

		var mu sync.Mutex
		var latest []csi.CSISample
		var latestBLE []ble.BLEDevice

		go func() {
			for samples := range source.Samples() {
				mu.Lock()
				latest = samples
				mu.Unlock()
			}
		}()

		if bleScan != nil {
			go func() {
				for devices := range bleScan.Devices() {
					mu.Lock()
					latestBLE = devices
					mu.Unlock()
				}
			}()
		}

		for range ticker.C {
			mu.Lock()
			s := latest
			bleDevices := latestBLE
			mu.Unlock()

			if len(s) == 0 {
				continue
			}

			points := proc.ProcessToSpatial(s)

			bleCount := 0
			if bleScan != nil && len(bleDevices) > 0 {
				blePoints := bleScan.ProcessBLEToSpatial(bleDevices)
				points = append(points, blePoints...)
				bleCount = len(bleDevices)
			}

			frame := spatial.RoomFrame{
				Timestamp:  time.Now().UnixMilli(),
				Points:     points,
				RoomBounds: bounds,
				APCount:    len(s),
				BLECount:   bleCount,
				CSIMetadata: spatial.CSIMeta{
					Mode:           source.Mode(),
					NumSubcarriers: totalSubcarriers(s),
					SampleRate:     5,
					SNR:            estSNR(s),
				},
			}

			data, _ := json.Marshal(frame)
			if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		}
	}
}

func totalSubcarriers(samples []csi.CSISample) int {
	t := 0
	for _, s := range samples {
		t += s.NumSub
	}
	return t
}

func estSNR(samples []csi.CSISample) float64 {
	if len(samples) == 0 {
		return 0
	}
	sum := 0.0
	for _, s := range samples {
		sum += float64(s.RSSI)
	}
	return sum/float64(len(samples)) + 95
}
