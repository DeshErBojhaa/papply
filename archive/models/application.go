package models

import "time"

type Application struct {
	ID          string            `json:"id"`
	UserID      string            `json:"user_id"`
	JobID       string            `json:"job_id"`
	ResumeID    string            `json:"resume_id"`
	Status      string            `json:"status"`
	CoverLetter string            `json:"cover_letter"`
	FormAnswers map[string]string `json:"form_answers"`
	SubmittedAt *time.Time        `json:"submitted_at"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type ApplicationEvent struct {
	ID            string            `json:"id"`
	ApplicationID string            `json:"application_id"`
	EventType     string            `json:"event_type"`
	Metadata      map[string]string `json:"metadata"`
	CreatedAt     time.Time         `json:"created_at"`
}
