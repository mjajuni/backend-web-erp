package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port             string
	JWTSecret        string
	ConnectionString string
}

func Load() Config {
	_ = godotenv.Load()

	cfg := Config{
		Port:             get("PORT", "8080"),
		JWTSecret:        get("JWT_SECRET", "devsecret"),
		ConnectionString: firstNonEmpty(os.Getenv("CONNECTION_STRING"), os.Getenv("DATABASE_URL")),
	}
	if cfg.ConnectionString == "" {
		log.Fatal("missing CONNECTION_STRING or DATABASE_URL")
	}
	return cfg
}

func get(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
