package datasources

import (
	"encoding/json"

	entity "payment-service/domain/entities"
	"payment-service/internal/kafka"
)

type KafkaPaymentDatasource struct {
	producer *kafka.Producer
	topic    string
}

func NewKafkaPaymentDatasource(producer *kafka.Producer, topic string) *KafkaPaymentDatasource {
	return &KafkaPaymentDatasource{producer: producer, topic: topic}
}

func (d *KafkaPaymentDatasource) Publish(payment entity.PaymentEntity) error {
	value, err := json.Marshal(payment)
	if err != nil {
		return err
	}

	_, _, err = d.producer.Publish(d.topic, value)
	return err
}
