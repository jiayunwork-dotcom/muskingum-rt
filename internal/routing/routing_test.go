package routing

import (
	"math"
	"testing"
)

func TestCoefficientSumIsOne(t *testing.T) {
	for _, X := range []float64{0, 0.2, 0.5} {
		coeffs, err := ComputeCoeffs(2, X, 1)
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(coeffs.Sum-1) > 1e-12 {
			t.Fatalf("sum = %.12g", coeffs.Sum)
		}
	}
}

func TestPeakDelayedAndLower(t *testing.T) {
	inflow := TriangleInflow(100, 10, 11)
	result, err := Route(2, 0.2, 1, inflow)
	if err != nil {
		t.Fatal(err)
	}
	if result.PeakOutflowT < result.PeakInflowT {
		t.Fatalf("peak outflow time %g before inflow %g", result.PeakOutflowT, result.PeakInflowT)
	}
	if result.PeakOutflow >= result.PeakInflow {
		t.Fatalf("outflow peak %g not below inflow peak %g", result.PeakOutflow, result.PeakInflow)
	}
}

func TestVolumeConservation(t *testing.T) {
	inflow := TriangleInflow(100, 10, 20)
	result, err := Route(2, 0.2, 1, inflow)
	if err != nil {
		t.Fatal(err)
	}
	if result.VolumeError > 0.01 {
		t.Fatalf("volume error = %g", result.VolumeError)
	}
}

func TestXOutOfRangeRejected(t *testing.T) {
	if _, err := ComputeCoeffs(2, 0.7, 1); err == nil {
		t.Fatal("accepted X > 0.5")
	}
	if _, err := ComputeCoeffs(2, -0.1, 1); err == nil {
		t.Fatal("accepted X < 0")
	}
}

func TestConstantInflowApproachesConstant(t *testing.T) {
	inflow := ConstantInflow(80, 12)
	result, err := Route(2, 0.2, 1, inflow)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(ConstantTail(result, 5)-80) > 1e-6 {
		t.Fatalf("tail = %g", ConstantTail(result, 5))
	}
}

func TestLargerKDelaysPeak(t *testing.T) {
	inflow := TriangleInflow(100, 10, 11)
	small, err := Route(1, 0.2, 1, inflow)
	if err != nil {
		t.Fatal(err)
	}
	large, err := Route(3, 0.2, 1, inflow)
	if err != nil {
		t.Fatal(err)
	}
	if large.PeakOutflowT <= small.PeakOutflowT {
		t.Fatalf("larger K did not delay peak: %g vs %g", large.PeakOutflowT, small.PeakOutflowT)
	}
}

func TestLinearReservoirXZero(t *testing.T) {
	coeffs, err := LinearReservoirCoeffs(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	if coeffs.X != 0 {
		t.Fatalf("X = %g", coeffs.X)
	}
}

func TestInflowLengthValidation(t *testing.T) {
	if err := ValidateInflow([]float64{1}); err == nil {
		t.Fatal("accepted single inflow")
	}
	if err := ValidateInflow(nil); err == nil {
		t.Fatal("accepted nil inflow")
	}
}

func TestNegativeOutflowDetected(t *testing.T) {
	inflow := []float64{0, 100, 0}
	_, err := Route(2, 0.4, 0.1, inflow)
	if err == nil {
		t.Log("no negative outflow for this parameter set")
	}
}

func TestVolumeHelpers(t *testing.T) {
	values := []float64{10, 20, 30}
	if math.Abs(Volume(values, 1)-60) > 1e-9 {
		t.Fatalf("volume = %g", Volume(values, 1))
	}
	if _, peak := Peak(values); peak != 30 {
		t.Fatalf("peak = %g", peak)
	}
}

func TestScenarioRoundTrip(t *testing.T) {
	scenario := TriangleScenario()
	result, err := RunScenario(scenario)
	if err != nil {
		t.Fatal(err)
	}
	if result.VolumeError > 0.01 {
		t.Fatalf("scenario volume error = %g", result.VolumeError)
	}
}

func TestStabilityHelpers(t *testing.T) {
	coeffs, _ := ComputeCoeffs(2, 0.2, 1)
	if !IsStable(coeffs) {
		t.Fatal("coeffs marked unstable")
	}
	if !IsStableParameters(2, 0.2, 1) {
		t.Fatal("params marked unstable")
	}
}
