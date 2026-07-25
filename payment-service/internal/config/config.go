package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	KafkaBrokers         []string
	KafkaTopic           string
	KafkaTopicPartitions int32
	HTTPPort             string
}

func Load() Config {
	partitions, err := strconv.Atoi(getEnv("KAFKA_TOPIC_PARTITIONS", "2"))
	if err != nil {
		partitions = 2
	}

	return Config{
		KafkaBrokers:         strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ","),
		KafkaTopic:           getEnv("KAFKA_TOPIC", "payment-topic"),
		KafkaTopicPartitions: int32(partitions),
		HTTPPort:             getEnv("HTTP_PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
