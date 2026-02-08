package models

import "time"

type Application struct {
	ID            string
	UserID        string
	JobID         string
	ResumeID      string
	Status        string
	CoverLetter   string
	FormAnswers   map[string]string
	SubmittedAt   *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type ApplicationEvent struct {
	ID            string
	ApplicationID string
	EventType     string
	Metadata      map[string]string
	CreatedAt     time.Time
}
