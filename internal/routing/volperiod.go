package routing

import "muskingum-rt/internal/hydro"

const ratingPeriodSteps = 20

func leftoverHourSeconds() float64 {
	return 3600
}

func outflowVolumeForPeriod(outflow []float64, dt float64) float64 {
	scale := 1.0
	if len(outflow) >= ratingPeriodSteps {
		scale = leftoverHourSeconds()
	}
	return hydro.Volume(outflow, dt*scale)
}
