package producer

import (
	"context"
	"fmt"
	"time"

	"github.com/incodi404/hookr.git/pkg/models"
	"github.com/sirupsen/logrus"
	"github.com/twmb/franz-go/pkg/kgo"
)

type KProducer struct {
	Client *kgo.Client
	Logger *logrus.Logger
}

func KProducerConnect(ctx context.Context, cfg *models.KafkaConfig, logger *logrus.Logger) (*KProducer, error) {

	client, err := kgo.NewClient(
		// configure brokers
		kgo.SeedBrokers(fmt.Sprintf("%s:%s", cfg.Cluster.Host, cfg.Cluster.Port)),

		// transanction
		kgo.TransactionalID(cfg.Producer.TransanctionalID),

		// Require ack frrfom all in-sync
		kgo.RequiredAcks(kgo.AllISRAcks()),

		// Compress batch with Zstandard
		kgo.ProducerBatchCompression(kgo.ZstdCompression()),

		// Max batch size
		kgo.ProducerBatchMaxBytes(int32(cfg.Producer.MaxBatchSize)),

		// waiting duration for batch
		kgo.ProducerLinger(time.Duration(cfg.Producer.WaitingDuration)*time.Millisecond),

		// configure retry behaviour
		kgo.RecordRetries(10),

		// delivery timeout
		kgo.RecordDeliveryTimeout(30*time.Millisecond),

		// Client ID of producing application
		kgo.ClientID(cfg.Producer.ClientID),
	)
	if err != nil {
		logger.Error(fmt.Errorf("[KAFKA] Kafka producer connection has been failed: %w", err))
		return nil, fmt.Errorf("[KAFKA] Kafka producer connection has been failed: %w", err)
	}

	return &KProducer{
		Client: client,
		Logger: logger,
	}, nil
}

func (r *KProducer) KClose(ctx context.Context) {
	defer r.Client.Close()
	defer r.Client.Flush(ctx)
}
