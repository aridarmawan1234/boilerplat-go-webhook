package queue

import (
	"context"
	"encoding/json"

	redis "github.com/redis/go-redis/v9"
)

type Job struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

func Push(rdb *redis.Client, queue string, job Job) error {
	payload, _ := json.Marshal(job)
	return rdb.LPush(context.Background(), queue, payload).Err()
}

func Pop(rdb *redis.Client, queue string) (string, error) {
	result, err := rdb.BRPop(context.Background(), 0, queue).Result()
	if err != nil {
		return "", err
	}

	return result[1], nil
}
