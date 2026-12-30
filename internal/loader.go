package internal

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

type Booking struct {
	ID       int
	Hotel    string
	RoomType string
	Start    int
	End      int
}

var epochBase = time.Date(2015, time.January, 1, 0, 0, 0, 0, time.UTC)

var monthMap = map[string]time.Month{
	"january":   time.January,
	"february":  time.February,
	"march":     time.March,
	"april":     time.April,
	"may":       time.May,
	"june":      time.June,
	"july":      time.July,
	"august":    time.August,
	"september": time.September,
	"october":   time.October,
	"november":  time.November,
	"december":  time.December,
}

func LoadBookings(filePath string, excludeCanceled bool) ([]Booking, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("gagal membuka file CSV %q: %w", filePath, err)
	}
	defer file.Close()

	reader := csv.NewReader(file)

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("gagal membaca header CSV: %w", err)
	}

	colIndex := make(map[string]int, len(header))
	for i, col := range header {
		name := strings.TrimSpace(col)
		if i == 0 {
			name = strings.TrimPrefix(name, "\ufeff")
		}
		colIndex[strings.ToLower(name)] = i
	}

	requiredCols := []string{
		"hotel",
		"is_canceled",
		"arrival_date_year",
		"arrival_date_month",
		"arrival_date_day_of_month",
		"stays_in_weekend_nights",
		"stays_in_week_nights",
		"reserved_room_type",
	}
	for _, col := range requiredCols {
		if _, ok := colIndex[col]; !ok {
			return nil, fmt.Errorf("kolom wajib %q tidak ditemukan di header CSV", col)
		}
	}

	var bookings []Booking
	rowNumber := 0

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error membaca baris data ke-%d: %w", rowNumber+1, err)
		}
		rowNumber++

		isCanceledStr := strings.TrimSpace(record[colIndex["is_canceled"]])
		isCanceled, err := strconv.Atoi(isCanceledStr)
		if err != nil {
			return nil, fmt.Errorf("nilai is_canceled tidak valid pada baris %d: %q", rowNumber, isCanceledStr)
		}
		if excludeCanceled && isCanceled == 1 {
			continue
		}

		year, err := strconv.Atoi(strings.TrimSpace(record[colIndex["arrival_date_year"]]))
		if err != nil {
			return nil, fmt.Errorf("arrival_date_year tidak valid pada baris %d: %w", rowNumber, err)
		}

		monthKey := strings.ToLower(strings.TrimSpace(record[colIndex["arrival_date_month"]]))
		month, ok := monthMap[monthKey]
		if !ok {
			return nil, fmt.Errorf("arrival_date_month tidak dikenal pada baris %d: %q", rowNumber, monthKey)
		}

		day, err := strconv.Atoi(strings.TrimSpace(record[colIndex["arrival_date_day_of_month"]]))
		if err != nil {
			return nil, fmt.Errorf("arrival_date_day_of_month tidak valid pada baris %d: %w", rowNumber, err)
		}

		arrivalDate := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		if arrivalDate.Year() != year || arrivalDate.Month() != month || arrivalDate.Day() != day {
			return nil, fmt.Errorf("tanggal kalender tidak valid pada baris %d: %d-%s-%d", rowNumber, year, monthKey, day)
		}

		start := int((arrivalDate.Unix() - epochBase.Unix()) / 86400)

		weekendNights, err := strconv.Atoi(strings.TrimSpace(record[colIndex["stays_in_weekend_nights"]]))
		if err != nil {
			return nil, fmt.Errorf("stays_in_weekend_nights tidak valid pada baris %d: %w", rowNumber, err)
		}
		weekNights, err := strconv.Atoi(strings.TrimSpace(record[colIndex["stays_in_week_nights"]]))
		if err != nil {
			return nil, fmt.Errorf("stays_in_week_nights tidak valid pada baris %d: %w", rowNumber, err)
		}

		totalNights := weekendNights + weekNights
		if totalNights < 0 {
			continue
		}

		end := start + totalNights

		hotel := strings.TrimSpace(record[colIndex["hotel"]])
		roomType := strings.TrimSpace(record[colIndex["reserved_room_type"]])

		bookings = append(bookings, Booking{
			ID:       rowNumber,
			Hotel:    hotel,
			RoomType: roomType,
			Start:    start,
			End:      end,
		})
	}

	return bookings, nil
}

func FilterByHotelAndRoom(bookings []Booking, hotel, roomType string) []Booking {
	hotel = strings.TrimSpace(hotel)
	roomType = strings.TrimSpace(roomType)

	result := make([]Booking, 0)
	for _, b := range bookings {
		if hotel != "" && !strings.EqualFold(b.Hotel, hotel) {
			continue
		}
		if roomType != "" && !strings.EqualFold(b.RoomType, roomType) {
			continue
		}
		result = append(result, b)
	}
	return result
}
