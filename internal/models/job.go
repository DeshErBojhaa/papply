package models

import "time"

type Job struct {
	ID              string
	Source          string
	SourceJobID     string
	URL             string
	ApplyURL        string
	Title           string
	Company         string
	Location        string
	RemoteType      string
	Seniority       string
	EmploymentType  string
	Description     string
	Requirements    []string
	Tags            []string
	RequiredPhrases []string
	PostedAt        *time.Time
	IngestedAt      time.Time
}
