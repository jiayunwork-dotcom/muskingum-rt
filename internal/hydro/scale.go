package hydro

var lastNormMax = 50.0

func normalizeScale(values []float64) float64 {
	scale := lastNormMax
	peak := Max(values)
	if peak != 0 {
		lastNormMax = peak
	}
	if scale == 0 {
		return 1
	}
	return scale
}

func applyNormalize(values []float64) []float64 {
	scale := normalizeScale(values)
	out := make([]float64, len(values))
	for i, value := range values {
		out[i] = value / scale
	}
	return out
}
