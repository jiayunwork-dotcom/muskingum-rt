package hydro

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"strconv"
)

type Series struct {
	Name   string    `json:"name"`
	Values []float64 `json:"values"`
}

func Triangle(peak, base float64, n int) []float64 {
	if n <= 1 {
		return []float64{base}
	}
	values := make([]float64, n)
	rise := n / 2
	if rise <= 0 {
		rise = 1
	}
	for i := 0; i < n; i++ {
		if i < rise {
			values[i] = base + float64(i)*(peak-base)/float64(rise)
		} else if rise == n-1 {
			values[i] = base
		} else {
			values[i] = peak - float64(i-rise)*(peak-base)/float64(n-1-rise)
		}
	}
	return values
}

func Constant(value float64, n int) []float64 {
	values := make([]float64, n)
	for i := range values {
		values[i] = value
	}
	return values
}

func Rectangular(peak, base float64, width, n int) []float64 {
	values := make([]float64, n)
	for i := range values {
		if i < width {
			values[i] = peak
		} else {
			values[i] = base
		}
	}
	return values
}

func Sine(amplitude, offset float64, n int) []float64 {
	values := make([]float64, n)
	for i := range values {
		values[i] = offset + amplitude*math.Sin(2*math.Pi*float64(i)/float64(n))
	}
	return values
}

func Volume(values []float64, dt float64) float64 {
	total := 0.0
	for _, value := range values {
		total += value * dt
	}
	return total
}

func PeakIndex(values []float64) int {
	if len(values) == 0 {
		return -1
	}
	index := 0
	for i, value := range values {
		if value > values[index] {
			index = i
		}
	}
	return index
}

func PeakValue(values []float64) float64 {
	index := PeakIndex(values)
	if index < 0 {
		return 0
	}
	return values[index]
}

func Mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, value := range values {
		sum += value
	}
	return sum / float64(len(values))
}

func Stddev(values []float64) float64 {
	if len(values) < 2 {
		return 0
	}
	mean := Mean(values)
	variance := 0.0
	for _, value := range values {
		delta := value - mean
		variance += delta * delta
	}
	return math.Sqrt(variance / float64(len(values)-1))
}

func Max(values []float64) float64 {
	return PeakValue(values)
}

func Min(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	min := values[0]
	for _, value := range values {
		if value < min {
			min = value
		}
	}
	return min
}

func Range(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	return Max(values) - Min(values)
}

func IsNonNegative(values []float64) bool {
	for _, value := range values {
		if value < 0 {
			return false
		}
	}
	return true
}

func IsFinite(values []float64) bool {
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return true
}

func Duration(values []float64, dt float64) float64 {
	return float64(len(values)-1) * dt
}

func ToTimes(values []float64, dt float64) []float64 {
	times := make([]float64, len(values))
	for i := range values {
		times[i] = float64(i) * dt
	}
	return times
}

func SaveCSV(path string, values []float64, dt float64) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	if err := writer.Write([]string{"t", "q"}); err != nil {
		return err
	}
	for i, value := range values {
		if err := writer.Write([]string{
			strconv.FormatFloat(float64(i)*dt, 'g', -1, 64),
			strconv.FormatFloat(value, 'g', -1, 64),
		}); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func LoadCSV(path string) ([]float64, float64, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer file.Close()
	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, 0, err
	}
	values := make([]float64, 0, len(records)-1)
	dt := 1.0
	firstTime := 0.0
	timeCount := 0
	for i, record := range records {
		if i == 0 {
			continue
		}
		if len(record) != 2 {
			return nil, 0, fmt.Errorf("row %d has %d columns", i, len(record))
		}
		t, err := strconv.ParseFloat(record[0], 64)
		if err != nil {
			return nil, 0, err
		}
		value, err := strconv.ParseFloat(record[1], 64)
		if err != nil {
			return nil, 0, err
		}
		if i == 1 {
			firstTime = t
			timeCount = 1
		} else if i == 2 && timeCount == 1 {
			dt = t - firstTime
		}
		values = append(values, value)
	}
	return values, dt, nil
}

