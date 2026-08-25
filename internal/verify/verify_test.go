package verify

import (
	"testing"

	"muskingum-rt/internal/routing"
)

func triangle() []float64 {
	return routing.TriangleInflow(100, 10, 11)
}

func TestRunAllChecks(t *testing.T) {
	checks := RunAll(2, 0.2, 1, triangle())
	if !AllPass(checks) {
		for _, check := range checks {
			if !check.OK {
				t.Logf("%s: %s", check.Name, check.Message)
			}
		}
		t.Fatal("not all checks pass")
	}
}

func TestCheckUnitSum(t *testing.T) {
	check := CheckUnitSum(2, 0.2, 1, 1e-12)
	if !check.OK {
		t.Fatalf("check = %+v", check)
	}
}

func TestCheckPeakDelay(t *testing.T) {
	check := CheckPeakDelay(2, 0.2, 1, triangle())
	if !check.OK {
		t.Fatalf("check = %+v", check)
	}
}

func TestCheckVolume(t *testing.T) {
	check := CheckVolume(2, 0.2, 1, triangle(), 0.01)
	if !check.OK {
		t.Fatalf("check = %+v", check)
	}
}

func TestCheckConstantApproach(t *testing.T) {
	check := CheckConstantApproach(2, 0.2, 1, 50, 10)
	if !check.OK {
		t.Fatalf("check = %+v", check)
	}
}

func TestCheckKOrder(t *testing.T) {
	check := CheckKOrder(2, 0.2, 1, triangle(), 2)
	if !check.OK {
		t.Fatalf("check = %+v", check)
	}
}

func TestCheckXOutOfRange(t *testing.T) {
	check := CheckXOutOfRange(2, 0.7, 1)
	if !check.OK {
		t.Fatalf("check = %+v", check)
	}
}

func TestRouteMatrix(t *testing.T) {
	results, err := RouteMatrix([]float64{1, 2}, []float64{0, 0.2}, 1, triangle())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 4 {
		t.Fatalf("results = %d", len(results))
	}
}

func TestTableText(t *testing.T) {
	results, err := RouteMatrix([]float64{1, 2}, []float64{0.2}, 1, triangle())
	if err != nil {
		t.Fatal(err)
	}
	if TableText(results) == "" {
		t.Fatal("empty table")
	}
}

func TestBestVolume(t *testing.T) {
	results, _ := RouteMatrix([]float64{1, 2}, []float64{0, 0.2}, 1, triangle())
	best := BestVolume(results)
	if best.VolumeError < 0 {
		t.Fatal("negative volume error")
	}
}

func TestCheckNegativeInflow(t *testing.T) {
	check := CheckNegativeInflow([]float64{1, 2, 3})
	if !check.OK {
		t.Fatalf("check = %+v", check)
	}
}

func TestBuildRouteTable(t *testing.T) {
	table, err := BuildRouteTable(2, 0.2, 1, triangle())
	if err != nil {
		t.Fatal(err)
	}
	if !IsDelayed(table) {
		t.Fatal("table not delayed")
	}
	if !IsVolumeOK(table, 0.01) {
		t.Fatalf("volume error = %g", table.VolumeError)
	}
}
