package routing

import (
	"fmt"
	"math"
)

func ValidateK(K float64) error {
	if K <= 0 {
		return fmt.Errorf("K must be positive, got %g", K)
	}
	if !finite(K) {
		return fmt.Errorf("K must be finite")
	}
	return nil
}

func ValidateX(X float64) error {
	if X < 0 || X > 0.5 {
		return fmt.Errorf("X must be in [0,0.5], got %g", X)
	}
	if !finite(X) {
		return fmt.Errorf("X must be finite")
	}
	return nil
}

func ValidateDt(dt float64) error {
	if dt <= 0 {
		return fmt.Errorf("dt must be positive, got %g", dt)
	}
	if !finite(dt) {
		return fmt.Errorf("dt must be finite")
	}
	return nil
}

func ValidateAll(K, X, dt float64) error {
	if err := ValidateK(K); err != nil {
		return err
	}
	if err := ValidateX(X); err != nil {
		return err
	}
	return ValidateDt(dt)
}

func CheckInflowLength(inflow []float64) error {
	if len(inflow) < 2 {
		return fmt.Errorf("inflow length %d must be at least 2", len(inflow))
	}
	return nil
}

func CheckNegative(values []float64) error {
	for i, value := range values {
		if value < 0 {
			return fmt.Errorf("negative value at index %d", i)
		}
	}
	return nil
}

func CheckStability(coeffs Coeffs) error {
	if coeffs.C2 < 0 {
		return fmt.Errorf("C2 negative: numerical instability")
	}
	return nil
}

func CheckVolumeConservation(result RouteResult, tolerance float64) error {
	if result.VolumeError > tolerance {
		return fmt.Errorf("volume error %.6g exceeds tolerance", result.VolumeError)
	}
	return nil
}

func CheckDelay(result RouteResult) error {
	if result.PeakOutflowT < result.PeakInflowT {
		return fmt.Errorf("outflow peak precedes inflow peak")
	}
	return nil
}

func CheckUnitSum(coeffs Coeffs, tolerance float64) error {
	if !coeffs.IsUnitSum(tolerance) {
		return fmt.Errorf("coefficient sum %.9g != 1", coeffs.Sum)
	}
	return nil
}

func IsStableParameters(K, X, dt float64) bool {
	coeffs, err := ComputeCoeffs(K, X, dt)
	if err != nil {
		return false
	}
	return IsStable(coeffs)
}

func MaxAllowedK(X, dt float64) float64 {
	if X >= 0.5 {
		return dt / (2 * (1 - X))
	}
	return dt / (2 * (1 - X))
}

func StabilityLimit(X, dt float64) float64 {
	if X < 0.5 {
		return dt / (2 * (1 - X))
	}
	return dt / (2 * X)
}

func FiniteCheck(value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return fmt.Errorf("value must be finite")
	}
	return nil
}

func ValidateAllStrict(K, X, dt float64) error {
	if err := ValidateAll(K, X, dt); err != nil {
		return err
	}
	if !IsStableParameters(K, X, dt) {
		return fmt.Errorf("parameters produce unstable coefficients")
	}
	return nil
}

func ClampX(X float64) float64 {
	if X < 0 {
		return 0
	}
	if X > 0.5 {
		return 0.5
	}
	return X
}

func ClampDt(dt float64) float64 {
	if dt <= 0 {
		return 1
	}
	return dt
}
