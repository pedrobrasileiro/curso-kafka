package main

import (
	"context"
	"log"
	"os/signal"
	"sync"
	"syscall"

	"str-consumer/internal/config"
	"str-consumer/internal/kafka"
)

func main() {
	cfg := config.Load()

	exceptionProducer, err := kafka.NewProducer(cfg.KafkaBrokers)
	if err != nil {
		log.Fatalf("failed to create exception producer: %v", err)
	}
	defer exceptionProducer.Close()

	if err := exceptionProducer.EnsureTopic(cfg.KafkaExceptionTopic, cfg.KafkaExceptionTopicPartitions); err != nil {
		log.Fatalf("failed to ensure exception topic %q: %v", cfg.KafkaExceptionTopic, err)
	}

	consumer1, err := kafka.NewConsumer(cfg.KafkaBrokers, cfg.KafkaConsumerGroup)
	if err != nil {
		log.Fatalf("failed to create kafka consumer1: %v", err)
	}
	defer consumer1.Close()
	consumer1.SetExceptionSink(exceptionProducer, cfg.KafkaExceptionTopic)

	consumer2, err := kafka.NewConsumer(cfg.KafkaBrokers, cfg.KafkaConsumerGroup)
	if err != nil {
		log.Fatalf("failed to create kafka consumer2: %v", err)
	}
	defer consumer2.Close()
	consumer2.SetExceptionSink(exceptionProducer, cfg.KafkaExceptionTopic)

	log.Printf("consuming topic %q as group %q", cfg.KafkaTopic, cfg.KafkaConsumerGroup)

	consumer3, err := kafka.NewConsumer(cfg.KafkaBrokers, "str-consumer-group-2")
	if err != nil {
		log.Fatalf("failed to create kafka consumer3: %v", err)
	}
	defer consumer3.Close()
	consumer3.SetExceptionSink(exceptionProducer, cfg.KafkaExceptionTopic)

	log.Printf("consuming topic %q as group %q", cfg.KafkaTopic, "str-consumer-group-2")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup

	run := func(name string, c *kafka.Consumer) {
		defer wg.Done()
		if err := c.Run(ctx, cfg.KafkaTopic); err != nil {
			log.Printf("%s error: %v", name, err)
		}
	}

	// criação de goroutines pra inserir os 3 consumers
	wg.Add(3)
	go run("consumer1", consumer1)
	go run("consumer2", consumer2)
	go run("consumer3", consumer3)

	wg.Wait()
	log.Println("shutting down...")
}
