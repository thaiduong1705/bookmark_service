package infrastructure

import (
	"bookmark-management/internal/domain"
	"bookmark-management/pkg/rabbitmq"
)

func CreateRabbitMQProducer() (*rabbitmq.Producer, error) {
	producer, err := rabbitmq.NewProducer("", domain.QueueName)
	if err != nil {
		return nil, err
	}
	return producer, nil
}
