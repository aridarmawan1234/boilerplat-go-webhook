package main

import (
	"strconv"

	"go-webhook/internal/config"
	"go-webhook/internal/db"
	"go-webhook/internal/redisclient"
	"go-webhook/internal/worker"
)

func main() {
	cfg := config.LoadConfig()

	dbConn := db.NewPostgres(cfg.PostgresURL)
	defer dbConn.Close()

	redisDB, _ := strconv.Atoi(cfg.RedisDB)
	rdb := redisclient.NewRedis(cfg.RedisAddr, cfg.RedisPassword, redisDB)

	worker.Start(rdb, dbConn)
}
