package config

import (
	"os"
	"strings"
)

type Config struct {
	KafkaBrokers                  []string
	KafkaTopic                    string
	KafkaConsumerGroup            string
	KafkaExceptionTopic           string
	KafkaExceptionTopicPartitions int32
}

func Load() Config {
	return Config{
		KafkaBrokers:                  strings.Split(getEnv("KAFKA_BROKERS", "localhost:9092"), ","),
		KafkaTopic:                    getEnv("KAFKA_TOPIC", "str-topic"),
		KafkaConsumerGroup:            getEnv("KAFKA_CONSUMER_GROUP", "str-consumer-group-1"),
		KafkaExceptionTopic:           getEnv("KAFKA_EXCEPTION_TOPIC", "str-topic-exception"),
		KafkaExceptionTopicPartitions: 1,
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
