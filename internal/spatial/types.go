package spatial

import "github.com/rjp2525/rf-viz/internal/geometry"

type SpatialPoint struct {
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	Z         float64 `json:"z"`
	Intensity float64 `json:"intensity"`
	Type      string  `json:"type"`
	Velocity  float64 `json:"velocity"`
	Label     string  `json:"label,omitempty"`
}

type RoomFrame struct {
	Timestamp   int64          `json:"timestamp"`
	Points      []SpatialPoint `json:"points"`
	RoomBounds  RoomBounds     `json:"room_bounds"`
	Occupants   int            `json:"occupants"`
	CSIMetadata CSIMeta        `json:"csi_metadata"`
	APCount     int            `json:"ap_count"`
	BLECount    int            `json:"ble_count"`
}

type RoomBounds struct {
	Width   float64            `json:"width"`
	Length  float64            `json:"length"`
	Height  float64            `json:"height"`
	Polygon []geometry.Point2D `json:"polygon,omitempty"`
}

type CSIMeta struct {
	Mode           string  `json:"mode"`
	NumAntennas    int     `json:"num_antennas"`
	NumSubcarriers int     `json:"num_subcarriers"`
	SampleRate     float64 `json:"sample_rate_hz"`
	SNR            float64 `json:"snr_db"`
}
