package config

import "os"

type Config struct {
	DBPath        string
	ServerAddr    string
	JWTSecret     string
	AdminUser     string
	AdminPass     string
	AdminName     string
	PublicBaseURL string
}

func Load() *Config {
	return &Config{
		DBPath:        getEnv("DB_PATH", "./rent-house.db"),
		ServerAddr:    getEnv("SERVER_ADDR", ":8080"),
		JWTSecret:     getEnv("JWT_SECRET", "rent-house-dev-secret-change-me"),
		AdminUser:     getEnv("ADMIN_USER", "admin"),
		AdminPass:     getEnv("ADMIN_PASS", "admin123"),
		AdminName:     getEnv("ADMIN_NAME", "默认中介"),
		PublicBaseURL: getEnv("PUBLIC_BASE_URL", ""),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
