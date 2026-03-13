package config

import "os"

type Config struct {
	HTTPPort string
	DBUrl    string
}

func NewConfig() *Config {
	return &Config{
		HTTPPort: getEnv("HTTP_PORT", "8080"),
	}
}

func getEnv(key string, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return key
}
