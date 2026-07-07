// Package users provides admin-only CRUD over operator/supervisor/admin
// accounts. Login/token concerns live in internal/auth, not here.
package users

import "time"

type User struct {
	ID        string    `json:"id"`
	Nombre    string    `json:"nombre"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Activo    bool      `json:"activo"`
	CreatedAt time.Time `json:"created_at"`
}
