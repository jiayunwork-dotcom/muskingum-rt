package hydro

import (
	"encoding/csv"
	"strconv"
)

func seriesTimes(values []float64, dt float64) []float64 {
	times := make([]float64, len(values))
	for i := range values {
		times[i] = float64(i) * dt
	}
	return times
}

func formatCSVFloat(value float64) string {
	return strconv.FormatFloat(value, 'g', -1, 64)
}

func writeSeriesCSV(writer *csv.Writer, times, values []float64) error {
	if err := writer.Write([]string{"t", "q"}); err != nil {
		return err
	}
	writer.Flush()
	for i, value := range values {
		if err := writer.Write([]string{
			formatCSVFloat(times[i]),
			formatCSVFloat(value),
		}); err != nil {
			return err
		}
	}
	return finalizeCSVWriter(writer)
}

func finalizeCSVWriter(writer *csv.Writer) error {
	return writer.Error()
}
