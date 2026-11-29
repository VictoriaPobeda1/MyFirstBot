package config

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

func Load(log *slog.Logger) Config {
	err := loadEnvFromProjectRoot()
	if err != nil {
		log.Error("Ошибка загрузки файла .env")
	}
	var cfg Config
	cfg.API_URL = os.Getenv("API_URL")
	if cfg.API_URL == "" {
		log.Error("Ссылка на API пустая")
	}
	cfg.API_KEY = os.Getenv("API_KEY")
	if cfg.API_KEY == "" {
		log.Error("Ключ API пустой")
	}
	cfg.DSN = os.Getenv("DSN")
	if cfg.DSN == "" {
		log.Error("Строка подключения пустая")
	}
	cfg.TelegramToken = os.Getenv("TELEGRAM_TOKEN")
	if cfg.TelegramToken == "" {
		log.Error("Токен пустой")
	}
	cfg.APIBaseURL = os.Getenv("API_BASE_URL")
	if cfg.APIBaseURL == "" {
		log.Error("Ссылка на API пустая")
	}
	timeUpdate, err := strconv.Atoi(os.Getenv("TIME_UPDATE"))
	if err != nil {
		log.Error("Время задано неккоректно")
	}
	cfg.TimeUpdate = time.Duration(timeUpdate) * time.Minute

	return cfg
}

func loadEnvFromProjectRoot() error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}

	for {
		info, err := os.Stat(filepath.Join(dir, "go.mod"))
		if err == nil && !info.IsDir() {
			return godotenv.Load(filepath.Join(dir, ".env"))
		}
		if err != nil && !os.IsNotExist(err) {
			return err
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return errors.New("корень проекта с go.mod не найден")
		}
		dir = parent
	}
}
