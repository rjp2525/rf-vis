package csi

import "math"

func SyntheticCSIFromRSSI(rssi int) []complex128 {
	rssiRef := -35.0
	n := 2.7
	dist := math.Pow(10, (rssiRef-float64(rssi))/(10*n))

	numSub := 30
	subs := make([]complex128, numSub)
	freq := 5.0e9
	spacing := 312.5e3
	c := 299792458.0

	amp := math.Pow(10, float64(rssi)/20)
	for i := range numSub {
		f := freq + float64(i-numSub/2)*spacing
		phase := -2 * math.Pi * f * dist / c
		subs[i] = complex(amp*math.Cos(phase), amp*math.Sin(phase))
	}
	return subs
}
