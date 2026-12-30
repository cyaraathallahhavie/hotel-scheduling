package main

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"hotel-scheduling/internal"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	dataPath := "data/hotel_bookings.csv"

	fmt.Println("=== Sistem Penjadwalan Hotel (Interval Scheduling - Greedy) ===")
	allActive, err := internal.LoadBookings(dataPath, true)
	if err != nil {
		fmt.Printf("Gagal memuat dataset (%s): %v\n", dataPath, err)
		return
	}

	filtered := internal.FilterByHotelAndRoom(allActive, "City Hotel", "A")
	bookings := make([]internal.Booking, 0, len(filtered))
	for _, b := range filtered {
		if b.End > b.Start {
			bookings = append(bookings, b)
		}
	}
	if len(bookings) == 0 {
		fmt.Println("Tidak ada data reservasi aktif yang memenuhi filter.")
		return
	}

	fmt.Printf("Berhasil memuat %d data reservasi aktif.\n", len(allActive))
	fmt.Printf("Data skenario (City Hotel, kamar A, durasi > 0 malam): %d baris.\n", len(bookings))

	var lastResults []resultRow

	for {
		fmt.Println("\n--- MENU UTAMA ---")
		fmt.Println("1. Jalankan penjadwalan (iteratif / rekursif / keduanya)")
		fmt.Println("2. Jalankan benchmark penuh (3 skenario, median 7x run)")
		fmt.Println("3. Ekspor hasil menu 1 terakhir ke CSV")
		fmt.Println("4. Keluar")
		fmt.Print("Pilih menu (1-4): ")

		choiceStr, _ := reader.ReadString('\n')
		choice := strings.TrimSpace(choiceStr)

		switch choice {
		case "1":
			fmt.Print("Pilih versi (iteratif/rekursif/keduanya): ")
			verStr, _ := reader.ReadString('\n')
			version := strings.ToLower(strings.TrimSpace(verStr))
			if version != "iteratif" && version != "rekursif" && version != "keduanya" {
				fmt.Println("Versi tidak valid. Pilih iteratif, rekursif, atau keduanya.")
				continue
			}

			fmt.Printf("Masukkan ukuran input n (1 - %d): ", len(bookings))
			nStr, _ := reader.ReadString('\n')
			n, err := strconv.Atoi(strings.TrimSpace(nStr))
			if err != nil || n < 1 || n > len(bookings) {
				fmt.Println("Input n tidak valid.")
				continue
			}

			row, err := runSingleTest(bookings[:n], version)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				continue
			}
			lastResults = []resultRow{row}
			printSummaryTable(lastResults)

		case "2":
			outPath := "hasil/runtime.csv"
			fmt.Println("Menjalankan benchmark (17 ukuran n, 3 skenario, 2 versi, median 7x run)...")
			if err := internal.RunBenchmark(bookings, outPath); err != nil {
				fmt.Printf("Gagal menjalankan benchmark: %v\n", err)
				continue
			}
			if err := printBenchmarkCSV(outPath); err != nil {
				fmt.Printf("Benchmark tersimpan, tetapi gagal membaca tabel (%s): %v\n", outPath, err)
				continue
			}
			fmt.Printf("Hasil benchmark berhasil disimpan ke %s\n", outPath)

		case "3":
			if len(lastResults) == 0 {
				fmt.Println("Belum ada hasil menu 1 untuk diekspor. Jalankan menu 1 terlebih dahulu.")
				continue
			}
			outPath := "hasil/ringkasan_greedy.csv"
			if err := exportCSV(outPath, lastResults); err != nil {
				fmt.Printf("Gagal mengekspor CSV: %v\n", err)
			} else {
				fmt.Printf("Hasil berhasil diekspor ke %s\n", outPath)
			}

		case "4":
			fmt.Println("Program selesai.")
			return

		default:
			fmt.Println("Pilihan tidak valid, silakan masukkan 1-4.")
		}
	}
}

type resultRow struct {
	n           int
	selected    int
	iterTimeMs  float64
	recTimeMs   float64
	ratioRecItr float64
}

func runSingleTest(data []internal.Booking, version string) (resultRow, error) {
	var row resultRow
	row.n = len(data)
	iterSelected := -1
	recSelected := -1

	if version == "iteratif" || version == "keduanya" {
		workIter := make([]internal.Booking, len(data))
		copy(workIter, data)
		start := time.Now()
		internal.SortIterative(workIter)
		res := internal.GreedyIterative(workIter)
		row.iterTimeMs = float64(time.Since(start).Nanoseconds()) / 1e6
		iterSelected = len(res)
		row.selected = iterSelected
	}

	if version == "rekursif" || version == "keduanya" {
		workRec := make([]internal.Booking, len(data))
		copy(workRec, data)
		start := time.Now()
		internal.SortRecursive(workRec)
		res := internal.GreedyRecursive(workRec)
		row.recTimeMs = float64(time.Since(start).Nanoseconds()) / 1e6
		recSelected = len(res)
		row.selected = recSelected
	}

	if version == "keduanya" && iterSelected != recSelected {
		return row, fmt.Errorf("hasil tidak konsisten: iteratif=%d, rekursif=%d", iterSelected, recSelected)
	}

	if row.iterTimeMs > 0 && row.recTimeMs > 0 {
		row.ratioRecItr = row.recTimeMs / row.iterTimeMs
	}

	return row, nil
}

func printSummaryTable(rows []resultRow) {
	fmt.Println("\n-------------------------------------------------------------------------")
	fmt.Printf("%-8s | %-16s | %-14s | %-14s | %-10s\n", "n", "Booking Terpilih", "Iteratif (ms)", "Rekursif (ms)", "Rasio R/I")
	fmt.Println("-------------------------------------------------------------------------")
	for _, r := range rows {
		fmt.Printf("%-8d | %-16d | %-14.6f | %-14.6f | %-10.2f\n",
			r.n, r.selected, r.iterTimeMs, r.recTimeMs, r.ratioRecItr)
	}
	fmt.Println("-------------------------------------------------------------------------")
}

func printBenchmarkCSV(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return err
	}

	fmt.Println("\n-----------------------------------------------------------------------")
	fmt.Printf("%-8s | %-10s | %-10s | %-12s | %-16s\n", "n", "Skenario", "Versi", "Waktu (ms)", "Booking Terpilih")
	fmt.Println("-----------------------------------------------------------------------")
	for i, rec := range rows {
		if i == 0 || len(rec) < 5 {
			continue
		}
		fmt.Printf("%-8s | %-10s | %-10s | %-12s | %-16s\n",
			rec[0], rec[1], rec[2], rec[3], rec[4])
	}
	fmt.Println("-----------------------------------------------------------------------")
	return nil
}

func exportCSV(path string, rows []resultRow) error {
	if err := os.MkdirAll("hasil", os.ModePerm); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	w := csv.NewWriter(f)
	if err := w.Write([]string{"n", "jumlah_terpilih", "waktu_iteratif_ms", "waktu_rekursif_ms", "rasio_rekursif_iteratif"}); err != nil {
		return err
	}
	for _, r := range rows {
		rec := []string{
			strconv.Itoa(r.n),
			strconv.Itoa(r.selected),
			fmt.Sprintf("%.6f", r.iterTimeMs),
			fmt.Sprintf("%.6f", r.recTimeMs),
			fmt.Sprintf("%.4f", r.ratioRecItr),
		}
		if err := w.Write(rec); err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}
