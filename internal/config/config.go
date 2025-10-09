package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPAddr   string
	MySQLDSN   string
	HMACSecret string
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func Load() *Config {
	// Load .env (default)
	_ = godotenv.Load(".env")
	// Override with .env.local if exists
	_ = godotenv.Overload(".env.local")

	return &Config{
		HTTPAddr:   getEnv("HTTP_ADDR", ":8080"),
		MySQLDSN:   getEnv("MYSQL_DSN", "root:password@tcp(localhost:3306)/boilerplate?charset=utf8mb4&parseTime=True&loc=Local"),
		HMACSecret: getEnv("HMAC_SECRET", "your-secret-key-here"),
	}
}
