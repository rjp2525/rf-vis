package csi

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type MacOSScanner struct {
	ch           chan []CSISample
	stop         chan struct{}
	swiftBinary  string
	scanStrategy string
}

func NewMacOSScanner() *MacOSScanner {
	return &MacOSScanner{
		ch:   make(chan []CSISample, 50),
		stop: make(chan struct{}),
	}
}

func (m *MacOSScanner) Mode() string { return "macos-" + m.scanStrategy }

func (m *MacOSScanner) Start() error {
	// Try to compile CoreWLAN Swift helper (best - full AP scan)
	if m.tryBuildSwiftHelper() {
		m.scanStrategy = "corewlan"
		log.Println("   Using CoreWLAN scanner (full AP scan)")
		log.Println("   If scan returns 0 APs: enable Location Services for Terminal")
		log.Println("      System Settings > Privacy & Security > Location Services > Terminal")
		go m.scanLoopCoreWLAN()
		return nil
	}

	// system_profiler SPAirPortDataType (current network + details)
	if _, err := exec.Command("system_profiler", "SPAirPortDataType", "-detailLevel", "basic").Output(); err == nil {
		m.scanStrategy = "sysprofiler"
		log.Println("   Using system_profiler (current network only)")
		go m.scanLoopSystemProfiler()
		return nil
	}

	// ipconfig getsummary (minimal - RSSI + SSID of current connection)
	m.scanStrategy = "ipconfig"
	log.Println("   Using ipconfig getsummary (current network only)")
	go m.scanLoopIPConfig()
	return nil
}

func (m *MacOSScanner) tryBuildSwiftHelper() bool {
	swiftSrc := "swift/wifi_scan.swift"
	swiftBin := "/tmp/wifi_scan"

	if info, err := os.Stat(swiftBin); err == nil && info.ModTime().After(time.Now().Add(-24*time.Hour)) {
		m.swiftBinary = swiftBin
		return true
	}

	if _, err := os.Stat(swiftSrc); os.IsNotExist(err) {
		log.Println("   swift/wifi_scan.swift not found — skipping CoreWLAN")
		return false
	}

	log.Println("   Compiling CoreWLAN scanner...")
	cmd := exec.Command("swiftc", swiftSrc, "-o", swiftBin, "-framework", "CoreWLAN", "-framework", "Foundation")
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Printf("   Swift compile failed: %v", err)
		return false
	}

	m.swiftBinary = swiftBin
	return true
}

type swiftAPInfo struct {
	SSID    string `json:"ssid"`
	BSSID   string `json:"bssid"`
	RSSI    int    `json:"rssi"`
	Channel int    `json:"channel"`
	Band    string `json:"band"`
	Noise   int    `json:"noise"`
}

func (m *MacOSScanner) scanLoopCoreWLAN() {
	for {
		select {
		case <-m.stop:
			return
		default:
		}

		out, err := exec.Command(m.swiftBinary).Output()
		if err != nil {
			time.Sleep(3 * time.Second)
			continue
		}

		var aps []swiftAPInfo
		if err := json.Unmarshal(out, &aps); err != nil || len(aps) == 0 {
			time.Sleep(3 * time.Second)
			continue
		}

		var samples []CSISample
		for i, ap := range aps {
			mac := ap.BSSID
			if mac == "" || mac == "unknown" {
				mac = fmt.Sprintf("ap-%s-ch%d-%d", ap.Band, ap.Channel, i)
			}
			s := makeSampleFromRSSI(mac, ap.SSID, ap.RSSI, ap.Channel)
			samples = append(samples, s)
		}

		if len(samples) > 0 {
			select {
			case m.ch <- samples:
			default:
			}
		}

		time.Sleep(3 * time.Second)
	}
}

func (m *MacOSScanner) scanLoopSystemProfiler() {
	for {
		select {
		case <-m.stop:
			return
		default:
		}

		out, err := exec.Command("system_profiler", "SPAirPortDataType").Output()
		if err != nil {
			time.Sleep(5 * time.Second)
			continue
		}

		samples := m.parseSystemProfiler(string(out))
		if len(samples) > 0 {
			select {
			case m.ch <- samples:
			default:
			}
		}

		time.Sleep(4 * time.Second)
	}
}

