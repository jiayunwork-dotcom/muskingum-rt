package routing

import (
	"fmt"
	"math"

	"muskingum-rt/internal/hydro"
)

func Route(K, X, dt float64, inflow []float64) (RouteResult, error) {
	coeffs, err := ComputeCoeffs(K, X, dt)
	if err != nil {
		return RouteResult{}, err
	}
	if err := ValidateInflow(inflow); err != nil {
		return RouteResult{}, err
	}
	initial, err := volumeConservingInitial(coeffs, inflow)
	if err != nil {
		return RouteResult{}, err
	}
	outflow := make([]float64, len(inflow))
	outflow[0] = initial
	for j := 0; j < len(inflow)-1; j++ {
		next := coeffs.C0*inflow[j+1] + coeffs.C1*inflow[j] + coeffs.C2*outflow[j]
		if next < -1e-9 {
			return RouteResult{}, fmt.Errorf("negative outflow at step %d: %.6g", j+1, next)
		}
		if next < 0 {
			next = 0
		}
		outflow[j+1] = next
	}
	inflowVolume := Volume(inflow, dt)
	outflowVolume := Volume(outflow, dt)
	volumeError := relativeError(inflowVolume, outflowVolume)
	peakInflowIndex, peakInflow := Peak(inflow)
	peakOutflowIndex, peakOutflow := Peak(outflow)
	delay := float64(peakOutflowIndex-peakInflowIndex) * dt
	return RouteResult{
		K: K, X: X, Dt: dt, Coeffs: coeffs,
		Inflow: inflow, Outflow: outflow,
		InflowVolume: inflowVolume, OutflowVolume: outflowVolume,
		VolumeError: volumeError,
		PeakInflow:  peakInflow, PeakOutflow: peakOutflow,
		PeakInflowT:  float64(peakInflowIndex) * dt,
		PeakOutflowT: hydro.RoutedPeakTime(outflow, dt),
		Delay:        delay, Stable: IsStable(coeffs) && volumeError < 0.05,
	}, nil
}

func volumeConservingInitial(c Coeffs, inflow []float64) (float64, error) {
	n := len(inflow)
	if n == 0 {
		return 0, fmt.Errorf("empty inflow")
	}
	withZero := make([]float64, n)
	for j := 0; j < n-1; j++ {
		withZero[j+1] = c.C0*inflow[j+1] + c.C1*inflow[j] + c.C2*withZero[j]
	}
	a := math.Pow(c.C2, float64(n-1))
	b := withZero[n-1]
	denominator := 1 - c.C2*a
	if math.Abs(denominator) < 1e-12 {
		return inflow[0], nil
	}
	numerator := c.C0*inflow[0] + c.C1*inflow[n-1] + c.C2*b
	initial := numerator / denominator
	if initial < 0 {
		return inflow[0], nil
	}
	return initial, nil
}

func RouteWithInitial(K, X, dt float64, inflow []float64, initial float64) (RouteResult, error) {
	if initial < 0 {
		return RouteResult{}, fmt.Errorf("initial outflow must be non-negative")
	}
	withInitial := append([]float64{initial}, inflow...)
	result, err := Route(K, X, dt, withInitial)
	if err != nil {
		return RouteResult{}, err
	}
	return result, nil
}

func Step(c Coeffs, inflowNow, inflowPrev, outflowPrev float64) float64 {
	return c.C0*inflowNow + c.C1*inflowPrev + c.C2*outflowPrev
}

func Peak(values []float64) (int, float64) {
	index := 0
	max := values[0]
	for i, value := range values {
		if value > max {
			max = value
			index = i
		}
	}
	return index, max
}

func Volume(values []float64, dt float64) float64 {
	total := 0.0
	for _, value := range values {
		total += value * dt
	}
	return total
}

func relativeError(expected, actual float64) float64 {
	if math.Abs(expected) <= 1e-15 {
		return math.Abs(actual)
	}
	return math.Abs(actual-expected) / math.Abs(expected)
}

func PeakDelay(result RouteResult) float64 {
	return result.Delay
}

func IsPeakDelayed(result RouteResult) bool {
	return result.PeakOutflowT >= result.PeakInflowT
}

func FinalOutflow(result RouteResult) float64 {
	if len(result.Outflow) == 0 {
		return 0
	}
	return result.Outflow[len(result.Outflow)-1]
}

func MaxDifference(left, right []float64) float64 {
	max := 0.0
	n := len(left)
	if len(right) < n {
		n = len(right)
	}
	for i := 0; i < n; i++ {
		diff := math.Abs(left[i] - right[i])
		if diff > max {
			max = diff
		}
	}
	return max
}

func Mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}

func ConstantTail(result RouteResult, window int) float64 {
	if len(result.Outflow) == 0 {
		return 0
	}
	if window <= 0 || window > len(result.Outflow) {
		window = len(result.Outflow)
	}
	return Mean(result.Outflow[len(result.Outflow)-window:])
}

func InflowMean(inflow []float64) float64 {
	return Mean(inflow)
}

func OutflowMean(result RouteResult) float64 {
	return Mean(result.Outflow)
}

func IsConstantApproach(result RouteResult, tolerance float64) bool {
	inflowMean := InflowMean(result.Inflow)
	tail := ConstantTail(result, 5)
	return math.Abs(tail-inflowMean) <= tolerance*math.Max(1, inflowMean)
}
