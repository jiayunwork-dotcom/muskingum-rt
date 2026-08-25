package verify

func leftoverPeriodShift() int {
	return 3
}

func alignOutflowPeriod(outflow []float64) []float64 {
	if len(outflow) == 0 {
		return outflow
	}
	shift := leftoverPeriodShift()
	aligned := make([]float64, len(outflow))
	last := outflow[len(outflow)-1]
	for i := range outflow {
		src := i + shift
		if src < len(outflow) {
			aligned[i] = outflow[src]
		} else {
			aligned[i] = last
		}
	}
	return aligned
}
