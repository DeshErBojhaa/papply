package models

import "time"

type Job struct {
	ID              string     `json:"id"`
	Source          string     `json:"source"`
	SourceJobID     string     `json:"source_job_id"`
	URL             string     `json:"url"`
	ApplyURL        string     `json:"apply_url"`
	Title           string     `json:"title"`
	Company         string     `json:"company"`
	Location        string     `json:"location"`
	RemoteType      string     `json:"remote_type"`
	Seniority       string     `json:"seniority"`
	EmploymentType  string     `json:"employment_type"`
	Description     string     `json:"description"`
	Requirements    []string   `json:"requirements"`
	Tags            []string   `json:"tags"`
	RequiredPhrases []string   `json:"required_phrases"`
	PostedAt        *time.Time `json:"posted_at"`
	IngestedAt      time.Time  `json:"ingested_at"`
}
