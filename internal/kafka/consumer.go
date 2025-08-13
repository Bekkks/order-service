package kafka

import (
	"database/sql"
	"encoding/json"
	"log"

	"github.com/confluentinc/confluent-kafka-go/kafka"
	"order-service/internal/cashe"
	"order-service/internal/db"
	"order-service/internal/models"
)

func Consume(DB *sql.DB, cache *cache.Cache) {
	c, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers": "localhost:9092",
		"group.id":          "order-group",
		"auto.offset.reset": "earliest",
	})
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	c.SubscribeTopics([]string{"orders"}, nil)

	for {
		msg, err := c.ReadMessage(-1)
		if err != nil {
			log.Printf("Consumer error: %v (%v)", err, msg)
			continue
		}

		var order models.Order
		if err := json.Unmarshal(msg.Value, &order); err != nil {
			log.Printf("Invalid message: %v", err)
			c.CommitMessage(msg)
			continue
		}

		if err := db.SaveOrder(DB, &order); err != nil {
			log.Printf("Failed to save order: %v", err)
			continue
		}

		cache.Store(order.OrderUID, order)
		c.CommitMessage(msg)
		log.Printf("Processed order: %s", order.OrderUID)
	}
}
