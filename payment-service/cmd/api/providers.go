package main

import (
	"context"
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/fx"

	"payment-service/internal/config"
	"payment-service/internal/kafka"
	"payment-service/internal/router"
)

func provideBrokers(cfg config.Config) []string {
	return cfg.KafkaBrokers
}

func provideTopic(cfg config.Config) string {
	return cfg.KafkaTopic
}

func providePartitions(cfg config.Config) int32 {
	return cfg.KafkaTopicPartitions
}

func provideProducer(lc fx.Lifecycle, brokers []string, topic string, partitions int32) (*kafka.Producer, error) {
	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		return nil, err
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			return producer.EnsureTopic(topic, partitions)
		},
		OnStop: func(ctx context.Context) error {
			return producer.Close()
		},
	})

	return producer, nil
}

func providePinger(producer *kafka.Producer) router.Pinger {
	return producer
}

func registerHTTPServer(lc fx.Lifecycle, engine *gin.Engine, cfg config.Config) {
	srv := &http.Server{Addr: ":" + cfg.HTTPPort, Handler: engine}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			ln, err := net.Listen("tcp", srv.Addr)
			if err != nil {
				return err
			}
			go srv.Serve(ln)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return srv.Shutdown(ctx)
		},
	})
}
