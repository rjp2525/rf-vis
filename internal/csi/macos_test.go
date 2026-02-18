package csi

import (
	"testing"
)

func TestMacOSScanner_ParseSystemProfiler_Basic(t *testing.T) {
	scanner := &MacOSScanner{}
	output := `Wi-Fi:

      Software Versions:
        CoreWLAN: 16.0

      Interfaces:
        en0:
          Card Type: Wi-Fi
          Status: Connected
          Current Network Information:
            MyNetwork:
              BSSID: aa:bb:cc:dd:ee:ff
              Channel: 36
              Signal / Noise: -45 dBm / -90 dBm
`
	samples := scanner.parseSystemProfiler(output)
	if len(samples) != 1 {
		t.Fatalf("expected 1 sample, got %d", len(samples))
	}
	if samples[0].TxMAC != "aa:bb:cc:dd:ee:ff" {
		t.Errorf("expected BSSID aa:bb:cc:dd:ee:ff, got %s", samples[0].TxMAC)
	}
	if samples[0].SSID != "MyNetwork" {
		t.Errorf("expected SSID MyNetwork, got %s", samples[0].SSID)
	}
	if samples[0].RSSI != -45 {
		t.Errorf("expected RSSI -45, got %d", samples[0].RSSI)
	}
	if samples[0].Channel != 36 {
		t.Errorf("expected channel 36, got %d", samples[0].Channel)
	}
}

func TestMacOSScanner_ParseSystemProfiler_Empty(t *testing.T) {
	scanner := &MacOSScanner{}
	samples := scanner.parseSystemProfiler("")
	if len(samples) != 0 {
		t.Errorf("expected 0 samples for empty input, got %d", len(samples))
	}
}

func TestMacOSScanner_ParseSystemProfiler_NoNetwork(t *testing.T) {
	scanner := &MacOSScanner{}
	output := `Wi-Fi:

      Software Versions:
        CoreWLAN: 16.0

      Interfaces:
        en0:
          Card Type: Wi-Fi
          Status: Disconnected
`
	samples := scanner.parseSystemProfiler(output)
	if len(samples) != 0 {
		t.Errorf("expected 0 samples for disconnected, got %d", len(samples))
	}
}

func TestMacOSScanner_ParseSystemProfiler_MultipleNetworks(t *testing.T) {
	scanner := &MacOSScanner{}
	output := `Wi-Fi:
      Interfaces:
        en0:
          Current Network Information:
            Network1:
              BSSID: aa:bb:cc:dd:ee:01
              Channel: 1
              Signal / Noise: -40 dBm / -90 dBm
            Network2:
              BSSID: aa:bb:cc:dd:ee:02
              Channel: 6
              Signal / Noise: -55 dBm / -90 dBm
`
	samples := scanner.parseSystemProfiler(output)
	if len(samples) != 2 {
		t.Fatalf("expected 2 samples, got %d", len(samples))
	}
	if samples[0].SSID != "Network1" {
		t.Errorf("expected SSID Network1, got %s", samples[0].SSID)
	}
	if samples[1].SSID != "Network2" {
		t.Errorf("expected SSID Network2, got %s", samples[1].SSID)
	}
}

func TestMacOSScanner_ParseSystemProfiler_ChannelWithComma(t *testing.T) {
	scanner := &MacOSScanner{}
	output := `Wi-Fi:
      Interfaces:
        en0:
          Current Network Information:
            TestNet:
              BSSID: aa:bb:cc:dd:ee:ff
              Channel: 36,1
              Signal / Noise: -50 dBm / -90 dBm
`
	samples := scanner.parseSystemProfiler(output)
	if len(samples) != 1 {
		t.Fatalf("expected 1 sample, got %d", len(samples))
	}
	// Should parse first number before comma
	if samples[0].Channel != 36 {
		t.Errorf("expected channel 36, got %d", samples[0].Channel)
	}
}

