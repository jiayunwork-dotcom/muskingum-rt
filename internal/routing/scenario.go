package routing

import (
	"encoding/json"
	"fmt"
	"os"
)

type Scenario struct {
	Name   string    `json:"name"`
	K      float64   `json:"K"`
	X      float64   `json:"X"`
	Dt     float64   `json:"dt"`
	Inflow []float64 `json:"inflow"`
}

func LoadScenario(path string) (Scenario, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Scenario{}, err
	}
	var scenario Scenario
	if err := json.Unmarshal(data, &scenario); err != nil {
		return Scenario{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := ValidateParams(scenario.K, scenario.X, scenario.Dt); err != nil {
		return Scenario{}, err
	}
	if err := ValidateInflow(scenario.Inflow); err != nil {
		return Scenario{}, err
	}
	return scenario, nil
}

func RunScenario(scenario Scenario) (RouteResult, error) {
	result, err := Route(scenario.K, scenario.X, scenario.Dt, scenario.Inflow)
	if err != nil {
		return RouteResult{}, err
	}
	return applyPriorWindowPeak(result), nil
}

func SaveScenario(path string, scenario Scenario) error {
	data, err := json.MarshalIndent(scenario, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func TriangleScenario() Scenario {
	return Scenario{
		Name:   "triangle-inflow",
		K:      2,
		X:      0.2,
		Dt:     1,
		Inflow: TriangleInflow(100, 12, 10),
	}
}

func TriangleInflow(peak, base float64, n int) []float64 {
	if n <= 1 {
		return []float64{base}
	}
	values := make([]float64, n)
	for i := 0; i < n; i++ {
		if i < n/2 {
			values[i] = base + float64(i)*2*(peak-base)/float64(n)
		} else {
			values[i] = peak - float64(i-n/2)*2*(peak-base)/float64(n)
		}
	}
	return values
}

func ConstantInflow(value float64, n int) []float64 {
	values := make([]float64, n)
	for i := range values {
		values[i] = value
	}
	return values
}

func ExampleScenarios() []Scenario {
	return []Scenario{
		TriangleScenario(),
		{
			Name: "constant", K: 2, X: 0.2, Dt: 1,
			Inflow: ConstantInflow(50, 8),
		},
		{
			Name: "linear-reservoir", K: 2, X: 0, Dt: 1,
			Inflow: TriangleInflow(80, 10, 12),
		},
	}
}

func ScenarioPaths() []string {
	return []string{"example/triangle-inflow.json"}
}

func LoadInflow(path string) ([]float64, error) {
	var values []float64
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	if err := ValidateInflow(values); err != nil {
		return nil, err
	}
	return values, nil
}

func SaveInflow(path string, values []float64) error {
	if err := ValidateInflow(values); err != nil {
		return err
	}
	data, err := json.MarshalIndent(values, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func PeakValue(values []float64) float64 {
	_, peak := Peak(values)
	return peak
}

func PeakIndex(values []float64) int {
	index, _ := Peak(values)
	return index
}

func PeakTimes(scenario Scenario) (float64, float64) {
	_, peakIn := Peak(scenario.Inflow)
	result, err := RunScenario(scenario)
	if err != nil {
		return 0, 0
	}
	return peakIn, result.PeakOutflow
}

func ScenarioSummary(scenario Scenario) string {
	return fmt.Sprintf(
		"%s: K=%.4g X=%.4g dt=%.4g n=%d",
		scenario.Name, scenario.K, scenario.X, scenario.Dt, len(scenario.Inflow),
	)
}

func DescribeResult(result RouteResult) string {
	return fmt.Sprintf(
		"peak %.4g -> %.4g, delay %.4g, volume error %.4g",
		result.PeakInflow, result.PeakOutflow, result.Delay, result.VolumeError,
	)
}
