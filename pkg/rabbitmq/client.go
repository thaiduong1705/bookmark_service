package rabbitmq

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

// publishTimeout bounds how long Publish waits for the broker to confirm a message.
const publishTimeout = 5 * time.Second

// ErrNotAcked means the broker refused to take responsibility for a message.
var ErrNotAcked = errors.New("rabbitmq: message not acked by broker")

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
	conn, err := amqp091.DialConfig(dsn.String(), amqp091.Config{
		Recovery: &amqp091.Recovery{
			ReconnectionConfig: &amqp091.ReconnectionConfig{RetryInterval: 5 * time.Second, MaxRetryCount: 5},
		},
	})
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, err
	}

	if err = ch.Confirm(false); err != nil {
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

// Publish sends a persistent JSON message to the queue and waits until the broker confirms it. A nil error means the broker has accepted the message.
func (p *Producer) Publish(ctx context.Context, queueName string, body []byte) error {
	ctx, cancel := context.WithTimeout(ctx, publishTimeout)
	defer cancel()

	confirmation, err := p.ch.PublishWithDeferredConfirmWithContext(ctx, "", queueName, false, false, amqp091.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp091.Persistent,
		Body:         body,
	})
	if err != nil {
		return fmt.Errorf("publish: %w", err)
	}

	acked, err := confirmation.WaitContext(ctx)
	if err != nil {
		return fmt.Errorf("wait for confirm: %w", err)
	}
	if !acked {
		return ErrNotAcked
	}
	return nil
}

// Close closes the connection, which also closes its channel.
func (p *Producer) Close() error {
	return p.conn.Close()
}
