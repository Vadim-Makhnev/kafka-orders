package kafka

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/Vadim-Makhnev/orders-service/internal/model"
	"github.com/Vadim-Makhnev/orders-service/internal/service"
	kafkaLib "github.com/segmentio/kafka-go"
)

type KafkaConsumer struct {
	reader  *kafkaLib.Reader
	service *service.OrderService
}

func NewKafkaConsumer(broker, topic, groupID string, service *service.OrderService) *KafkaConsumer {
	reader := kafkaLib.NewReader(kafkaLib.ReaderConfig{
		Brokers: []string{broker},
		Topic:   topic,
		GroupID: groupID,
	})
	return &KafkaConsumer{
		reader:  reader,
		service: service,
	}
}

func (c *KafkaConsumer) Start() {
	log.Println("kafka consumer started")
	for {
		msg, err := c.reader.ReadMessage(context.Background())
		if err != nil {
			log.Printf("read error from kafka: %v", err)
			time.Sleep(time.Second)
			continue
		}

		var order model.Order
		if err := json.Unmarshal(msg.Value, &order); err != nil {
			log.Printf("JSON parsing error: %v", err)
			continue
		}

		if err := c.service.CreateOrder(&order); err != nil {
			log.Printf("failed to save order: %v", err)
			continue
		}

		log.Printf("order successfully saved: %s", order.ID)

	}
}

func (c *KafkaConsumer) Close() error {
	return c.reader.Close()
}
