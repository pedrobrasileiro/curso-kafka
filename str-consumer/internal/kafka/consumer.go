package kafka

import (
	"context"
	"log"
	"strings"

	"github.com/IBM/sarama"
)

type Consumer struct {
	group sarama.ConsumerGroup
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

// Run consumes the given topic until ctx is cancelled, reconnecting to the
// consumer group after each rebalance.
func (c *Consumer) Run(ctx context.Context, topic string) error {
	handler := &printHandler{}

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

	if strings.Contains(value, "teste") {
		log.Printf("interceptor da mensagem topic=%s partition=%d offset=%d", msg.Topic, msg.Partition, msg.Offset)
	} else {
		msg.Headers = append(msg.Headers, &sarama.RecordHeader{
			Key:   []byte("X-Validation-Status"),
			Value: []byte("REJECTED"),
		})
	}
}

type printHandler struct{}

func (h *printHandler) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (h *printHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }

func (h *printHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		log.Printf("mensagem recebida: partition=%d offset=%d key=%s value=%s",
			msg.Partition, msg.Offset, string(msg.Key), string(msg.Value))
		session.MarkMessage(msg, "")
	}
	return nil
}
