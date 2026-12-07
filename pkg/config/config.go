package config

import "os"

// Config holds one credential per provider. A provider is enabled when its
// credential is set; at least one must be.
type Config struct {
	GeminiAPIKey string // Google Lyria
	DefaultModel string // optional; MUSICGEN_DEFAULT_MODEL
}

func LoadConfig() *Config {
	return &Config{
		GeminiAPIKey: os.Getenv("GEMINI_API_KEY"),
		DefaultModel: os.Getenv("MUSICGEN_DEFAULT_MODEL"),
	}
}