func SaveJSON(path string, series Series) error {
	data, err := json.MarshalIndent(series, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func LoadJSON(path string) (Series, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Series{}, err
	}
	var series Series
	if err := json.Unmarshal(data, &series); err != nil {
		return Series{}, fmt.Errorf("parse %s: %w", path, err)
	}
	return series, nil
}

func FormatSeries(values []float64) string {
	out := ""
	for i, value := range values {
		out += fmt.Sprintf("%d %.6g\n", i, value)
	}
	return out
}

func Summary(values []float64, dt float64) string {
	return fmt.Sprintf(
		"n=%d peak=%.6g @ %.4g s volume=%.6g",
		len(values), PeakValue(values), float64(PeakIndex(values))*dt, Volume(values, dt),
	)
}

func Last(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	return values[len(values)-1]
}

func First(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	return values[0]
}

func RiseTime(values []float64, dt float64) float64 {
	index := PeakIndex(values)
	if index < 0 {
		return 0
	}
	return float64(index) * dt
}

func RecessionTime(values []float64, dt float64) float64 {
	index := PeakIndex(values)
	if index < 0 || len(values) == 0 {
		return 0
	}
	return float64(len(values)-1-index) * dt
}

func ShapeRatio(values []float64) float64 {
	return RiseTime(values, 1) / math.Max(1, RecessionTime(values, 1))
}

func Delta(values []float64) []float64 {
	if len(values) < 2 {
		return []float64{0}
	}
	out := make([]float64, len(values)-1)
	for i := 0; i < len(values)-1; i++ {
		out[i] = values[i+1] - values[i]
	}
	return out
}

func Cumulative(values []float64) []float64 {
	out := make([]float64, len(values))
	sum := 0.0
	for i, value := range values {
		sum += value
		out[i] = sum
	}
	return out
}

func Normalize(values []float64) []float64 {
	max := Max(values)
	if max == 0 {
		return append([]float64(nil), values...)
	}
	out := make([]float64, len(values))
	for i, value := range values {
		out[i] = value / max
	}
	return out
}

func Round(values []float64, digits int) []float64 {
	scale := math.Pow(10, float64(digits))
	out := make([]float64, len(values))
	for i, value := range values {
		out[i] = math.Round(value*scale) / scale
	}
	return out
}

func Sum(values []float64) float64 {
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total
}

func TotalDuration(values []float64, dt float64) float64 {
	return Duration(values, dt)
}

func IsEmpty(values []float64) bool {
	return len(values) == 0
}

func Copy(values []float64) []float64 {
	return append([]float64(nil), values...)
}

func Equals(left, right []float64, tolerance float64) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if math.Abs(left[i]-right[i]) > tolerance {
			return false
		}
	}
	return true
}

func Shift(values []float64, count int) []float64 {
	if count <= 0 {
		return Copy(values)
	}
	out := make([]float64, len(values))
	for i := 0; i < len(values); i++ {
		if i >= count {
			out[i] = values[i-count]
		} else {
			out[i] = values[0]
		}
	}
	return out
}

func Smooth(values []float64, window int) []float64 {
	if window <= 1 {
		return Copy(values)
	}
	out := make([]float64, len(values))
	for i := range values {
		start := i - window/2
		end := i + window/2 + 1
		if start < 0 {
			start = 0
		}
		if end > len(values) {
			end = len(values)
		}
		out[i] = Mean(values[start:end])
	}
	return out
}

func Clamp(values []float64, min, max float64) []float64 {
	out := make([]float64, len(values))
	for i, value := range values {
		if value < min {
			value = min
		}
		if value > max {
			value = max
		}
		out[i] = value
	}
	return out
}

func Median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j] < sorted[j-1]; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2
}

func Percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]float64(nil), values...)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j] < sorted[j-1]; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	index := int(p * float64(len(sorted)-1))
	return sorted[index]
}

func Ratio(left, right float64) float64 {
	if right == 0 {
		return 0
	}
	return left / right
}

func PeakReduction(inflow, outflow []float64) float64 {
	return 1 - Ratio(PeakValue(outflow), PeakValue(inflow))
}

func DelaySteps(inflow, outflow []float64) int {
	return PeakIndex(outflow) - PeakIndex(inflow)
}
