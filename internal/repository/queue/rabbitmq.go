package queue

import (
	"bookmark-management/pkg/rabbitmq"
	"context"
)

type rabbitmqQueue struct {
	producer *rabbitmq.Producer
}

func NewRabbitmqRepository(producer *rabbitmq.Producer) Repository {
	return &rabbitmqQueue{
		producer: producer,
	}
}

func (q *rabbitmqQueue) PushMessage(ctx context.Context, message []byte, queueName string) error {
	return q.producer.Publish(ctx, queueName, message)
}
