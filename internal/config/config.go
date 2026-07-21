package config

import "os"

type Config struct {
	Port         string
	DeepSeekKey  string
	DeepgramKey  string
	DeepgramLang string
	WebhookURL   string
}

func Load() Config {
	return Config{
		Port:         getEnv("PORT", "9090"),
		DeepSeekKey:  os.Getenv("DEEPSEEK_API_KEY"),
		DeepgramKey:  os.Getenv("DEEPGRAM_API_KEY"),
		DeepgramLang: getEnv("DEEPGRAM_LANGUAGE", "de"),
		WebhookURL:   os.Getenv("WEBHOOK_URL"),
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return fallback
}
