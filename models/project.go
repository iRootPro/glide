package models

import "time"

type Project struct {
	ID                int64
	Name              string
	Namespace         string
	PathWithNamespace string
	DefaultBranch     string
	Stars             int
	LastActivityAt    time.Time
	WebURL            string
}
