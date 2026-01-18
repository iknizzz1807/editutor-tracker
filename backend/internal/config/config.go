package config

import (
	"os"
)

type Config struct {
	DatabasePath  string
	KnowledgePath string
	GeminiAPIKey  string
	GeminiModel   string
}

func Load() *Config {
	return &Config{
		DatabasePath:  getEnv("DATABASE_PATH", "./data/editutor.db"),
		KnowledgePath: getEnv("KNOWLEDGE_PATH", "./knowledge"),
		GeminiAPIKey:  getEnv("GEMINI_API_KEY", ""),
		GeminiModel:   getEnv("GEMINI_MODEL", "gemini-2.0-flash"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
