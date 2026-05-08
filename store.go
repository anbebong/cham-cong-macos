package main

import (
	"encoding/json"
	"os"
	"time"
)

const dataFile = "records.json"

func loadRecords() ([]Record, error) {
	data, err := os.ReadFile(dataFile)
	if os.IsNotExist(err) {
		return []Record{}, nil
	}
	if err != nil {
		return nil, err
	}
	var records []Record
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}
	return records, nil
}

func saveRecords(records []Record) error {
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataFile, data, 0644)
}

func todayKey() string {
	return time.Now().Format("2006-01-02")
}

func findTodayRecord(records []Record) (int, *Record) {
	today := todayKey()
	for i, r := range records {
		if r.Date == today {
			return i, &records[i]
		}
	}
	return -1, nil
}

// checkIn creates or updates today's record with check-in time.
func checkIn() error {
	records, err := loadRecords()
	if err != nil {
		return err
	}
	_, rec := findTodayRecord(records)
	if rec != nil {
		return nil // already checked in
	}
	now := time.Now()
	records = append(records, Record{
		Date:    todayKey(),
		CheckIn: now,
	})
	return saveRecords(records)
}

// checkOut sets check-out time and calculates duration.
func checkOut() error {
	records, err := loadRecords()
	if err != nil {
		return err
	}
	idx, rec := findTodayRecord(records)
	if rec == nil || rec.CheckOut != nil {
		return nil
	}
	now := time.Now()
	records[idx].CheckOut = &now
	records[idx].DurationMinutes = int(now.Sub(rec.CheckIn).Minutes())
	return saveRecords(records)
}

// todayStatus returns check-in time and total worked minutes today.
func todayStatus() (checkedIn bool, checkInTime time.Time, totalMinutes int) {
	records, _ := loadRecords()
	_, rec := findTodayRecord(records)
	if rec == nil {
		return false, time.Time{}, 0
	}
	if rec.CheckOut != nil {
		return false, rec.CheckIn, rec.DurationMinutes
	}
	worked := int(time.Since(rec.CheckIn).Minutes())
	return true, rec.CheckIn, worked
}
