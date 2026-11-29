package main

import (
	"context"
	"net/http"

	api "botproject/internal/apiData"
	coins "botproject/internal/coins"
	config "botproject/internal/config"
	logger "botproject/internal/logger"
	service "botproject/internal/service"
	users "botproject/internal/users"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	log := logger.New("dev")
	cfg := config.Load(log)
	if cfg.DSN == "" {
		log.Error("Строка подключения пустая")
	}
	if cfg.TelegramToken == "" {
		log.Error("Ошибка токена")
	}
	pool, err := pgxpool.New(context.Background(), cfg.DSN)
	if err != nil {
		log.Error("Ошибка подключения к БД:", "error", err)
	}
	defer pool.Close()
	serviceRepo := service.NewServiceRepo(log)
	userRepo := users.NewUserRepo(pool, log)
	coinRepo := coins.NewCoinRepo(pool, log)
	apiRepo := api.NewApiRepo(log)
	serviceBot := service.NewServiceBotRepo(cfg, log)

	log.Info("Проект запущен")
	http.HandleFunc("/api/getAllCoin", serviceRepo.GetAllCoin(coinRepo))
	http.HandleFunc("/api/regUser", serviceRepo.RegUser(userRepo))
	http.HandleFunc("/api/selectCoin", serviceRepo.SelectCoin(userRepo, coinRepo))
	http.HandleFunc("/api/startAuto", serviceRepo.StartAuto(userRepo))
	http.HandleFunc("/api/stopAuto", serviceRepo.StopAuto(userRepo))
	http.HandleFunc("/api/autoSendler", serviceRepo.AutoSendlerApi(userRepo))
	go serviceRepo.UpdateCoinForTime(coinRepo, apiRepo)
	go serviceBot.RunBot()
	http.ListenAndServe(":8080", nil)
}
