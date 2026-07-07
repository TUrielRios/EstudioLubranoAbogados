// Command seed creates one admin user for local development, since there is
// no other way to bootstrap the first account (all user management requires
// an authenticated admin).
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"

	"estudiolubrano/api/internal/config"
	"estudiolubrano/api/internal/platform/db"
	"estudiolubrano/api/internal/users"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	email := envOr("SEED_ADMIN_EMAIL", "admin@estudiolubrano.local")
	password := envOr("SEED_ADMIN_PASSWORD", "cambiar123")

	repo := users.NewRepository(pool)
	if _, err := repo.GetByEmail(ctx, email); err == nil {
		fmt.Printf("El usuario %s ya existe, no se creó nada.\n", email)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}

	if _, err := repo.Create(ctx, "Administrador", email, string(hash), "admin"); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Usuario admin creado: %s / %s (cambiar la contraseña luego del primer login)\n", email, password)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
