package csi

import (
	"encoding/binary"
	"math"
	"math/cmplx"
	"testing"
)

func buildNexmonPacket(mac [6]byte, coreStream uint16, subcarriers [][2]int16) []byte {
	// Header: magic(4) + mac(6) + 2 bytes padding + coreStream(2) + 4 bytes padding = 18 bytes
	buf := make([]byte, 18+len(subcarriers)*4)

	// Magic number
	binary.LittleEndian.PutUint32(buf[0:4], 0x11111111)

	// MAC address
	copy(buf[4:10], mac[:])

	// Core/stream at offset 12
	binary.LittleEndian.PutUint16(buf[12:14], coreStream)

	// CSI data starting at offset 18
	for i, sc := range subcarriers {
		off := 18 + i*4
		binary.LittleEndian.PutUint16(buf[off:off+2], uint16(sc[0]))   // real
		binary.LittleEndian.PutUint16(buf[off+2:off+4], uint16(sc[1])) // imag
	}

	return buf
}

func TestParseNexmonPacket_Valid(t *testing.T) {
	mac := [6]byte{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF}
	subs := [][2]int16{{100, 200}, {300, -100}}
	pkt := buildNexmonPacket(mac, 0x03, subs)

	sample := parseNexmonPacket(pkt)
	if sample == nil {
		t.Fatal("expected non-nil sample")
	}

	if sample.TxMAC != "AA:BB:CC:DD:EE:FF" {
		t.Errorf("expected MAC AA:BB:CC:DD:EE:FF, got %s", sample.TxMAC)
	}
	if sample.AntennaIndex != 3 {
		t.Errorf("expected antenna index 3, got %d", sample.AntennaIndex)
	}
	if sample.NumSub != 2 {
		t.Errorf("expected 2 subcarriers, got %d", sample.NumSub)
	}
}

func TestParseNexmonPacket_SubcarrierValues(t *testing.T) {
	mac := [6]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}
	subs := [][2]int16{{100, 50}}
	pkt := buildNexmonPacket(mac, 0, subs)

	sample := parseNexmonPacket(pkt)
	if sample == nil {
		t.Fatal("expected non-nil sample")
	}

	// re=100, im=50
	expectedC := complex(100.0, 50.0)
	if sample.Subcarriers[0] != expectedC {
		t.Errorf("expected %v, got %v", expectedC, sample.Subcarriers[0])
	}
	if sample.Amplitudes[0] != cmplx.Abs(expectedC) {
		t.Errorf("amplitude mismatch")
	}
	if sample.Phases[0] != cmplx.Phase(expectedC) {
		t.Errorf("phase mismatch")
	}
}

func TestParseNexmonPacket_WrongMagic(t *testing.T) {
	pkt := make([]byte, 22)
	binary.LittleEndian.PutUint32(pkt[0:4], 0xDEADBEEF)
	sample := parseNexmonPacket(pkt)
	if sample != nil {
		t.Error("wrong magic should return nil")
	}
}

func TestParseNexmonPacket_TooShort(t *testing.T) {
	pkt := make([]byte, 10)
	sample := parseNexmonPacket(pkt)
	if sample != nil {
		t.Error("short packet should return nil")
	}
}

func TestParseNexmonPacket_HeaderOnly(t *testing.T) {
	// Packet with just the 18-byte header, no CSI data
	mac := [6]byte{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF}
	pkt := buildNexmonPacket(mac, 0, nil)

	sample := parseNexmonPacket(pkt)
	if sample == nil {
		t.Fatal("header-only packet should still parse")
	}
	if sample.NumSub != 0 {
		t.Errorf("expected 0 subcarriers, got %d", sample.NumSub)
	}
}

func TestParseNexmonPacket_NegativeValues(t *testing.T) {
	mac := [6]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}
	subs := [][2]int16{{-500, -300}}
	pkt := buildNexmonPacket(mac, 0, subs)

	sample := parseNexmonPacket(pkt)
	if sample == nil {
		t.Fatal("expected non-nil sample")
	}

	if real(sample.Subcarriers[0]) != -500 || imag(sample.Subcarriers[0]) != -300 {
		t.Errorf("expected (-500-300i), got %v", sample.Subcarriers[0])
	}
	if math.IsNaN(sample.Amplitudes[0]) {
		t.Error("amplitude should not be NaN")
	}
}

func TestParseNexmonPacket_AntennaIndexMask(t *testing.T) {
	mac := [6]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06}
	// coreStream=0xFF -> antenna index should be 7 (0x07 mask)
	pkt := buildNexmonPacket(mac, 0xFF, nil)

	sample := parseNexmonPacket(pkt)
	if sample == nil {
		t.Fatal("expected non-nil sample")
	}
	if sample.AntennaIndex != 7 {
		t.Errorf("expected antenna index 7, got %d", sample.AntennaIndex)
	}
}

func TestNexmonReader_Mode(t *testing.T) {
	r := NewNexmonReader()
	if r.Mode() != "nexmon-csi" {
		t.Errorf("expected mode nexmon-csi, got %s", r.Mode())
	}
}

func TestNexmonReader_Channels(t *testing.T) {
	r := NewNexmonReader()
	if r.Samples() == nil {
		t.Error("Samples channel should not be nil")
	}
}
