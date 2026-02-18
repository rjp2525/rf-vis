package csi

import (
	"testing"
)

func TestLinuxScanner_ParseIWScan_Basic(t *testing.T) {
	scanner := &LinuxScanner{}
	output := `BSS aa:bb:cc:dd:ee:ff(on wlan0)
	signal: -45.00 dBm
	SSID: TestNetwork
	freq: 2412
BSS 11:22:33:44:55:66(on wlan0)
	signal: -70.00 dBm
	SSID: OtherNet
	freq: 5180
`
	samples := scanner.parseIWScan(output)
	if len(samples) != 2 {
		t.Fatalf("expected 2 samples, got %d", len(samples))
	}

	if samples[0].TxMAC != "aa:bb:cc:dd:ee:ff(on" {
		t.Errorf("unexpected MAC: %s", samples[0].TxMAC)
	}
	if samples[0].RSSI != -45 {
		t.Errorf("expected RSSI -45, got %d", samples[0].RSSI)
	}
	if samples[0].SSID != "TestNetwork" {
		t.Errorf("expected SSID TestNetwork, got %s", samples[0].SSID)
	}
	if samples[0].Channel != 1 {
		t.Errorf("expected channel 1 for 2412MHz, got %d", samples[0].Channel)
	}

	if samples[1].RSSI != -70 {
		t.Errorf("expected RSSI -70, got %d", samples[1].RSSI)
	}
	if samples[1].Channel != 36 {
		t.Errorf("expected channel 36 for 5180MHz, got %d", samples[1].Channel)
	}
}

func TestLinuxScanner_ParseIWScan_Empty(t *testing.T) {
	scanner := &LinuxScanner{}
	samples := scanner.parseIWScan("")
	if len(samples) != 0 {
		t.Errorf("expected 0 samples for empty input, got %d", len(samples))
	}
}

func TestLinuxScanner_ParseIWScan_NoSignal(t *testing.T) {
	scanner := &LinuxScanner{}
	output := `BSS aa:bb:cc:dd:ee:ff(on wlan0)
	SSID: TestNetwork
`
	samples := scanner.parseIWScan(output)
	if len(samples) != 1 {
		t.Fatalf("expected 1 sample, got %d", len(samples))
	}
	// RSSI defaults to 0 when not parsed
	if samples[0].RSSI != 0 {
		t.Errorf("expected RSSI 0, got %d", samples[0].RSSI)
	}
}

func TestLinuxScanner_ParseIWScan_SyntheticCSI(t *testing.T) {
	scanner := &LinuxScanner{}
	output := `BSS aa:bb:cc:dd:ee:ff(on wlan0)
	signal: -50.00 dBm
	SSID: Test
	freq: 5200
`
	samples := scanner.parseIWScan(output)
	if len(samples) != 1 {
		t.Fatalf("expected 1 sample, got %d", len(samples))
	}
	// Should have synthetic CSI subcarriers
	if len(samples[0].Subcarriers) != 30 {
		t.Errorf("expected 30 synthetic subcarriers, got %d", len(samples[0].Subcarriers))
	}
	if samples[0].NumSub != 30 {
		t.Errorf("expected NumSub 30, got %d", samples[0].NumSub)
	}
}

func TestLinuxScanner_ParseIWScan_5GHzChannel(t *testing.T) {
	scanner := &LinuxScanner{}
	output := `BSS aa:bb:cc:dd:ee:ff(on wlan0)
	signal: -60.00 dBm
	SSID: FiveG
	freq: 5745
`
	samples := scanner.parseIWScan(output)
	if len(samples) != 1 {
		t.Fatalf("expected 1 sample, got %d", len(samples))
	}
	// 5745 -> (5745-5000)/5 = 149
	if samples[0].Channel != 149 {
		t.Errorf("expected channel 149 for 5745MHz, got %d", samples[0].Channel)
	}
}

func TestLinuxScanner_ParseIWScan_2GHzChannel(t *testing.T) {
	scanner := &LinuxScanner{}
	output := `BSS aa:bb:cc:dd:ee:ff(on wlan0)
	signal: -55.00 dBm
	SSID: TwoG
	freq: 2437
`
	samples := scanner.parseIWScan(output)
	if len(samples) != 1 {
		t.Fatalf("expected 1 sample, got %d", len(samples))
	}
	// 2437 -> (2437-2407)/5 = 6
	if samples[0].Channel != 6 {
		t.Errorf("expected channel 6 for 2437MHz, got %d", samples[0].Channel)
	}
}

func TestLinuxScanner_ParseIWScan_MultipleAPs(t *testing.T) {
	scanner := &LinuxScanner{}
	output := `BSS aa:bb:cc:dd:ee:01(on wlan0)
	signal: -30.00 dBm
	SSID: AP1
	freq: 2412
BSS aa:bb:cc:dd:ee:02(on wlan0)
	signal: -40.00 dBm
	SSID: AP2
	freq: 2437
BSS aa:bb:cc:dd:ee:03(on wlan0)
	signal: -50.00 dBm
	SSID: AP3
	freq: 5180
`
	samples := scanner.parseIWScan(output)
	if len(samples) != 3 {
		t.Fatalf("expected 3 samples, got %d", len(samples))
	}

	ssids := []string{"AP1", "AP2", "AP3"}
	for i, expected := range ssids {
		if samples[i].SSID != expected {
			t.Errorf("sample %d: expected SSID %s, got %s", i, expected, samples[i].SSID)
		}
	}
}

func TestLinuxScanner_Mode(t *testing.T) {
	scanner := NewLinuxScanner("wlan0")
	if scanner.Mode() != "linux-rssi" {
		t.Errorf("expected mode linux-rssi, got %s", scanner.Mode())
	}
}

func TestLinuxScanner_Channels(t *testing.T) {
	scanner := NewLinuxScanner("wlan0")
	if scanner.Samples() == nil {
		t.Error("Samples channel should not be nil")
	}
}
