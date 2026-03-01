package models

import "time"

type User struct {
	ID             string    `json:"id"`
	Email          string    `json:"email"`
	PlanTier       string    `json:"plan_tier"`
	Region         string    `json:"region"`
	PreferredRoles []string  `json:"preferred_roles"`
	RemoteOnly     bool      `json:"remote_only"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}
