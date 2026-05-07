package main

import (
	"strconv"

	"go-webhook/internal/config"
	"go-webhook/internal/db"
	"go-webhook/internal/handler"
	"go-webhook/internal/redisclient"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.LoadConfig()

	dbConn := db.NewPostgres(cfg.PostgresURL)
	defer dbConn.Close()

	redisDB, _ := strconv.Atoi(cfg.RedisDB)
	rdb := redisclient.NewRedis(cfg.RedisAddr, cfg.RedisPassword, redisDB)

	r := gin.Default()

	r.POST("/webhook", handler.WebhookHandler(rdb))

	r.Run(":" + cfg.AppPort)
}
