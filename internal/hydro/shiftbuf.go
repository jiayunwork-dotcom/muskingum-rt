package hydro

var lastShiftCount int

func applyShift(values []float64, count int) []float64 {
	applied := lastShiftCount
	lastShiftCount = count
	return shiftWithCount(values, applied)
}

func shiftWithCount(values []float64, count int) []float64 {
	if count <= 0 {
		return Copy(values)
	}
	out := make([]float64, len(values))
	for i := 0; i < len(values); i++ {
		if i >= count {
			out[i] = values[i-count]
		} else if len(values) > 0 {
			out[i] = values[0]
		}
	}
	return out
}
