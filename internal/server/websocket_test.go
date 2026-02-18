package server

import (
	"testing"

	"github.com/rjp2525/rf-viz/internal/csi"
)

func TestTotalSubcarriers_Empty(t *testing.T) {
	result := totalSubcarriers(nil)
	if result != 0 {
		t.Errorf("expected 0, got %d", result)
	}
}

func TestTotalSubcarriers_Single(t *testing.T) {
	samples := []csi.CSISample{
		{NumSub: 30},
	}
	result := totalSubcarriers(samples)
	if result != 30 {
		t.Errorf("expected 30, got %d", result)
	}
}

func TestTotalSubcarriers_Multiple(t *testing.T) {
	samples := []csi.CSISample{
		{NumSub: 30},
		{NumSub: 64},
		{NumSub: 128},
	}
	result := totalSubcarriers(samples)
	if result != 222 {
		t.Errorf("expected 222, got %d", result)
	}
}

func TestEstSNR_Empty(t *testing.T) {
	result := estSNR(nil)
	if result != 0 {
		t.Errorf("expected 0, got %v", result)
	}
}

func TestEstSNR_Single(t *testing.T) {
	samples := []csi.CSISample{
		{RSSI: -50},
	}
	result := estSNR(samples)
	expected := -50.0 + 95.0
	if result != expected {
		t.Errorf("expected %v, got %v", expected, result)
	}
}

func TestEstSNR_Multiple(t *testing.T) {
	samples := []csi.CSISample{
		{RSSI: -40},
		{RSSI: -60},
	}
	result := estSNR(samples)
	// avg = (-40 + -60) / 2 = -50, SNR = -50 + 95 = 45
	if result != 45 {
		t.Errorf("expected 45, got %v", result)
	}
}

func TestEstSNR_StrongSignal(t *testing.T) {
	samples := []csi.CSISample{
		{RSSI: -20},
	}
	result := estSNR(samples)
	// -20 + 95 = 75
	if result != 75 {
		t.Errorf("expected 75, got %v", result)
	}
}

func TestEstSNR_WeakSignal(t *testing.T) {
	samples := []csi.CSISample{
		{RSSI: -95},
	}
	result := estSNR(samples)
	// -95 + 95 = 0
	if result != 0 {
		t.Errorf("expected 0, got %v", result)
	}
}

func TestTotalSubcarriers_ZeroNumSub(t *testing.T) {
	samples := []csi.CSISample{
		{NumSub: 0},
		{NumSub: 30},
	}
	result := totalSubcarriers(samples)
	if result != 30 {
		t.Errorf("expected 30, got %d", result)
	}
}
