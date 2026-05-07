package worker

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	redis "github.com/redis/go-redis/v9"
)

type Job struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

func Start(rdb *redis.Client, db *pgxpool.Pool) {
	for {
		res, err := rdb.BRPop(context.Background(), 0, "webhook_queue").Result()
		if err != nil {
			log.Println("Redis error:", err)
			continue
		}
		log.Println(res)
		if len(res) < 2 {
			continue
		}

		var job Job
		if err := json.Unmarshal([]byte(res[1]), &job); err != nil {
			log.Println("JSON error:", err)
			continue
		}
		log.Println(job)
		switch job.Type {
		case "webhook_event":
			processWebhook(db, job.Data)
		}
	}
}

func processWebhook(db *pgxpool.Pool, data json.RawMessage) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		INSERT INTO webhook_logs (payload, created_at)
		VALUES ($1, NOW())
	`

	_, err := db.Exec(ctx, query, data)
	if err != nil {
		log.Println("DB insert error:", err)
		return
	}

	log.Println("Inserted to DB:", string(data))
}
