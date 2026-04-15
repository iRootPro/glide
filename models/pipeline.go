package models

import "time"

type Pipeline struct {
	ID        int64
	IID       int64
	ProjectID int64
	Status    string
	Ref       string
	Source    string
	SHA       string
	WebURL    string
	CreatedAt time.Time
	UpdatedAt time.Time

	// Populated only from /pipelines/:id, not list endpoints.
	Author   string
	Duration int64 // seconds
}
