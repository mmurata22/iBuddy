package users

import "time"

type Role string

const (
	RoleTraveler Role = "traveler"
	RoleLocal    Role = "local"
)

// VerificationStatus models where a user is in identity verification.
// No real verification provider is wired up yet - this just reserves the
// states so a provider can be plugged in later without changing how the
// status is stored or surfaced in API responses.
type VerificationStatus string

const (
	VerificationUnverified VerificationStatus = "unverified"
	VerificationPending    VerificationStatus = "pending"
	VerificationVerified   VerificationStatus = "verified"
)

type User struct {
	ID                 int64
	Email              string
	PasswordHash       string
	Role               Role
	VerificationStatus VerificationStatus
	CreatedAt          time.Time
}
