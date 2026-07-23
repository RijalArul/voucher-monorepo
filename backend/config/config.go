package config

import "os"

// Config holds runtime settings sourced from the environment.
type Config struct {
	Port   string
	DBPath string
}

// Load reads configuration from the environment, falling back to defaults.
func Load() Config {
	return Config{
		Port:   getEnv("PORT", "8080"),
		DBPath: getEnv("DB_PATH", "vouchers.db"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