func (m *MacOSScanner) parseSystemProfiler(output string) []CSISample {
	var samples []CSISample

	var currentSSID, currentBSSID string
	var currentRSSI, currentChannel int
	inNetwork := false

	for line := range strings.SplitSeq(output, "\n") {
		trimmed := strings.TrimSpace(line)

		if strings.HasSuffix(trimmed, ":") && !strings.Contains(trimmed, "Information") &&
			!strings.Contains(trimmed, "Interfaces") && !strings.Contains(trimmed, "Software") &&
			!strings.Contains(trimmed, "Type") && !strings.Contains(trimmed, "Status") &&
			!strings.Contains(trimmed, "spairport") {

			if inNetwork && currentBSSID != "" {
				samples = append(samples, makeSampleFromRSSI(currentBSSID, currentSSID, currentRSSI, currentChannel))
			}

			currentSSID = strings.TrimSuffix(trimmed, ":")
			currentBSSID = ""
			currentRSSI = 0
			currentChannel = 0
			inNetwork = true
		}

		if inNetwork {
			if val, ok := strings.CutPrefix(trimmed, "BSSID:"); ok {
				currentBSSID = strings.TrimSpace(val)
			}
			if val, ok := strings.CutPrefix(trimmed, "Channel:"); ok {
				currentChannel, _ = strconv.Atoi(strings.Split(strings.TrimSpace(val), ",")[0])
			}
			if val, ok := strings.CutPrefix(trimmed, "Signal / Noise:"); ok {
				parts := strings.Split(strings.TrimSpace(val), "/")
				if len(parts) >= 2 {
					sigStr := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(parts[0]), "dBm"))
					currentRSSI, _ = strconv.Atoi(sigStr)
				}
			}
		}
	}

	if inNetwork && currentBSSID != "" {
		samples = append(samples, makeSampleFromRSSI(currentBSSID, currentSSID, currentRSSI, currentChannel))
	}

	return samples
}

func (m *MacOSScanner) scanLoopIPConfig() {
	iface := "en0"
	if out, err := exec.Command("networksetup", "-listallhardwareports").Output(); err == nil {
		lines := strings.Split(string(out), "\n")
		for i, line := range lines {
			if strings.Contains(line, "Wi-Fi") && i+1 < len(lines) {
				if parts := strings.Fields(lines[i+1]); len(parts) >= 2 {
					iface = parts[1]
				}
			}
		}
	}

	for {
		select {
		case <-m.stop:
			return
		default:
		}

		out, err := exec.Command("ipconfig", "getsummary", iface).Output()
		if err != nil {
			time.Sleep(3 * time.Second)
			continue
		}

		sample := m.parseIPConfig(string(out))
		if sample != nil {
			select {
			case m.ch <- []CSISample{*sample}:
			default:
			}
		}

		time.Sleep(2 * time.Second)
	}
}

func (m *MacOSScanner) parseIPConfig(output string) *CSISample {
	var ssid, bssid string
	var rssi, channel int

	for line := range strings.SplitSeq(output, "\n") {
		line = strings.TrimSpace(line)
		if val, ok := strings.CutPrefix(line, "SSID : "); ok {
			ssid = val
		}
		if val, ok := strings.CutPrefix(line, "BSSID : "); ok {
			bssid = val
		}
		if val, ok := strings.CutPrefix(line, "RSSI : "); ok {
			rssi, _ = strconv.Atoi(val)
		}
		if val, ok := strings.CutPrefix(line, "Channel : "); ok {
			channel, _ = strconv.Atoi(strings.Split(val, ",")[0])
		}
	}

	if bssid == "" && ssid == "" {
		return nil
	}
	if bssid == "<redacted>" || ssid == "<redacted>" {
		log.Println("   macOS redacted WiFi info. Run: sudo ipconfig setverbose 1")
	}

	sample := makeSampleFromRSSI(bssid, ssid, rssi, channel)
	return &sample
}

func makeSampleFromRSSI(bssid, ssid string, rssi, channel int) CSISample {
	subs := SyntheticCSIFromRSSI(rssi)
	return CSISample{
		Timestamp:   time.Now(),
		TxMAC:       bssid,
		SSID:        ssid,
		RSSI:        rssi,
		Channel:     channel,
		Bandwidth:   20,
		NumSub:      len(subs),
		Subcarriers: subs,
	}
}

func (m *MacOSScanner) Samples() <-chan []CSISample { return m.ch }
func (m *MacOSScanner) Close()                      { close(m.stop) }
