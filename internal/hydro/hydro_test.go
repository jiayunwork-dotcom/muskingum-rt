package hydro

import (
	"math"
	"testing"
)

func TestTrianglePeak(t *testing.T) {
	values := Triangle(100, 10, 11)
	if PeakValue(values) != 100 {
		t.Fatalf("peak = %g", PeakValue(values))
	}
}

func TestConstant(t *testing.T) {
	values := Constant(5, 4)
	if Sum(values) != 20 {
		t.Fatalf("sum = %g", Sum(values))
	}
}

func TestVolume(t *testing.T) {
	if Volume([]float64{1, 2, 3}, 2) != 12 {
		t.Fatal("volume wrong")
	}
}

func TestCSVRoundTrip(t *testing.T) {
	path := t.TempDir() + "/series.csv"
	values := Triangle(100, 10, 6)
	if err := SaveCSV(path, values, 1); err != nil {
		t.Fatal(err)
	}
	loaded, dt, err := LoadCSV(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded) != len(values) || dt != 1 {
		t.Fatalf("loaded len=%d dt=%g", len(loaded), dt)
	}
}

func TestPeakDelay(t *testing.T) {
	inflow := Triangle(100, 10, 11)
	outflow := Shift(inflow, 2)
	if DelaySteps(inflow, outflow) != 2 {
		t.Fatalf("delay = %d", DelaySteps(inflow, outflow))
	}
}

func TestNormalize(t *testing.T) {
	values := Normalize([]float64{2, 4, 8})
	if PeakValue(values) != 1 {
		t.Fatalf("peak = %g", PeakValue(values))
	}
}

func TestMedian(t *testing.T) {
	if Median([]float64{3, 1, 2}) != 2 {
		t.Fatal("median wrong")
	}
}

func TestSummary(t *testing.T) {
	if Summary(Triangle(100, 10, 6), 1) == "" {
		t.Fatal("empty summary")
	}
}

func TestShapeRatio(t *testing.T) {
	if math.IsNaN(ShapeRatio(Triangle(100, 10, 11))) {
		t.Fatal("shape ratio NaN")
	}
}
