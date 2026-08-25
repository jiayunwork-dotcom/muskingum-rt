package verify

import (
	"fmt"
	"math"

	"muskingum-rt/internal/routing"
)

type Check struct {
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Message string `json:"message"`
}

func CheckUnitSum(K, X, dt float64, tolerance float64) Check {
	coeffs, err := routing.ComputeCoeffs(K, X, dt)
	if err != nil {
		return Check{Name: "unit-sum", OK: false, Message: err.Error()}
	}
	ok := coeffs.IsUnitSum(tolerance)
	return Check{
		Name:    "unit-sum",
		OK:      ok,
		Message: fmt.Sprintf("sum=%.12g", coeffs.Sum),
	}
}

func CheckPeakDelay(K, X, dt float64, inflow []float64) Check {
	result, err := routing.Route(K, X, dt, inflow)
	if err != nil {
		return Check{Name: "peak-delay", OK: false, Message: err.Error()}
	}
	ok := result.Delay >= 0 && result.PeakOutflow <= result.PeakInflow
	return Check{
		Name:    "peak-delay",
		OK:      ok,
		Message: fmt.Sprintf("in=%.4g out=%.4g delay=%.4g", result.PeakInflow, result.PeakOutflow, result.Delay),
	}
}

func CheckVolume(K, X, dt float64, inflow []float64, tolerance float64) Check {
	result, err := routing.Route(K, X, dt, inflow)
	if err != nil {
		return Check{Name: "volume", OK: false, Message: err.Error()}
	}
	ok := result.VolumeError <= tolerance
	return Check{
		Name:    "volume",
		OK:      ok,
		Message: fmt.Sprintf("error=%.6g", result.VolumeError),
	}
}

func CheckConstantApproach(K, X, dt float64, value float64, n int) Check {
	inflow := routing.ConstantInflow(value, n)
	result, err := routing.Route(K, X, dt, inflow)
	if err != nil {
		return Check{Name: "constant", OK: false, Message: err.Error()}
	}
	tail := routing.ConstantTail(result, 5)
	ok := math.Abs(tail-value) <= 1e-6*math.Max(1, value)
	return Check{
		Name:    "constant",
		OK:      ok,
		Message: fmt.Sprintf("tail=%.6g constant=%.6g", tail, value),
	}
}

func CheckKOrder(K, X, dt float64, inflow []float64, factor float64) Check {
	base, err := routing.Route(K, X, dt, inflow)
	if err != nil {
		return Check{Name: "K-order", OK: false, Message: err.Error()}
	}
	large, err := routing.Route(K*factor, X, dt, inflow)
	if err != nil {
		return Check{Name: "K-order", OK: false, Message: err.Error()}
	}
	ok := large.PeakOutflowT > base.PeakOutflowT
	return Check{
		Name:    "K-order",
		OK:      ok,
		Message: fmt.Sprintf("base=%.4g large=%.4g", base.PeakOutflowT, large.PeakOutflowT),
	}
}

func CheckXOutOfRange(K, X, dt float64) Check {
	_, err := routing.ComputeCoeffs(K, X, dt)
	ok := err != nil
	return Check{
		Name:    "X-range",
		OK:      ok,
		Message: fmt.Sprintf("X=%.4g err=%v", X, err),
	}
}

func CheckStability(K, X, dt float64, inflow []float64) Check {
	result, err := routing.Route(K, X, dt, inflow)
	if err != nil {
		return Check{Name: "stability", OK: false, Message: err.Error()}
	}
	ok := result.Stable && !result.HasNegativeOutflow()
	return Check{
		Name:    "stability",
		OK:      ok,
		Message: fmt.Sprintf("stable=%v negative=%v", result.Stable, result.HasNegativeOutflow()),
	}
}

func RunAll(K, X, dt float64, inflow []float64) []Check {
	return []Check{
		CheckUnitSum(K, X, dt, 1e-12),
		CheckPeakDelay(K, X, dt, inflow),
		CheckVolume(K, X, dt, inflow, 0.01),
		CheckConstantApproach(K, X, dt, 50, 10),
		CheckKOrder(K, X, dt, inflow, 2),
		CheckXOutOfRange(K, 0.7, dt),
		CheckStability(K, X, dt, inflow),
	}
}

