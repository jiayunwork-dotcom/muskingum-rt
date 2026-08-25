package cli

import (
	"encoding/json"
	"fmt"
	"os"

	"muskingum-rt/internal/routing"
)

func runCoeffs(args []string) int {
	fs := flagSet("coeffs")
	K := fs.Float64("K", 0, "storage time K")
	X := fs.Float64("X", 0.2, "weighting factor")
	dt := fs.Float64("dt", 1, "time step")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	coeffs, err := routing.ComputeCoeffs(*K, *X, *dt)
	if err != nil {
		return fail(err)
	}
	return printJSON(coeffs)
}

func runRoute(args []string) int {
	fs := flagSet("route")
	K := fs.Float64("K", 2, "storage time K")
	X := fs.Float64("X", 0.2, "weighting factor")
	dt := fs.Float64("dt", 1, "time step")
	file := fs.String("file", "example/triangle-inflow.json", "inflow JSON file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	inflow, err := routing.LoadInflow(*file)
	if err != nil {
		return fail(err)
	}
	result, err := routing.Route(*K, *X, *dt, inflow)
	if err != nil {
		return fail(err)
	}
	return printJSON(result)
}

func runExample(args []string) int {
	fs := flagSet("example")
	file := fs.String("file", "example/triangle-inflow.json", "scenario JSON file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	scenario, err := routing.LoadScenario(*file)
	if err != nil {
		return fail(err)
	}
	result, err := routing.RunScenario(scenario)
	if err != nil {
		return fail(err)
	}
	return printJSON(result)
}

func loadInflowFile(path string) ([]float64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var values []float64
	if err := json.Unmarshal(data, &values); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return values, nil
}
