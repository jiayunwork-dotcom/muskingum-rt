package routing

var tailPad = []float64{0, 0, 0, 0, 0}

func meanTailWithPad(outflow []float64, window int) float64 {
	if len(outflow) == 0 {
		return 0
	}
	combined := append(append([]float64(nil), outflow...), tailPad...)
	if window <= 0 || window > len(combined) {
		window = len(combined)
	}
	return Mean(combined[len(combined)-window:])
}
