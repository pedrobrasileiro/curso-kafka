package kafka

import (
	"context"
	"encoding/json"
	"log"

	"github.com/IBM/sarama"

	entity "payment-consumer/domain/entities"
	"payment-consumer/domain/usecases"
)

type Consumer struct {
	group   sarama.ConsumerGroup
	usecase *usecases.ReceivePaymentUsecase
}

func NewConsumer(brokers []string, groupID string, usecase *usecases.ReceivePaymentUsecase) (*Consumer, error) {
	cfg := sarama.NewConfig()
	cfg.Consumer.Offsets.Initial = sarama.OffsetOldest

	group, err := sarama.NewConsumerGroup(brokers, groupID, cfg)
	if err != nil {
		return nil, err
	}

	return &Consumer{group: group, usecase: usecase}, nil
}

// Run consumes the given topic until ctx is cancelled, reconnecting to the
// consumer group after each rebalance.
func (c *Consumer) Run(ctx context.Context, topic string) error {
	handler := &paymentHandler{usecase: c.usecase}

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

type paymentHandler struct {
	usecase *usecases.ReceivePaymentUsecase
}

func (h *paymentHandler) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (h *paymentHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }

func (h *paymentHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for msg := range claim.Messages() {
		var payment entity.PaymentEntity
		if err := json.Unmarshal(msg.Value, &payment); err != nil {
			log.Printf("falha ao decodificar mensagem partition=%d offset=%d: %v", msg.Partition, msg.Offset, err)
			session.MarkMessage(msg, "")
			continue
		}

		if err := h.usecase.Execute(payment); err != nil {
			log.Printf("falha ao processar mensagem partition=%d offset=%d: %v", msg.Partition, msg.Offset, err)
		}

		session.MarkMessage(msg, "")
	}
	return nil
}
