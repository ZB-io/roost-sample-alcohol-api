package user

import "time"

// User is our core identity record.
type User struct {
	ID           string
	Email        string
	PasswordHash string
	DOB          time.Time
	State        string // two-letter US state code, for jurisdiction
	EmailVerified bool
	CreatedAt    time.Time
}

// SignupRequest is the accepted subset of a signup payload.
// EXPLICIT allow-list — we do NOT include IsAdmin or other
// privilege-escalation fields from the client (see SECURITY.md mass
// assignment).
type SignupRequest struct {
	Email    string    `json:"email"`
	Password string    `json:"password"`
	DOB      time.Time `json:"dob"`
	State    string    `json:"state"`
}
