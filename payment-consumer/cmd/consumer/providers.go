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

type consumerParams struct {
	fx.In

	Brokers []string
	Topic   string `name:"topic"`
	GroupID string `name:"groupID"`
}

func provideConsumer(lc fx.Lifecycle, params consumerParams, usecase *usecases.ReceivePaymentUsecase) (*kafka.Consumer, error) {
	brokers, groupID, topic := params.Brokers, params.GroupID, params.Topic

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

func registerConsumer(*kafka.Consumer) {}
