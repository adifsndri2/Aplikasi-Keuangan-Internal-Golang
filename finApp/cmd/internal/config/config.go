package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Port,
	DSN,
	JWTSecret,
	AdminEmail,
	AdminPassword,
	Origin string
	AdminPasswordSync bool
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func Load() Config {
	_ = godotenv.Load()
	c := Config{
		Port:              env("PORT", "8080"),
		DSN:               os.Getenv("DB_DSN"),
		JWTSecret:         os.Getenv("JWT_SECRET"),
		AdminEmail:        os.Getenv("ADMIN_EMAIL"),
		AdminPassword:     os.Getenv("ADMIN_PASSWORD"),
		Origin:            env("FRONTEND_ORIGIN", "http://localhost:5173"),
		AdminPasswordSync: strings.EqualFold(os.Getenv("ADMIN_PASSWORD_SYNC"), "true"),
	}
	if c.DSN == "" || len(c.JWTSecret) < 16 {
		log.Fatal("DB_DSN Wajib diisi dan JWTSecret wajib 16 karakter")
	}
	return c
}
