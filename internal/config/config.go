package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort string

	PostgresURL string

	RedisAddr     string
	RedisPassword string
	RedisDB       string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	return &Config{
		AppPort: os.Getenv("APP_PORT"),
		PostgresURL: "postgres://" +
			os.Getenv("POSTGRES_USER") + ":" +
			os.Getenv("POSTGRES_PASSWORD") + "@" +
			os.Getenv("POSTGRES_HOST") + ":" +
			os.Getenv("POSTGRES_PORT") + "/" +
			os.Getenv("POSTGRES_DB"),

		RedisAddr:     os.Getenv("REDIS_ADDR"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
		RedisDB:       os.Getenv("REDIS_DB"),
	}
}
