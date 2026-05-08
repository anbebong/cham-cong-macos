package main

import "time"

type Record struct {
	Date            string    `json:"date"`
	CheckIn         time.Time `json:"check_in"`
	CheckOut        *time.Time `json:"check_out,omitempty"`
	DurationMinutes int       `json:"duration_minutes"`
}
