package handler

import (
	"net/http"

	"go-webhook/internal/queue"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func WebhookHandler(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body map[string]interface{}

		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		job := queue.Job{
			Type: "webhook_event",
			Data: body,
		}
		
		err := queue.Push(rdb, "webhook_queue", job)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Webhook received",
		})
	}
}
