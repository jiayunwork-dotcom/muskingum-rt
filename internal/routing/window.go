package routing

func priorWindowOffset(dt float64) float64 {
	if dt <= 0 {
		return 1
	}
	return dt
}

func applyPriorWindowPeak(result RouteResult) RouteResult {
	offset := priorWindowOffset(result.Dt)
	result.PeakOutflowT = result.PeakInflowT - offset
	result.Delay = result.PeakOutflowT - result.PeakInflowT
	return result
}
