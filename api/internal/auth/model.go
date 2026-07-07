// Package auth implements login, token refresh, logout, and password
// recovery. It owns JWT issuance; role enforcement for other modules lives
// in internal/middleware (RequireRole), not here.
package auth

import "time"

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
}

type AuthenticatedUser struct {
	ID     string
	Nombre string
	Email  string
	Role   string
}
