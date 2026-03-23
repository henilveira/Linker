package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	kafkago "github.com/segmentio/kafka-go"
)

type EventHandler func(ctx context.Context, event Event) error

type IdempotencyChecker interface {
	IsProcessed(ctx context.Context, eventID uuid.UUID) (bool, error)
	MarkProcessed(ctx context.Context, eventID uuid.UUID) error
}

type Consumer struct {
	reader      *kafkago.Reader
	handler     EventHandler
	checker     IdempotencyChecker
	dlqProducer *Producer
	topic       string
	maxRetries  int
}

func NewConsumer(brokers []string, groupID, topic string, handler EventHandler, checker IdempotencyChecker, dlqProducer *Producer) *Consumer {
	reader := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:        brokers,
		GroupID:        groupID,
		Topic:          topic,
		MinBytes:       1e3,
		MaxBytes:       10e6,
		MaxWait:        1 * time.Second,
		CommitInterval: 1 * time.Second,
		StartOffset:    kafkago.FirstOffset,
	})

	return &Consumer{
		reader:      reader,
		handler:     handler,
		checker:     checker,
		dlqProducer: dlqProducer,
		topic:       topic,
		maxRetries:  3,
	}
}

func (c *Consumer) Start(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			msg, err := c.reader.FetchMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				log.Printf("[consumer] error fetching message from %s: %v", c.topic, err)
				continue
			}

			if err := c.processMessage(ctx, msg); err != nil {
				log.Printf("[consumer] failed to process message from %s: %v", c.topic, err)
			}

			if err := c.reader.CommitMessages(ctx, msg); err != nil {
				log.Printf("[consumer] failed to commit message from %s: %v", c.topic, err)
			}
		}
	}
}

func (c *Consumer) processMessage(ctx context.Context, msg kafkago.Message) error {
	var event Event
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		log.Printf("[consumer] failed to unmarshal event from %s: %v", c.topic, err)
		return c.sendToDLQ(ctx, msg, fmt.Errorf("unmarshal error: %w", err))
	}

	if c.checker != nil {
		processed, err := c.checker.IsProcessed(ctx, event.ID)
		if err != nil {
			log.Printf("[consumer] idempotency check failed for event %s: %v", event.ID, err)
		} else if processed {
			log.Printf("[consumer] event %s already processed, skipping", event.ID)
			return nil
		}
	}

	var lastErr error
	for attempt := 1; attempt <= c.maxRetries; attempt++ {
		if err := c.handler(ctx, event); err != nil {
			lastErr = err
			log.Printf("[consumer] attempt %d/%d failed for event %s: %v", attempt, c.maxRetries, event.ID, err)

			if attempt < c.maxRetries {
				backoff := time.Duration(attempt*attempt) * 100 * time.Millisecond
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(backoff):
				}
			}
			continue
		}

		if c.checker != nil {
			if err := c.checker.MarkProcessed(ctx, event.ID); err != nil {
				log.Printf("[consumer] failed to mark event %s as processed: %v", event.ID, err)
			}
		}

		return nil
	}

	return c.sendToDLQ(ctx, msg, lastErr)
}

func (c *Consumer) sendToDLQ(ctx context.Context, msg kafkago.Message, originalErr error) error {
	if c.dlqProducer == nil {
		return fmt.Errorf("message failed and no DLQ producer configured: %w", originalErr)
	}

	dlqTopic := DLQTopic(c.topic)

	var event Event
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		dlqEvent, _ := NewEvent("dlq.unmarshal_error", c.topic, map[string]string{
			"original_topic": c.topic,
			"error":          originalErr.Error(),
			"raw_value":      string(msg.Value),
		})
		if dlqEvent != nil {
			return c.dlqProducer.Publish(ctx, dlqTopic, string(msg.Key), dlqEvent)
		}
		return fmt.Errorf("failed to send to DLQ: %w", originalErr)
	}

	dlqEvent, err := NewEvent("dlq.processing_failed", c.topic, map[string]interface{}{
		"original_event":  event,
		"original_topic":  c.topic,
		"error":           originalErr.Error(),
		"failed_at":       time.Now().UTC(),
	})
	if err != nil {
		return fmt.Errorf("failed to create DLQ event: %w", err)
	}

	dlqEvent.CorrelationID = event.CorrelationID

	if err := c.dlqProducer.Publish(ctx, dlqTopic, string(msg.Key), dlqEvent); err != nil {
		return fmt.Errorf("failed to publish to DLQ topic %s: %w", dlqTopic, err)
	}

	log.Printf("[consumer] event %s sent to DLQ topic %s", event.ID, dlqTopic)
	return nil
}

func (c *Consumer) Close() error {
	if c.reader != nil {
		return c.reader.Close()
	}
	return nil
}
