package csi

import (
	"math"
	"math/cmplx"
	"testing"
)

func TestSyntheticCSIFromRSSI_ReturnsCorrectCount(t *testing.T) {
	subs := SyntheticCSIFromRSSI(-50)
	if len(subs) != 30 {
		t.Errorf("expected 30 subcarriers, got %d", len(subs))
	}
}

func TestSyntheticCSIFromRSSI_NonZeroAmplitudes(t *testing.T) {
	subs := SyntheticCSIFromRSSI(-50)
	for i, s := range subs {
		amp := cmplx.Abs(s)
		if amp == 0 {
			t.Errorf("subcarrier %d has zero amplitude", i)
		}
	}
}

func TestSyntheticCSIFromRSSI_AmplitudeScalesWithRSSI(t *testing.T) {
	subsStrong := SyntheticCSIFromRSSI(-30)
	subsWeak := SyntheticCSIFromRSSI(-70)

	ampStrong := cmplx.Abs(subsStrong[0])
	ampWeak := cmplx.Abs(subsWeak[0])

	if ampStrong <= ampWeak {
		t.Errorf("stronger RSSI should produce higher amplitude: strong=%v weak=%v", ampStrong, ampWeak)
	}
}

func TestSyntheticCSIFromRSSI_PhaseProgresses(t *testing.T) {
	subs := SyntheticCSIFromRSSI(-50)
	// Phases should differ between subcarriers
	p0 := cmplx.Phase(subs[0])
	p1 := cmplx.Phase(subs[1])
	if p0 == p1 {
		t.Error("adjacent subcarrier phases should differ")
	}
}

func TestSyntheticCSIFromRSSI_ZeroRSSI(t *testing.T) {
	subs := SyntheticCSIFromRSSI(0)
	if len(subs) != 30 {
		t.Errorf("expected 30 subcarriers for RSSI=0, got %d", len(subs))
	}
	// Should still produce valid complex numbers
	for i, s := range subs {
		if math.IsNaN(real(s)) || math.IsNaN(imag(s)) {
			t.Errorf("subcarrier %d produced NaN", i)
		}
	}
}

func TestSyntheticCSIFromRSSI_VeryWeakSignal(t *testing.T) {
	subs := SyntheticCSIFromRSSI(-100)
	if len(subs) != 30 {
		t.Errorf("expected 30 subcarriers, got %d", len(subs))
	}
	// Amplitudes should be very small but not zero
	for i, s := range subs {
		amp := cmplx.Abs(s)
		if amp == 0 || math.IsNaN(amp) || math.IsInf(amp, 0) {
			t.Errorf("subcarrier %d: invalid amplitude %v for weak signal", i, amp)
		}
	}
}

func TestSyntheticCSIFromRSSI_ConsistentAmplitudes(t *testing.T) {
	subs := SyntheticCSIFromRSSI(-50)
	// All subcarriers should have the same amplitude (only phase differs)
	expectedAmp := cmplx.Abs(subs[0])
	for i, s := range subs[1:] {
		amp := cmplx.Abs(s)
		if math.Abs(amp-expectedAmp) > 1e-9 {
			t.Errorf("subcarrier %d amplitude %v differs from expected %v", i+1, amp, expectedAmp)
		}
	}
}
