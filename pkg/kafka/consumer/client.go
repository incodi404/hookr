package consumer

import (
	"context"
	"fmt"

	"github.com/incodi404/hookr.git/pkg/models"
	"github.com/sirupsen/logrus"
	"github.com/twmb/franz-go/pkg/kgo"
)

type KConsumer struct {
	Client *kgo.Client
	Logger *logrus.Logger
}

func KConsumerConnect(ctx context.Context, cfg *models.KafkaConfig, logger *logrus.Logger) (*KConsumer, error) {
	consumer, err := kgo.NewClient(
		// cluster conn
		kgo.SeedBrokers(fmt.Sprintf("%s:%s", cfg.Cluster.Host, cfg.Cluster.Port)),

		// clientid
		kgo.ClientID(cfg.Consumer.ClientID),

		// consumer group
		kgo.ConsumerGroup(cfg.Consumer.ConsumerGroup),

		// topic
		// kgo
	)
	return nil, nil
}
