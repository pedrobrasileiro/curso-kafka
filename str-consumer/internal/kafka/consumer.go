package kafka

import (
	"context"
	"log"
	"strings"

	"github.com/IBM/sarama"
)

const headerValidationStatus = "X-Validation-Status"
const validationStatusRejected = "REJECTED"

type Consumer struct {
	group             sarama.ConsumerGroup
	exceptionProducer *Producer
	exceptionTopic    string
}

func NewConsumer(brokers []string, groupID string) (*Consumer, error) {
	cfg := sarama.NewConfig()
	cfg.Consumer.Offsets.Initial = sarama.OffsetOldest
	cfg.Consumer.Interceptors = []sarama.ConsumerInterceptor{jsonInterceptor{}}

	group, err := sarama.NewConsumerGroup(brokers, groupID, cfg)
	if err != nil {
		return nil, err
	}

	return &Consumer{group: group}, nil
}

// SetExceptionSink configures where rejected messages (marked with the
// X-Validation-Status: REJECTED header) are published instead of processed.
func (c *Consumer) SetExceptionSink(producer *Producer, topic string) {
	c.exceptionProducer = producer
	c.exceptionTopic = topic
}

// Run consumes the given topic until ctx is cancelled, reconnecting to the
// consumer group after each rebalance.
func (c *Consumer) Run(ctx context.Context, topic string) error {
	handler := &printHandler{
		exceptionProducer: c.exceptionProducer,
		exceptionTopic:    c.exceptionTopic,
	}

	for {
		if err := c.group.Consume(ctx, []string{topic}, handler); err != nil {
			return err
		}
		if ctx.Err() != nil {
			return nil
		}
	}
}

func (c *Consumer) Close() error {
	return c.group.Close()
}

type jsonInterceptor struct{}

func (jsonInterceptor) OnConsume(msg *sarama.ConsumerMessage) {
	value := strings.ToLower(string(msg.Value))

	log.Printf("interceptor value=%s", value)

	if strings.Contains(value, "teste") {
		log.Printf("interceptor da mensagem topic=%s partition=%d offset=%d", msg.Topic, msg.Partition, msg.Offset)
	} else {
		msg.Headers = append(msg.Headers, &sarama.RecordHeader{
			Key:   []byte(headerValidationStatus),
			Value: []byte(validationStatusRejected),
		})
	}
}

type printHandler struct {
	exceptionProducer *Producer
	exceptionTopic    string
}

func (h *printHandler) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (h *printHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }

func (h *printHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		log.Printf("mensagem recebida: partition=%d offset=%d key=%s value=%s",
			msg.Partition, msg.Offset, string(msg.Key), string(msg.Value))

		if isRejected(msg) && h.exceptionProducer != nil {
			if _, _, err := h.exceptionProducer.Publish(h.exceptionTopic, string(msg.Key), msg.Value); err != nil {
				log.Printf("falha ao publicar mensagem rejeitada na DLQ topic=%s partition=%d offset=%d: %v",
					h.exceptionTopic, msg.Partition, msg.Offset, err)
			} else {
				log.Printf("mensagem rejeitada enviada para %s: partition=%d offset=%d", h.exceptionTopic, msg.Partition, msg.Offset)
			}
		}

		session.MarkMessage(msg, "")
	}
	return nil
}

func isRejected(msg *sarama.ConsumerMessage) bool {
	for _, header := range msg.Headers {
		if string(header.Key) == headerValidationStatus && string(header.Value) == validationStatusRejected {
			return true
		}
	}
	return false
}
