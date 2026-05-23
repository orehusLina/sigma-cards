package kafka

import (
	"context"
	"encoding/json"
	"time"

	kafkago "github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

// GenerateResponsePayload is produced by the ML service.
type GenerateResponsePayload struct {
	CorrelationID  string          `json:"correlation_id"`
	GenerationID   string          `json:"generation_id"`
	GenerationMode string          `json:"generation_mode"`
	Cards          []MLCard        `json:"cards"`
}

type MLCard struct {
	Front []MLBlock `json:"front"`
	Back  []MLBlock `json:"back"`
}

type MLBlock struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Content string `json:"content"`
}

// ExtractResponsePayload is produced by the ML service.
type ExtractResponsePayload struct {
	CorrelationID string `json:"correlation_id"`
	GenerationID  string `json:"generation_id"`
	ExtractedText string `json:"extracted_text"`
}

// MessageHandler is a function that handles a Kafka message.
type MessageHandler func(ctx context.Context, msg kafkago.Message) error

type Consumer struct {
	reader  *kafkago.Reader
	logger  *zap.Logger
	handler MessageHandler
}

func NewConsumer(brokers []string, topic, groupID string, logger *zap.Logger, handler MessageHandler) *Consumer {
	r := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:        brokers,
		Topic:          topic,
		GroupID:        groupID,
		MinBytes:       1,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
		StartOffset:    kafkago.LastOffset,
	})
	return &Consumer{reader: r, logger: logger, handler: handler}
}

func (c *Consumer) Run(ctx context.Context) {
	c.logger.Info("kafka consumer started", zap.String("topic", c.reader.Config().Topic))
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				c.logger.Info("kafka consumer: context done, stopping")
				return
			}
			c.logger.Error("kafka: fetch message error", zap.Error(err))
			continue
		}

		if err := c.handler(ctx, msg); err != nil {
			c.logger.Error("kafka: handler error", zap.Error(err), zap.String("topic", msg.Topic))
		}

		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			c.logger.Error("kafka: commit error", zap.Error(err))
		}
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}

// ParseGenerateResponse unmarshals a Kafka message into GenerateResponsePayload.
func ParseGenerateResponse(msg kafkago.Message) (*GenerateResponsePayload, error) {
	var p GenerateResponsePayload
	if err := json.Unmarshal(msg.Value, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// ParseExtractResponse unmarshals a Kafka message into ExtractResponsePayload.
func ParseExtractResponse(msg kafkago.Message) (*ExtractResponsePayload, error) {
	var p ExtractResponsePayload
	if err := json.Unmarshal(msg.Value, &p); err != nil {
		return nil, err
	}
	return &p, nil
}
