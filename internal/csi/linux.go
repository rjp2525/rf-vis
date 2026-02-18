package csi

import (
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type LinuxScanner struct {
	iface string
	ch    chan []CSISample
	stop  chan struct{}
}

func NewLinuxScanner(iface string) *LinuxScanner {
	return &LinuxScanner{
		iface: iface,
		ch:    make(chan []CSISample, 50),
		stop:  make(chan struct{}),
	}
}

func (l *LinuxScanner) Mode() string { return "linux-rssi" }

func (l *LinuxScanner) Start() error {
	go l.scanLoop()
	return nil
}

func (l *LinuxScanner) scanLoop() {
	for {
		select {
		case <-l.stop:
			return
		default:
		}

		out, err := exec.Command("sudo", "iw", l.iface, "scan").Output()
		if err != nil {
			time.Sleep(5 * time.Second)
			continue
		}

		samples := l.parseIWScan(string(out))
		if len(samples) > 0 {
			select {
			case l.ch <- samples:
			default:
			}
		}
		time.Sleep(2 * time.Second)
	}
}

func (l *LinuxScanner) parseIWScan(output string) []CSISample {
	var samples []CSISample
	var cur *CSISample

	finalize := func() {
		if cur != nil {
			cur.Subcarriers = SyntheticCSIFromRSSI(cur.RSSI)
			cur.NumSub = len(cur.Subcarriers)
			samples = append(samples, *cur)
		}
	}

	for line := range strings.SplitSeq(output, "\n") {
		line = strings.TrimSpace(line)
		if val, ok := strings.CutPrefix(line, "BSS "); ok {
			finalize()
			mac := strings.Split(val, " ")[0]
			cur = &CSISample{Timestamp: time.Now(), TxMAC: mac}
			continue
		}
		if cur == nil {
			continue
		}
		if val, ok := strings.CutPrefix(line, "signal: "); ok {
			r, _ := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(val), " dBm"), 64)
			cur.RSSI = int(r)
		}
		if val, ok := strings.CutPrefix(line, "SSID: "); ok {
			cur.SSID = strings.TrimSpace(val)
		}
		if val, ok := strings.CutPrefix(line, "freq: "); ok {
			f, _ := strconv.Atoi(strings.TrimSpace(val))
			if f > 5000 {
				cur.Channel = (f - 5000) / 5
			} else {
				cur.Channel = (f - 2407) / 5
			}
		}
	}
	finalize()
	return samples
}

func (l *LinuxScanner) Samples() <-chan []CSISample { return l.ch }
func (l *LinuxScanner) Close()                      { close(l.stop) }
