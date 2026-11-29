package config

import "time"

type Config struct {
	API_URL       string
	API_KEY       string
	DSN           string
	TelegramToken string
	APIBaseURL    string
	TimeUpdate    time.Duration
}
