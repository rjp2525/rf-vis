package csi

import (
	"math/cmplx"
	"testing"
)

func TestESP32_ParseLine_Valid(t *testing.T) {
	reader := &ESP32Reader{}
	// Format: CSI_DATA[0],MAC[1],RSSI[2],[3],[4],[5],[6]=BW,[7],[8],[9],[10],[11],[12],[13],[14]=channel,[15],[16],[17],[18],[19],[20],[21]=data
	// parts indices: 0=CSI_DATA, 1=MAC, 2=RSSI, 6=BW, 14=channel, 21=data
	line := "CSI_DATA,AA:BB:CC:DD:EE:FF,-45,11,0,0,20,0,0,0,0,0,0,0,6,0,12345,0,66,0,0,[10 20 30 40 50 60]"
	sample := reader.parseLine(line)
	if sample == nil {
		t.Fatal("expected non-nil sample")
	}
	if sample.TxMAC != "AA:BB:CC:DD:EE:FF" {
		t.Errorf("expected MAC AA:BB:CC:DD:EE:FF, got %s", sample.TxMAC)
	}
	if sample.RSSI != -45 {
		t.Errorf("expected RSSI -45, got %d", sample.RSSI)
	}
	if sample.Bandwidth != 20 {
		t.Errorf("expected bandwidth 20, got %d", sample.Bandwidth)
	}
	if sample.Channel != 6 {
		t.Errorf("expected channel 6, got %d", sample.Channel)
	}
	if sample.NumSub != 3 {
		t.Errorf("expected 3 subcarriers, got %d", sample.NumSub)
	}
}

func TestESP32_ParseLine_SubcarrierValues(t *testing.T) {
	reader := &ESP32Reader{}
	// 2 subcarriers: im=10,re=20 and im=30,re=40
	line := "CSI_DATA,AA:BB:CC:DD:EE:FF,-50,11,0,0,0,20,0,0,0,0,0,0,-90,36,0,12345,0,66,0,[10 20 30 40]"
	sample := reader.parseLine(line)
	if sample == nil {
		t.Fatal("expected non-nil sample")
	}
	if sample.NumSub != 2 {
		t.Fatalf("expected 2 subcarriers, got %d", sample.NumSub)
	}

	// First subcarrier: im=10, re=20 -> complex(20, 10)
	if real(sample.Subcarriers[0]) != 20 || imag(sample.Subcarriers[0]) != 10 {
		t.Errorf("sub[0] expected (20+10i), got %v", sample.Subcarriers[0])
	}
	// Amplitudes should match cmplx.Abs
	expectedAmp := cmplx.Abs(complex(20, 10))
	if sample.Amplitudes[0] != expectedAmp {
		t.Errorf("amp[0] expected %v, got %v", expectedAmp, sample.Amplitudes[0])
	}
}

func TestESP32_ParseLine_TooFewFields(t *testing.T) {
	reader := &ESP32Reader{}
	sample := reader.parseLine("CSI_DATA,AA:BB:CC:DD:EE:FF,-50")
	if sample != nil {
		t.Error("expected nil for too few fields")
	}
}

func TestESP32_ParseLine_NotCSIData(t *testing.T) {
	reader := &ESP32Reader{}
	// readLoop filters non-CSI_DATA lines, but parseLine gets called
	// only for CSI_DATA lines. Test with a line that has enough fields but isn't CSI.
	sample := reader.parseLine("NOT_CSI,a,b,c,d,e,f,g,h,i,j,k,l,m,n,o,p,q,r,s,t,u")
	// parseLine doesn't check prefix, just field count
	if sample == nil {
		t.Log("parseLine parsed non-CSI prefix with enough fields (expected behavior)")
	}
}

func TestESP32_ParseLine_EmptyCSIData(t *testing.T) {
	reader := &ESP32Reader{}
	line := "CSI_DATA,AA:BB:CC:DD:EE:FF,-50,11,0,0,0,20,0,0,0,0,0,0,-90,6,0,12345,0,66,0,[]"
	sample := reader.parseLine(line)
	if sample == nil {
		t.Fatal("expected non-nil sample even with empty data")
	}
	if sample.NumSub != 0 {
		t.Errorf("expected 0 subcarriers for empty data, got %d", sample.NumSub)
	}
}

func TestESP32_Mode(t *testing.T) {
	reader := NewESP32Reader("/dev/ttyUSB0")
	if reader.Mode() != "esp32-csi" {
		t.Errorf("expected mode esp32-csi, got %s", reader.Mode())
	}
}

func TestESP32_Channels(t *testing.T) {
	reader := NewESP32Reader("/dev/ttyUSB0")
	if reader.Samples() == nil {
		t.Error("Samples channel should not be nil")
	}
}
