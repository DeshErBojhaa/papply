package models

import "time"

type Resume struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Label     string    `json:"label"`
	FocusRole string    `json:"focus_role"`
	FileURL   string    `json:"file_url"`
	FileHash  string    `json:"file_hash"`
	IsPrimary bool      `json:"is_primary"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
