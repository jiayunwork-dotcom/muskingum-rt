package cli

import (
	"testing"

	"muskingum-rt/internal/routing"
)

func TestValidateParams(t *testing.T) {
	if err := validateParams(2, 0.2, 1); err != nil {
		t.Fatal(err)
	}
	if err := validateParams(2, 0.9, 1); err == nil {
		t.Fatal("accepted X > 0.5")
	}
}

func TestValidateInflow(t *testing.T) {
	if err := validateInflow([]float64{1, 2}); err != nil {
		t.Fatal(err)
	}
	if err := validateInflow([]float64{1}); err == nil {
		t.Fatal("accepted short inflow")
	}
}

func TestLoadInflowFile(t *testing.T) {
	scenario, err := routing.LoadScenario("../../example/triangle-inflow.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(scenario.Inflow) != 11 {
		t.Fatalf("len = %d", len(scenario.Inflow))
	}
}

func TestParseFloat(t *testing.T) {
	value, err := parseFloat("0.2", "X")
	if err != nil {
		t.Fatal(err)
	}
	if value != 0.2 {
		t.Fatalf("value = %g", value)
	}
}

func TestRunExampleScenario(t *testing.T) {
	scenario, err := routing.LoadScenario("../../example/triangle-inflow.json")
	if err != nil {
		t.Fatal(err)
	}
	result, err := routing.RunScenario(scenario)
	if err != nil {
		t.Fatal(err)
	}
	if result.PeakOutflowT < result.PeakInflowT {
		t.Fatal("peak not delayed")
	}
}
