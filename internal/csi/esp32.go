package csi

import (
	"bufio"
	"fmt"
	"math/cmplx"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type ESP32Reader struct {
	port string
	ch   chan []CSISample
	stop chan struct{}
}

func NewESP32Reader(port string) *ESP32Reader {
	return &ESP32Reader{
		port: port,
		ch:   make(chan []CSISample, 100),
		stop: make(chan struct{}),
	}
}

func (e *ESP32Reader) Mode() string { return "esp32-csi" }

func (e *ESP32Reader) Start() error {
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("stty", "-f", e.port, "115200", "raw")
	} else {
		cmd = exec.Command("stty", "-F", e.port, "115200", "raw")
	}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("serial config failed for %s: %w", e.port, err)
	}

	f, err := os.Open(e.port)
	if err != nil {
		return fmt.Errorf("open %s: %w", e.port, err)
	}

	go e.readLoop(f)
	return nil
}

func (e *ESP32Reader) readLoop(f *os.File) {
	defer f.Close()
	scanner := bufio.NewScanner(f)
	var batch []CSISample

	for scanner.Scan() {
		select {
		case <-e.stop:
			return
		default:
		}

		line := scanner.Text()
		if !strings.HasPrefix(line, "CSI_DATA") {
			continue
		}

		sample := e.parseLine(line)
		if sample == nil {
			continue
		}

		batch = append(batch, *sample)
		if len(batch) >= 3 {
			select {
			case e.ch <- batch:
			default:
			}
			batch = nil
		}
	}
}

func (e *ESP32Reader) parseLine(line string) *CSISample {
	parts := strings.SplitN(line, ",", 22)
	if len(parts) < 22 {
		return nil
	}

	mac := parts[1]
	rssi, _ := strconv.Atoi(parts[2])
	bw, _ := strconv.Atoi(parts[6])
	channel, _ := strconv.Atoi(parts[14])

	dataStr := strings.Trim(parts[21], "[] \n\r")
	vals := strings.Fields(dataStr)
	numSub := len(vals) / 2

	subs := make([]complex128, numSub)
	amps := make([]float64, numSub)
	phases := make([]float64, numSub)

	for i := range numSub {
		im, _ := strconv.ParseFloat(vals[i*2], 64)
		re, _ := strconv.ParseFloat(vals[i*2+1], 64)
		c := complex(re, im)
		subs[i] = c
		amps[i] = cmplx.Abs(c)
		phases[i] = cmplx.Phase(c)
	}

	return &CSISample{
		Timestamp:   time.Now(),
		TxMAC:       mac,
		RSSI:        rssi,
		Channel:     channel,
		Bandwidth:   bw,
		NumSub:      numSub,
		Subcarriers: subs,
		Amplitudes:  amps,
		Phases:      phases,
	}
}

func (e *ESP32Reader) Samples() <-chan []CSISample { return e.ch }
func (e *ESP32Reader) Close()                      { close(e.stop) }
