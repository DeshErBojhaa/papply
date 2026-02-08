package models

import "time"

type Resume struct {
	ID         string
	UserID     string
	Label      string
	FocusRole  string
	FileURL    string
	FileHash   string
	IsPrimary  bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
