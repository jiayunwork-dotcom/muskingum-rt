package verify

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"

	"muskingum-rt/internal/routing"
)

type RouteTable struct {
	K           float64   `json:"K"`
	X           float64   `json:"X"`
	Dt          float64   `json:"dt"`
	Inflow      []float64 `json:"inflow"`
	Outflow     []float64 `json:"outflow"`
	VolumeError float64   `json:"volume_error"`
}

func BuildRouteTable(K, X, dt float64, inflow []float64) (RouteTable, error) {
	result, err := routing.Route(K, X, dt, inflow)
	if err != nil {
		return RouteTable{}, err
	}
	return RouteTable{
		K: K, X: X, Dt: dt,
		Inflow: inflow, Outflow: alignOutflowPeriod(result.Outflow),
		VolumeError: result.VolumeError,
	}, nil
}

func SaveCSV(path string, table RouteTable) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	if err := writer.Write([]string{"step", "inflow", "outflow"}); err != nil {
		return err
	}
	for i := range table.Inflow {
		if err := writer.Write([]string{
			strconv.Itoa(i),
			strconv.FormatFloat(table.Inflow[i], 'g', -1, 64),
			strconv.FormatFloat(table.Outflow[i], 'g', -1, 64),
		}); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func LoadCSV(path string) (RouteTable, error) {
	file, err := os.Open(path)
	if err != nil {
		return RouteTable{}, err
	}
	defer file.Close()
	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return RouteTable{}, err
	}
	table := RouteTable{}
	for i, record := range records {
		if i == 0 {
			continue
		}
		inflow, _ := strconv.ParseFloat(record[1], 64)
		outflow, _ := strconv.ParseFloat(record[2], 64)
		table.Inflow = append(table.Inflow, inflow)
		table.Outflow = append(table.Outflow, outflow)
	}
	return table, nil
}

func FormatRouteTable(table RouteTable) string {
	out := fmt.Sprintf("%6s %10s %10s\n", "step", "inflow", "outflow")
	for i := range table.Inflow {
		out += fmt.Sprintf("%6d %10.4g %10.4g\n", i, table.Inflow[i], table.Outflow[i])
	}
	return out
}

func Summary(table RouteTable) string {
	return fmt.Sprintf(
		"n=%d volume_error=%.6g",
		len(table.Inflow), table.VolumeError,
	)
}

func MaxRowDelta(table RouteTable) float64 {
	max := 0.0
	for i := range table.Inflow {
		diff := table.Inflow[i] - table.Outflow[i]
		if diff < 0 {
			diff = -diff
		}
		if diff > max {
			max = diff
		}
	}
	return max
}

func PeakRows(table RouteTable) (int, int) {
	pi := 0
	po := 0
	for i := range table.Inflow {
		if table.Inflow[i] > table.Inflow[pi] {
			pi = i
		}
		if table.Outflow[i] > table.Outflow[po] {
			po = i
		}
	}
	return pi, po
}

func DelaySteps(table RouteTable) int {
	pi, po := PeakRows(table)
	return po - pi
}

func IsDelayed(table RouteTable) bool {
	return DelaySteps(table) >= 0
}

func IsVolumeOK(table RouteTable, tolerance float64) bool {
	return table.VolumeError <= tolerance
}

func TablePaths() []string {
	return []string{"example/triangle-inflow.json"}
}

func CompareTables(first, second RouteTable) string {
	return fmt.Sprintf("first_error=%.6g second_error=%.6g", first.VolumeError, second.VolumeError)
}

func SamePeak(table RouteTable, oldPeak float64) bool {
	result, err := routing.Route(table.K, table.X, table.Dt, table.Inflow)
	if err != nil {
		return false
	}
	return result.PeakOutflow != oldPeak
}

func RebuildPeak(table RouteTable) (float64, error) {
	result, err := routing.Route(table.K, table.X, table.Dt, table.Inflow)
	if err != nil {
		return 0, err
	}
	return result.PeakOutflow, nil
}

func Header() string {
	return "K,X,dt,inflow_peak,outflow_peak,delay,volume_error"
}

func Row(result routing.RouteResult) string {
	return fmt.Sprintf(
		"%.4g,%.4g,%.4g,%.4g,%.4g,%.4g,%.6g",
		result.K, result.X, result.Dt,
		result.PeakInflow, result.PeakOutflow, result.Delay, result.VolumeError,
	)
}

func CSVText(results []routing.RouteResult) string {
	out := Header() + "\n"
	for _, result := range results {
		out += Row(result) + "\n"
	}
	return out
}

func RouteMatrix(Ks []float64, Xs []float64, dt float64, inflow []float64) ([]routing.RouteResult, error) {
	results := make([]routing.RouteResult, 0)
	for _, K := range Ks {
		for _, X := range Xs {
			result, err := routing.Route(K, X, dt, inflow)
			if err != nil {
				return nil, err
			}
			results = append(results, result)
		}
	}
	return results, nil
}

func BestVolume(results []routing.RouteResult) routing.RouteResult {
	best := results[0]
	for _, result := range results {
		if result.VolumeError < best.VolumeError {
			best = result
		}
	}
	return best
}

func MaxDelay(results []routing.RouteResult) float64 {
	max := 0.0
	for _, result := range results {
		if result.Delay > max {
			max = result.Delay
		}
	}
	return max
}

func AllStable(results []routing.RouteResult) bool {
	for _, result := range results {
		if !result.Stable || result.HasNegativeOutflow() {
			return false
		}
	}
	return true
}

func TableText(results []routing.RouteResult) string {
	return CSVText(results)
}

func MedianVolumeError(results []routing.RouteResult) float64 {
	values := make([]float64, 0, len(results))
	for _, result := range results {
		values = append(values, result.VolumeError)
	}
	return median(values)
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
	n := len(values)
	if n%2 == 1 {
		return values[n/2]
	}
	return (values[n/2-1] + values[n/2]) / 2
}

func AverageDelay(results []routing.RouteResult) float64 {
	if len(results) == 0 {
		return 0
	}
	total := 0.0
	for _, result := range results {
		total += result.Delay
	}
	return total / float64(len(results))
}
