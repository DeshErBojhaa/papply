package models

import "time"

type User struct {
	ID             string
	Email          string
	PlanTier       string
	Region         string
	PreferredRoles []string
	RemoteOnly     bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
