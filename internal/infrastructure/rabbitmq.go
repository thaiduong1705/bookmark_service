package infrastructure

import "bookmark-management/pkg/rabbitmq"

func CreateRabbitMQProducer() (*rabbitmq.Producer, error) {
	producer, err := rabbitmq.NewProducer("", "bookmarks.import")
	if err != nil {
		return nil, err
	}
	return producer, nil
}
