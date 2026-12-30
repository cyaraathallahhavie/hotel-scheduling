package internal

import (
	"os"
	"testing"
)

func TestSortIterativeAndRecursive(t *testing.T) {
	sample := []Booking{
		{ID: 1, Hotel: "City Hotel", RoomType: "A", Start: 10, End: 15},
		{ID: 2, Hotel: "City Hotel", RoomType: "A", Start: 5, End: 8},
		{ID: 3, Hotel: "City Hotel", RoomType: "A", Start: 6, End: 8},
		{ID: 4, Hotel: "City Hotel", RoomType: "A", Start: 1, End: 12},
		{ID: 5, Hotel: "City Hotel", RoomType: "A", Start: 8, End: 10},
		{ID: 6, Hotel: "City Hotel", RoomType: "A", Start: 2, End: 8},
	}

	iter := append([]Booking(nil), sample...)
	rec := append([]Booking(nil), sample...)

	SortIterative(iter)
	SortRecursive(rec)

	for i := 0; i < len(iter); i++ {
		if iter[i] != rec[i] {
			t.Fatalf("hasil berbeda pada indeks %d: iter=%+v, rec=%+v", i, iter[i], rec[i])
		}
		if i > 0 && iter[i].End < iter[i-1].End {
			t.Fatalf("urutan End tidak menaik pada indeks %d: %d < %d", i, iter[i].End, iter[i-1].End)
		}
	}
	t.Log("SortIterative dan SortRecursive menghasilkan urutan End menaik yang identik.")
}

func TestLoadAndSortDataset(t *testing.T) {
	const csvPath = "../data/hotel_bookings.csv"
	if _, err := os.Stat(csvPath); os.IsNotExist(err) {
		t.Skipf("melewati uji dataset: letakkan hotel_bookings.csv di data/ terlebih dahulu")
	}

	allRows, err := LoadBookings(csvPath, false)
	if err != nil {
		t.Fatalf("LoadBookings(false) gagal: %v", err)
	}
	if len(allRows) < 10000 {
		t.Fatalf("jumlah baris terlalu sedikit: %d (minimal 10.000)", len(allRows))
	}

	activeRows, err := LoadBookings(csvPath, true)
	if err != nil {
		t.Fatalf("LoadBookings(true) gagal: %v", err)
	}
	t.Logf("Total baris: %d | Baris aktif (is_canceled == 0): %d", len(allRows), len(activeRows))

	iter := append([]Booking(nil), activeRows...)
	rec := append([]Booking(nil), activeRows...)

	SortIterative(iter)
	SortRecursive(rec)

	for i := 0; i < len(iter); i++ {
		if iter[i] != rec[i] {
			t.Fatalf("perbedaan hasil sort dataset pada indeks %d: iter=%+v, rec=%+v", i, iter[i], rec[i])
		}
		if i > 0 && iter[i].End < iter[i-1].End {
			t.Fatalf("urutan End dataset tidak menaik pada indeks %d", i)
		}
	}
	t.Log("Uji parsing dan konsistensi kedua versi sorting pada dataset berhasil.")
}