func TestMacOSScanner_ParseIPConfig_Basic(t *testing.T) {
	scanner := &MacOSScanner{}
	output := `<dictionary> {
  SSID : MyWiFi
  BSSID : aa:bb:cc:dd:ee:ff
  RSSI : -52
  Channel : 44
}
`
	sample := scanner.parseIPConfig(output)
	if sample == nil {
		t.Fatal("expected non-nil sample")
	}
	if sample.SSID != "MyWiFi" {
		t.Errorf("expected SSID MyWiFi, got %s", sample.SSID)
	}
	if sample.TxMAC != "aa:bb:cc:dd:ee:ff" {
		t.Errorf("expected BSSID aa:bb:cc:dd:ee:ff, got %s", sample.TxMAC)
	}
	if sample.RSSI != -52 {
		t.Errorf("expected RSSI -52, got %d", sample.RSSI)
	}
	if sample.Channel != 44 {
		t.Errorf("expected channel 44, got %d", sample.Channel)
	}
}

func TestMacOSScanner_ParseIPConfig_Empty(t *testing.T) {
	scanner := &MacOSScanner{}
	sample := scanner.parseIPConfig("")
	if sample != nil {
		t.Error("expected nil for empty input")
	}
}

func TestMacOSScanner_ParseIPConfig_ChannelWithComma(t *testing.T) {
	scanner := &MacOSScanner{}
	output := `  SSID : Test
  BSSID : 11:22:33:44:55:66
  RSSI : -60
  Channel : 149,1
`
	sample := scanner.parseIPConfig(output)
	if sample == nil {
		t.Fatal("expected non-nil sample")
	}
	if sample.Channel != 149 {
		t.Errorf("expected channel 149, got %d", sample.Channel)
	}
}

func TestMacOSScanner_ParseIPConfig_NoBSSID(t *testing.T) {
	scanner := &MacOSScanner{}
	output := `  RSSI : -50
  Channel : 6
`
	sample := scanner.parseIPConfig(output)
	if sample != nil {
		t.Error("expected nil when no BSSID or SSID")
	}
}

func TestMacOSScanner_ParseIPConfig_HasSyntheticCSI(t *testing.T) {
	scanner := &MacOSScanner{}
	output := `  SSID : Test
  BSSID : 11:22:33:44:55:66
  RSSI : -55
  Channel : 6
`
	sample := scanner.parseIPConfig(output)
	if sample == nil {
		t.Fatal("expected non-nil sample")
	}
	if len(sample.Subcarriers) != 30 {
		t.Errorf("expected 30 synthetic subcarriers, got %d", len(sample.Subcarriers))
	}
}

func TestMakeSampleFromRSSI(t *testing.T) {
	sample := makeSampleFromRSSI("aa:bb:cc:dd:ee:ff", "TestNet", -50, 36)
	if sample.TxMAC != "aa:bb:cc:dd:ee:ff" {
		t.Errorf("expected BSSID aa:bb:cc:dd:ee:ff, got %s", sample.TxMAC)
	}
	if sample.SSID != "TestNet" {
		t.Errorf("expected SSID TestNet, got %s", sample.SSID)
	}
	if sample.RSSI != -50 {
		t.Errorf("expected RSSI -50, got %d", sample.RSSI)
	}
	if sample.Channel != 36 {
		t.Errorf("expected channel 36, got %d", sample.Channel)
	}
	if sample.Bandwidth != 20 {
		t.Errorf("expected bandwidth 20, got %d", sample.Bandwidth)
	}
	if len(sample.Subcarriers) != 30 {
		t.Errorf("expected 30 subcarriers, got %d", len(sample.Subcarriers))
	}
	if sample.NumSub != 30 {
		t.Errorf("expected NumSub 30, got %d", sample.NumSub)
	}
}

func TestMacOSScanner_Mode(t *testing.T) {
	scanner := NewMacOSScanner()
	// Before Start, scanStrategy is empty
	mode := scanner.Mode()
	if mode != "macos-" {
		t.Errorf("expected mode 'macos-' before start, got %s", mode)
	}
}

func TestMacOSScanner_Channels(t *testing.T) {
	scanner := NewMacOSScanner()
	if scanner.Samples() == nil {
		t.Error("Samples channel should not be nil")
	}
}
