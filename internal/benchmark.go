package internal

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"
)

var benchmarkSizes = []int{1, 10, 20, 50, 100, 200, 500, 1000, 2000, 3000, 4000, 5000, 6000, 7000, 8000, 9000, 10000}

type benchmarkResult struct {
	N             int
	Scenario      string
	Version       string
	TimeMS        float64
	SelectedCount int
}

func RunBenchmark(bookings []Booking, outputPath string) error {
	if len(bookings) == 0 {
		return fmt.Errorf("dataset kosong: benchmark tidak dapat dijalankan")
	}

	results := make([]benchmarkResult, 0, len(benchmarkSizes)*3*2)
	scenarios := []string{"acak", "terbaik", "terburuk"}

	for _, n := range benchmarkSizes {
		if n > len(bookings) {
			continue
		}
		base := append([]Booking(nil), bookings[:n]...)

		for _, scenario := range scenarios {
			scenarioData := prepareBenchmarkScenario(base, scenario)

			for _, version := range []string{"iteratif", "rekursif"} {
				times := make([]float64, 0, 7)
				selectedCount := -1

				for repeat := 0; repeat < 7; repeat++ {
					work := append([]Booking(nil), scenarioData...)

					start := time.Now()
					var selected []Booking
					if version == "iteratif" {
						SortIterative(work)
						selected = GreedyIterative(work)
					} else {
						SortRecursive(work)
						selected = GreedyRecursive(work)
					}
					elapsed := time.Since(start)

					times = append(times, float64(elapsed.Nanoseconds())/1e6)
					if selectedCount == -1 {
						selectedCount = len(selected)
					} else if selectedCount != len(selected) {
						return fmt.Errorf("hasil seleksi tidak konsisten pada n=%d, skenario=%s, versi=%s", n, scenario, version)
					}
				}

				results = append(results, benchmarkResult{
					N:             n,
					Scenario:      scenario,
					Version:       version,
					TimeMS:        medianFloat64(times),
					SelectedCount: selectedCount,
				})
			}
		}
	}

	return writeBenchmarkCSV(outputPath, results)
}

func prepareBenchmarkScenario(data []Booking, scenario string) []Booking {
	prepared := append([]Booking(nil), data...)

	switch scenario {
	case "acak":
	case "terbaik":
		sort.SliceStable(prepared, func(i, j int) bool {
			if prepared[i].End != prepared[j].End {
				return prepared[i].End < prepared[j].End
			}
			return prepared[i].Start < prepared[j].Start
		})
	case "terburuk":
		sort.SliceStable(prepared, func(i, j int) bool {
			if prepared[i].End != prepared[j].End {
				return prepared[i].End > prepared[j].End
			}
			return prepared[i].Start > prepared[j].Start
		})
	}
	return prepared
}

func medianFloat64(values []float64) float64 {
	sorted := append([]float64(nil), values...)
	sort.Float64s(sorted)
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}
	return (sorted[middle-1] + sorted[middle]) / 2
}

func writeBenchmarkCSV(path string, results []benchmarkResult) error {
	dir := "hasil"
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("gagal membuat CSV %q: %w", path, err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	if err := writer.Write([]string{"n", "skenario", "versi", "waktu_ms", "jumlah_terpilih"}); err != nil {
		return err
	}
	for _, result := range results {
		record := []string{
			strconv.Itoa(result.N),
			result.Scenario,
			result.Version,
			strconv.FormatFloat(result.TimeMS, 'f', 6, 64),
			strconv.Itoa(result.SelectedCount),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return err
	}
	return nil
}
