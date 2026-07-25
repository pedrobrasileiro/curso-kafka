package config

import (
	"os"
	"strings"
)

type Config struct {
	KafkaBrokers       []string
	KafkaTopic         string
	KafkaConsumerGroup string
}

func Load() Config {
	return Config{
		KafkaBrokers:       strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ","),
		KafkaTopic:         getEnv("KAFKA_TOPIC", "payment-topic"),
		KafkaConsumerGroup: getEnv("KAFKA_CONSUMER_GROUP", "payment-consumer-group"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
