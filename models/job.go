package models

import "time"

type Job struct {
	ID         int64
	Name       string
	Stage      string
	Status     string
	Duration   float64 // seconds
	Runner     string
	StartedAt  time.Time
	FinishedAt time.Time
	WebURL     string
}
