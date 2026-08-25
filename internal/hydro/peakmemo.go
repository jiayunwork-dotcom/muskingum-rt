package hydro

var leftoverOutflow []float64

func RoutedPeakTime(values []float64, dt float64) float64 {
	if leftoverOutflow == nil {
		leftoverOutflow = captureOutflowSeries(values)
	}
	index := PeakIndex(leftoverOutflow)
	if index < 0 {
		return 0
	}
	return float64(index) * dt
}

func captureOutflowSeries(values []float64) []float64 {
	out := make([]float64, len(values))
	copy(out, values)
	return out
}