func AllPass(checks []Check) bool {
	for _, check := range checks {
		if !check.OK {
			return false
		}
	}
	return true
}

func FormatChecks(checks []Check) string {
	out := ""
	for _, check := range checks {
		state := "PASS"
		if !check.OK {
			state = "FAIL"
		}
		out += fmt.Sprintf("%-18s %s %s\n", check.Name, state, check.Message)
	}
	return out
}

func CheckPeakLower(K, X, dt float64, inflow []float64) Check {
	result, err := routing.Route(K, X, dt, inflow)
	if err != nil {
		return Check{Name: "peak-lower", OK: false, Message: err.Error()}
	}
	ok := result.PeakOutflow < result.PeakInflow
	return Check{
		Name:    "peak-lower",
		OK:      ok,
		Message: fmt.Sprintf("in=%.6g out=%.6g", result.PeakInflow, result.PeakOutflow),
	}
}

func CheckLinearReservoir(K, dt float64, inflow []float64) Check {
	coeffs, err := routing.LinearReservoirCoeffs(K, dt)
	if err != nil {
		return Check{Name: "linear-reservoir", OK: false, Message: err.Error()}
	}
	ok := coeffs.X == 0 && coeffs.C2 >= 0
	return Check{
		Name:    "linear-reservoir",
		OK:      ok,
		Message: coeffs.String(),
	}
}

func CheckFilePeakChange(oldPeak, newPeak float64) Check {
	ok := math.Abs(newPeak-oldPeak) > 1e-9
	return Check{
		Name:    "file-peak-change",
		OK:      ok,
		Message: fmt.Sprintf("old=%.6g new=%.6g", oldPeak, newPeak),
	}
}

func CheckInflowLength(values []float64) Check {
	err := routing.ValidateInflow(values)
	ok := err == nil
	return Check{Name: "inflow-length", OK: ok, Message: fmt.Sprintf("n=%d", len(values))}
}

func CheckNegativeInflow(values []float64) Check {
	bad := append([]float64(nil), values...)
	bad[0] = -1
	err := routing.ValidateInflow(bad)
	ok := err != nil
	return Check{Name: "negative-inflow", OK: ok, Message: fmt.Sprintf("err=%v", err)}
}

func CheckVolumeTolerance(result routing.RouteResult, tolerance float64) Check {
	ok := result.VolumeError <= tolerance
	return Check{
		Name:    "volume-tolerance",
		OK:      ok,
		Message: fmt.Sprintf("error=%.6g", result.VolumeError),
	}
}

func CheckDelayTolerance(result routing.RouteResult, minDelay float64) Check {
	ok := result.Delay >= minDelay
	return Check{
		Name:    "delay-tolerance",
		OK:      ok,
		Message: fmt.Sprintf("delay=%.6g", result.Delay),
	}
}

func CheckCoefficientNonNegative(coeffs routing.Coeffs) Check {
	ok := coeffs.C0 >= 0 && coeffs.C1 >= 0 && coeffs.C2 >= 0
	return Check{Name: "coefficient-non-negative", OK: ok, Message: coeffs.String()}
}

func CheckStableParams(K, X, dt float64) Check {
	ok := routing.IsStableParameters(K, X, dt)
	return Check{Name: "stable-params", OK: ok, Message: fmt.Sprintf("K=%.4g X=%.4g dt=%.4g", K, X, dt)}
}

func CheckFinalEqualsInflow(K, X, dt float64) Check {
	inflow := routing.ConstantInflow(80, 12)
	result, err := routing.Route(K, X, dt, inflow)
	if err != nil {
		return Check{Name: "final-equals", OK: false, Message: err.Error()}
	}
	ok := math.Abs(routing.FinalOutflow(result)-80) <= 1e-6
	return Check{Name: "final-equals", OK: ok, Message: fmt.Sprintf("final=%.6g", routing.FinalOutflow(result))}
}

func CheckNoNegativeOutflow(result routing.RouteResult) Check {
	ok := !result.HasNegativeOutflow()
	return Check{Name: "no-negative", OK: ok, Message: fmt.Sprintf("negative=%v", result.HasNegativeOutflow())}
}
