package utils

import "os"

// getenv return the env value, or fallback if it's empty
func GetEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
