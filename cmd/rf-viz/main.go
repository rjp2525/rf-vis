package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"runtime"

	"github.com/rjp2525/rf-viz/internal/ble"
	"github.com/rjp2525/rf-viz/internal/csi"
	"github.com/rjp2525/rf-viz/internal/geometry"
	"github.com/rjp2525/rf-viz/internal/server"
	"github.com/rjp2525/rf-viz/internal/spatial"
)

func main() {
	mode := flag.String("mode", "auto", "Source: auto|esp32|nexmon|rssi")
	iface := flag.String("iface", "wlan0", "WiFi interface (Linux)")
	serial := flag.String("serial", "/dev/tty.usbserial-0001", "ESP32 serial port")
	roomW := flag.Float64("room-w", 5.0, "Room width (meters)")
	roomL := flag.Float64("room-l", 4.0, "Room length (meters)")
	roomH := flag.Float64("room-h", 2.8, "Room height (meters)")
	roomFile := flag.String("room-file", "", "Path to room polygon JSON file")
	enableBLE := flag.Bool("ble", runtime.GOOS == "darwin", "Enable BLE scanning (default true on macOS)")
	flag.Parse()

	var polygon []geometry.Point2D
	height := *roomH

	if *roomFile != "" {
		data, err := os.ReadFile(*roomFile)
		if err != nil {
			log.Fatalf("Failed to read room file: %v", err)
		}
		var rf struct {
			Polygon []geometry.Point2D `json:"polygon"`
			Height  float64            `json:"height"`
		}
		if err := json.Unmarshal(data, &rf); err != nil {
			log.Fatalf("Failed to parse room file: %v", err)
		}
		if len(rf.Polygon) < 3 {
			log.Fatalf("Room polygon must have at least 3 vertices")
		}
		polygon = rf.Polygon
		if rf.Height > 0 {
			height = rf.Height
		}
		bmin, bmax := geometry.BoundingBox(polygon)
		*roomW = bmax.X - bmin.X
		*roomL = bmax.Y - bmin.Y
		log.Printf("Loaded room polygon with %d vertices (%.1fm x %.1fm bbox)", len(polygon), *roomW, *roomL)
	}

	bounds := spatial.RoomBounds{Width: *roomW, Length: *roomL, Height: height, Polygon: polygon}
	proc := spatial.NewSignalProcessor(*roomW, *roomL, height, polygon)

	var source csi.CSISource

	switch *mode {
	case "esp32":
		source = csi.NewESP32Reader(*serial)
	case "nexmon":
		source = csi.NewNexmonReader()
	case "rssi":
		if runtime.GOOS == "darwin" {
			source = csi.NewMacOSScanner()
		} else {
			source = csi.NewLinuxScanner(*iface)
		}
	case "auto":
		for _, port := range []string{*serial, "/dev/tty.usbserial-0001", "/dev/tty.usbmodem*", "/dev/ttyUSB0"} {
			if _, err := os.Stat(port); err == nil {
				log.Printf("Found ESP32 at %s", port)
				source = csi.NewESP32Reader(port)
				break
			}
		}
		if source == nil {
			if runtime.GOOS == "darwin" {
				log.Println("macOS detected — using airport RSSI scanner")
				source = csi.NewMacOSScanner()
			} else {
				log.Println("Linux detected — using iw RSSI scanner")
				source = csi.NewLinuxScanner(*iface)
			}
		}
	default:
		log.Fatalf("Unknown mode: %s", *mode)
	}

	if err := source.Start(); err != nil {
		log.Fatalf("Failed to start %s: %v", source.Mode(), err)
	}
	defer source.Close()

	var bleScan *ble.BLEScanner
	if *enableBLE {
		bleScan = ble.NewBLEScanner(proc.Polygon, proc.Centroid, height)
		if err := bleScan.Start(); err != nil {
			log.Printf("BLE scanner disabled: %v", err)
			bleScan = nil
		} else {
			log.Println("BLE scanner enabled")
			defer bleScan.Close()
		}
	}

	http.HandleFunc("/ws", server.HandleWS(source, proc, bounds, bleScan))
	http.Handle("/", http.FileServer(http.Dir("./web/static")))

	addr := ":2080"
	fmt.Println("========================================")
	fmt.Println("  rf-viz")
	fmt.Println("========================================")
	fmt.Printf("  OS:      %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Printf("  Mode:    %s\n", source.Mode())
	if len(polygon) > 0 {
		fmt.Printf("  Room:    %d-vertex polygon, %.1fm high\n", len(polygon), height)
	} else {
		fmt.Printf("  Room:    %.1fm x %.1fm x %.1fm\n", *roomW, *roomL, height)
	}
	fmt.Printf("  Server:  http://localhost%s\n", addr)
	fmt.Println("========================================")

	log.Fatal(http.ListenAndServe(addr, nil))
}
