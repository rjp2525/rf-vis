package csi

import "time"

type CSISource interface {
	Start() error
	Samples() <-chan []CSISample
	Close()
	Mode() string
}

type CSISample struct {
	Timestamp    time.Time
	TxMAC        string
	RxMAC        string
	RSSI         int
	SSID         string
	Channel      int
	Bandwidth    int
	NumSub       int
	Subcarriers  []complex128
	Amplitudes   []float64
	Phases       []float64
	AntennaIndex int
}
