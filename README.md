# rf-viz

Experimental real-time 3D visualization of WiFi and Bluetooth RF signals in indoor spaces.

Captures WiFi CSI (Channel State Information), RSSI signal strength, and Bluetooth Low Energy data from nearby access points and devices, then renders a live 3D point cloud in a browser via WebSocket.

<p align="center">
    <img src=".github/screenshot.png" />
</p>

## Research Context

This project explores using commodity WiFi signals for spatial sensing, inspired by several lines of research:

- **WiFi CSI Imaging** — Using channel state information subcarrier phase/amplitude to estimate multipath geometry and reconstruct indoor environments
- **LatentCSI** — Learning latent representations from CSI data for human activity recognition and spatial mapping
- **CSI2PC** — Generating 3D point clouds from WiFi CSI measurements
- **Mostofi Lab (UCSB)** — Pioneering work on seeing through walls with WiFi, RF-based imaging, and occupancy estimation
- **BLE Spatial Sensing** — Inspired by [HackingDave/btrpa-scan](https://github.com/HackingDave/btrpa-scan), ported to Go/Swift for BLE device proximity mapping

## Architecture

```
cmd/rf-viz/main.go         CLI entrypoint, flag parsing, server startup
internal/
  csi/                      WiFi signal sources (ESP32, Nexmon, macOS, Linux)
  ble/                      Bluetooth Low Energy scanner
  spatial/                  Signal processing: CSI/RSSI to 3D spatial points
  geometry/                 2D polygon math (point-in-polygon, perimeter, etc.)
  server/                   WebSocket handler, HTTP wiring
swift/                      macOS CoreWLAN + CoreBluetooth helpers
web/static/                 Three.js 3D visualization frontend
```

## Hardware Support

| Mode | Platform | Hardware | Data |
|------|----------|----------|------|
| `auto` | Any | Auto-detect | Best available |
| `esp32` | macOS/Linux | ESP32 via USB serial | Full CSI (subcarrier-level) |
| `nexmon` | Linux | RPi + Broadcom (Nexmon) | Full CSI via UDP |
| `rssi` | macOS | Built-in WiFi (CoreWLAN) | RSSI + synthetic CSI |
| `rssi` | Linux | Built-in WiFi (`iw scan`) | RSSI + synthetic CSI |

BLE scanning is enabled by default on macOS (requires CoreBluetooth).

## Quick Start

```bash
# Build
make build

# Run (auto-detect mode)
make run

# Or run directly with options
go run ./cmd/rf-viz -mode auto -room-w 5 -room-l 4

# Use a custom room polygon
go run ./cmd/rf-viz -room-file examples/room.json

# Open the visualization
open http://localhost:2080
```

### macOS Setup

For full AP scanning, enable Location Services for Terminal:
**System Settings > Privacy & Security > Location Services > Terminal**

### Compile Swift Helpers

```bash
make swift
```

## Testing

```bash
# Run all tests
make test

# Verbose output
make test-v

# Run with coverage report
make test-cover
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-mode` | `auto` | Source: `auto`, `esp32`, `nexmon`, `rssi` |
| `-iface` | `wlan0` | WiFi interface (Linux) |
| `-serial` | `/dev/tty.usbserial-0001` | ESP32 serial port |
| `-room-w` | `5.0` | Room width in meters |
| `-room-l` | `4.0` | Room length in meters |
| `-room-h` | `2.8` | Room height in meters |
| `-room-file` | | Path to room polygon JSON |
| `-ble` | `true` (macOS) | Enable BLE scanning |

## References

- [Tom's Hardware: Wi-Fi signals can now create accurate images of a room with the help of pre-trained AI](https://www.tomshardware.com/tech-industry/wi-fi-signals-can-now-create-accurate-images-of-a-room-with-the-help-of-pre-trained-ai-latentcsi-leverages-stable-diffusion-3-to-turn-wi-fi-data-into-a-digital-paintbrush)
- [Toronto University - Structure from WiFi (SfW): RSSI-based Geometric Mapping of Indoor Environments](https://arxiv.org/html/2403.02235v1) (Junseo Kim, Jill Aghyourli Zalat, Yeganeh Bahoo, and Sajad Saeedi)
- [TechGrid - WiFi Heat Map: A Complete Guide for Better Coverage](https://techgrid.com/blog/wifi-heatmaps-guide)
- [DDRC - WiFi routers can see people through walls. Here’s how it works](https://ddrc.uk/wifi-routers-can-see-people-through-walls-heres-how-it-works/)
- [UC Santa Barbara - WiFi Can Read Through Walls!](https://web.ece.ucsb.edu/~ymostofi/WiFiReadingThroughWall)
- [LinusTechTips - Putting the "eye" into WiFi - Wireless routers used to map a room's occupants](https://linustechtips.com/topic/1482356-putting-the-eye-into-wifi-wireless-routers-used-to-map-a-rooms-occupants/)
- [Dave Kennedy's Python based btrpa-scan](https://github.com/HackingDave/btrpa-scan)
