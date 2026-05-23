package kafka

import (
	"context"
	"encoding/json"
	"time"

	kafkago "github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type Producer struct {
	writer *kafkago.Writer
	logger *zap.Logger
}

func NewProducer(brokers []string, logger *zap.Logger) *Producer {
	w := &kafkago.Writer{
		Addr:         kafkago.TCP(brokers...),
		Balancer:     &kafkago.LeastBytes{},
		WriteTimeout: 10 * time.Second,
		ReadTimeout:  10 * time.Second,
		RequiredAcks: kafkago.RequireOne,
		Async:        false,
	}
	return &Producer{writer: w, logger: logger}
}

func (p *Producer) Publish(ctx context.Context, topic string, key string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	msg := kafkago.Message{
		Topic: topic,
		Key:   []byte(key),
		Value: data,
		Time:  time.Now(),
	}
	if err := p.writer.WriteMessages(ctx, msg); err != nil {
		p.logger.Error("kafka: failed to publish message", zap.String("topic", topic), zap.Error(err))
		return err
	}
	p.logger.Debug("kafka: published message", zap.String("topic", topic), zap.String("key", key))
	return nil
}

func (p *Producer) Close() error {
	return p.writer.Close()
}

// ─── Message payloads ─────────────────────────────────────────────────────────

type GenerateRequest struct {
	GenerationID   string `json:"generation_id"`
	CorrelationID  string `json:"correlation_id"`
	TextURL        string `json:"text_url"`
	GenerationMode string `json:"generation_mode"`
	CardsCount     int    `json:"cards_count"`
	ReplyTopic     string `json:"reply_topic"`
}

type ExtractRequest struct {
	GenerationID  string   `json:"generation_id"`
	CorrelationID string   `json:"correlation_id"`
	PDFURL        string   `json:"pdf_url"`
	Pages         []int    `json:"pages,omitempty"`
	ReplyTopic    string   `json:"reply_topic"`
}
