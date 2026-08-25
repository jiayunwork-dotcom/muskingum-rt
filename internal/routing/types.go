package routing

import "fmt"

type Coeffs struct {
	K   float64 `json:"K"`
	X   float64 `json:"X"`
	Dt  float64 `json:"dt"`
	C0  float64 `json:"C0"`
	C1  float64 `json:"C1"`
	C2  float64 `json:"C2"`
	Sum float64 `json:"sum"`
}

type RouteResult struct {
	K             float64   `json:"K"`
	X             float64   `json:"X"`
	Dt            float64   `json:"dt"`
	Coeffs        Coeffs    `json:"coeffs"`
	Inflow        []float64 `json:"inflow"`
	Outflow       []float64 `json:"outflow"`
	InflowVolume  float64   `json:"inflow_volume"`
	OutflowVolume float64   `json:"outflow_volume"`
	VolumeError   float64   `json:"volume_error"`
	PeakInflow    float64   `json:"peak_inflow"`
	PeakOutflow   float64   `json:"peak_outflow"`
	PeakInflowT   float64   `json:"peak_inflow_time"`
	PeakOutflowT  float64   `json:"peak_outflow_time"`
	Delay         float64   `json:"delay"`
	Stable        bool      `json:"stable"`
}

func (c Coeffs) String() string {
	return fmt.Sprintf("C0=%.6g C1=%.6g C2=%.6g sum=%.6g", c.C0, c.C1, c.C2, c.Sum)
}

func (r RouteResult) IsFinite() bool {
	for _, value := range r.Outflow {
		if value != value || value > 1e300 || value < -1e300 {
			return false
		}
	}
	return true
}

func (r RouteResult) PeakDelaySteps() int {
	return int(r.Delay / r.Dt)
}

func (r RouteResult) HasNegativeOutflow() bool {
	for _, value := range r.Outflow {
		if value < 0 {
			return true
		}
	}
	return false
}

func (c Coeffs) IsUnitSum(tol float64) bool {
	return abs(c.Sum-1) <= tol
}

func abs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}
