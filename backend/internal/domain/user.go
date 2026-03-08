// Package domain defines shared domain types used across store, service, and handler layers.
package domain

import "time"

// User represents an authenticated application user with a decrypted plaintext email.
type User struct {
	ID                string
	Email             string // Decrypted plaintext email
	Name              string
	PlanTier          string
	Region            string
	PreferredRoles    []string
	Skills            []string
	Seniority         string
	RemotePref        string
	EmploymentPref    string
	Onboarded         bool
	TermsAcceptedAt   *time.Time
	NotificationPrefs map[string]bool
	CreatedAt         time.Time
	UpdatedAt         time.Time
}
