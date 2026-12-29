package rabbitmq

import (
	"context"
	"net/url"

	"github.com/rabbitmq/amqp091-go"
)

// Producer publishes messages to one durable queue.
type Producer struct {
	conn *amqp091.Connection
	ch   *amqp091.Channel
}

// NewProducer connects to RabbitMQ and declares queue.
func NewProducer(envPrefix string, queue ...string) (*Producer, error) {
	cfg, err := newConfig(envPrefix)
	if err != nil {
		return nil, err
	}

	// url.UserPassword escapes special characters in the credentials.
	dsn := url.URL{Scheme: "amqp", User: url.UserPassword(cfg.User, cfg.Pass), Host: cfg.Address}
	conn, err := amqp091.Dial(dsn.String())
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	for _, q := range queue {
		// durable: the queue survives a broker restart.
		if _, err = ch.QueueDeclare(q, true, false, false, false, nil); err != nil {
			conn.Close()
			return nil, err
		}
	}
	return &Producer{conn: conn, ch: ch}, nil
}

// Publish sends a persistent JSON message to the queue.
func (p *Producer) Publish(ctx context.Context, queue string, body []byte) error {
	return p.ch.PublishWithContext(ctx, "", queue, false, false, amqp091.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp091.Persistent,
		Body:         body,
	})
}

// Close closes the connection, which also closes its channel.
func (p *Producer) Close() error {
	return p.conn.Close()
}
