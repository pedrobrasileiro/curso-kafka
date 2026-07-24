package kafka

import (
	"errors"

	"github.com/IBM/sarama"
)

type Producer struct {
	client       sarama.Client
	syncProducer sarama.SyncProducer
}

func NewProducer(brokers []string) (*Producer, error) {
	cfg := sarama.NewConfig()
	cfg.Producer.RequiredAcks = sarama.WaitForAll
	cfg.Producer.Retry.Max = 5
	cfg.Producer.Return.Successes = true

	client, err := sarama.NewClient(brokers, cfg)
	if err != nil {
		return nil, err
	}

	syncProducer, err := sarama.NewSyncProducerFromClient(client)
	if err != nil {
		client.Close()
		return nil, err
	}

	return &Producer{client: client, syncProducer: syncProducer}, nil
}

// Ready reports whether at least one broker is reachable.
func (p *Producer) Ready() error {
	return p.client.RefreshMetadata()
}

// EnsureTopic creates the topic with the given partition count if it doesn't exist yet.
func (p *Producer) EnsureTopic(topic string, partitions int32) error {
	admin, err := sarama.NewClusterAdminFromClient(p.client)
	if err != nil {
		return err
	}
	// admin.Close() closes the underlying client, which is shared with the
	// producer, so it's intentionally not called here.

	err = admin.CreateTopic(topic, &sarama.TopicDetail{
		NumPartitions:     partitions,
		ReplicationFactor: 1,
	}, false)
	if err == nil {
		return nil
	}

	var topicErr *sarama.TopicError
	if errors.As(err, &topicErr) && topicErr.Err == sarama.ErrTopicAlreadyExists {
		return nil
	}
	return err
}

func (p *Producer) Publish(topic, key string, value []byte) (partition int32, offset int64, err error) {
	msg := &sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.ByteEncoder(value),
	}
	return p.syncProducer.SendMessage(msg)
}

func (p *Producer) Close() error {
	if err := p.syncProducer.Close(); err != nil {
		return err
	}
	return p.client.Close()
}
