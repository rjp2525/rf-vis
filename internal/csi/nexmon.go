package csi

import (
	"encoding/binary"
	"fmt"
	"math/cmplx"
	"net"
	"time"
)

type NexmonReader struct {
	conn *net.UDPConn
	ch   chan []CSISample
	stop chan struct{}
}

func NewNexmonReader() *NexmonReader {
	return &NexmonReader{
		ch:   make(chan []CSISample, 100),
		stop: make(chan struct{}),
	}
}

func (n *NexmonReader) Mode() string { return "nexmon-csi" }

func (n *NexmonReader) Start() error {
	addr := &net.UDPAddr{Port: 5500}
	var err error
	n.conn, err = net.ListenUDP("udp", addr)
	if err != nil {
		return err
	}
	go n.readLoop()
	return nil
}

func (n *NexmonReader) readLoop() {
	buf := make([]byte, 65535)
	var batch []CSISample

	for {
		select {
		case <-n.stop:
			return
		default:
		}

		_ = n.conn.SetReadDeadline(time.Now().Add(time.Second))
		nr, _, err := n.conn.ReadFromUDP(buf)
		if err != nil {
			continue
		}

		sample := parseNexmonPacket(buf[:nr])
		if sample == nil {
			continue
		}

		batch = append(batch, *sample)
		if len(batch) >= 3 {
			select {
			case n.ch <- batch:
			default:
			}
			batch = nil
		}
	}
}

func parseNexmonPacket(data []byte) *CSISample {
	if len(data) < 18 {
		return nil
	}
	magic := binary.LittleEndian.Uint32(data[0:4])
	if magic != 0x11111111 {
		return nil
	}

	mac := fmt.Sprintf("%02X:%02X:%02X:%02X:%02X:%02X", data[4], data[5], data[6], data[7], data[8], data[9])
	coreStream := binary.LittleEndian.Uint16(data[12:14])
	antIdx := int(coreStream & 0x07)

	csiData := data[18:]
	numSub := len(csiData) / 4

	subs := make([]complex128, numSub)
	amps := make([]float64, numSub)
	phas := make([]float64, numSub)

	for i := range numSub {
		off := i * 4
		if off+4 > len(csiData) {
			break
		}
		re := int16(binary.LittleEndian.Uint16(csiData[off : off+2]))
		im := int16(binary.LittleEndian.Uint16(csiData[off+2 : off+4]))
		c := complex(float64(re), float64(im))
		subs[i] = c
		amps[i] = cmplx.Abs(c)
		phas[i] = cmplx.Phase(c)
	}

	return &CSISample{
		Timestamp:    time.Now(),
		TxMAC:        mac,
		NumSub:       numSub,
		Subcarriers:  subs,
		Amplitudes:   amps,
		Phases:       phas,
		AntennaIndex: antIdx,
	}
}

func (n *NexmonReader) Samples() <-chan []CSISample { return n.ch }
func (n *NexmonReader) Close() {
	close(n.stop)
	if n.conn != nil {
		n.conn.Close()
	}
}
