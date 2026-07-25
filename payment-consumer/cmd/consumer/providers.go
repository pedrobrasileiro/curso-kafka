package main

import (
	"context"

	"go.uber.org/fx"

	"payment-consumer/domain/usecases"
	"payment-consumer/internal/config"
	"payment-consumer/internal/kafka"
)

func provideBrokers(cfg config.Config) []string {
	return cfg.KafkaBrokers
}

func provideTopic(cfg config.Config) string {
	return cfg.KafkaTopic
}

func provideGroupID(cfg config.Config) string {
	return cfg.KafkaConsumerGroup
}

func provideEmailGroupID(cfg config.Config) string {
	return cfg.KafkaEmailConsumerGroup
}

type consumerParams struct {
	fx.In

	Brokers []string
	Topic   string `name:"topic"`
	GroupID string `name:"groupID"`
}

type emailConsumerParams struct {
	fx.In

	Brokers []string
	Topic   string `name:"topic"`
	GroupID string `name:"emailGroupID"`
}

func startConsumer(lc fx.Lifecycle, brokers []string, groupID string, topic string, usecase *usecases.ReceivePaymentUsecase) (*kafka.Consumer, error) {
	consumer, err := kafka.NewConsumer(brokers, groupID, usecase)
	if err != nil {
		return nil, err
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				if err := consumer.Run(context.Background(), topic); err != nil {
					panic(err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return consumer.Close()
		},
	})

	return consumer, nil
}

func provideConsumer(lc fx.Lifecycle, params consumerParams, usecase *usecases.ReceivePaymentUsecase) (*kafka.Consumer, error) {
	return startConsumer(lc, params.Brokers, params.GroupID, params.Topic, usecase)
}

func provideEmailConsumer(lc fx.Lifecycle, params emailConsumerParams, usecase *usecases.ReceivePaymentUsecase) (*kafka.Consumer, error) {
	return startConsumer(lc, params.Brokers, params.GroupID, params.Topic, usecase)
}

type registerConsumerParams struct {
	fx.In

	PaymentConsumer *kafka.Consumer `name:"paymentConsumer"`
	EmailConsumer   *kafka.Consumer `name:"emailConsumer"`
}

func registerConsumer(registerConsumerParams) {}
