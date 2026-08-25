package routing

import (
	"fmt"
	"math"
)

func ComputeCoeffs(K, X, dt float64) (Coeffs, error) {
	if err := ValidateParams(K, X, dt); err != nil {
		return Coeffs{}, err
	}
	denominator := 2*K*(1-X) + dt
	if math.Abs(denominator) < 1e-15 {
		return Coeffs{}, fmt.Errorf("coefficient denominator collapsed")
	}
	c0 := (dt - 2*K*X) / denominator
	c1 := (dt + 2*K*X) / denominator
	c2 := (2*K*(1-X) - dt) / denominator
	return Coeffs{
		K: K, X: X, Dt: dt,
		C0: c0, C1: c1, C2: c2,
		Sum: c0 + c1 + c2,
	}, nil
}

func ValidateParams(K, X, dt float64) error {
	if K <= 0 {
		return fmt.Errorf("K must be positive, got %g", K)
	}
	if dt <= 0 {
		return fmt.Errorf("dt must be positive, got %g", dt)
	}
	if X < 0 || X > 0.5 {
		return fmt.Errorf("X must be in [0,0.5], got %g", X)
	}
	if !finite(K) || !finite(X) || !finite(dt) {
		return fmt.Errorf("K, X, dt must be finite")
	}
	return nil
}

func ValidateInflow(inflow []float64) error {
	if len(inflow) < 2 {
		return fmt.Errorf("inflow needs at least 2 values, got %d", len(inflow))
	}
	for i, value := range inflow {
		if !finite(value) {
			return fmt.Errorf("inflow[%d] must be finite", i)
		}
		if value < 0 {
			return fmt.Errorf("inflow[%d] must be non-negative", i)
		}
	}
	return nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func LinearReservoirCoeffs(K, dt float64) (Coeffs, error) {
	return ComputeCoeffs(K, 0, dt)
}

func KinematicCoeffs(K, dt float64) (Coeffs, error) {
	return ComputeCoeffs(K, 0.5, dt)
}

func IsStable(c Coeffs) bool {
	return c.C2 >= 0 && c.C0 >= 0 && c.C1 >= 0
}

func C0Formula(K, X, dt float64) (float64, error) {
	coeffs, err := ComputeCoeffs(K, X, dt)
	if err != nil {
		return 0, err
	}
	return coeffs.C0, nil
}

func C1Formula(K, X, dt float64) (float64, error) {
	coeffs, err := ComputeCoeffs(K, X, dt)
	if err != nil {
		return 0, err
	}
	return coeffs.C1, nil
}

func C2Formula(K, X, dt float64) (float64, error) {
	coeffs, err := ComputeCoeffs(K, X, dt)
	if err != nil {
		return 0, err
	}
	return coeffs.C2, nil
}

func UnitSumDelta(c Coeffs) float64 {
	return c.Sum - 1
}

func MaxCoefficient(c Coeffs) float64 {
	max := c.C0
	if c.C1 > max {
		max = c.C1
	}
	if c.C2 > max {
		max = c.C2
	}
	return max
}

func MinCoefficient(c Coeffs) float64 {
	min := c.C0
	if c.C1 < min {
		min = c.C1
	}
	if c.C2 < min {
		min = c.C2
	}
	return min
}

func Denominators(K, X, dt float64) float64 {
	return 2*K*(1-X) + dt
}
