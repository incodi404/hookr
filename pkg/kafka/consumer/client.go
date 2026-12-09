package consumer

import (
	"context"
	"fmt"
	"time"

	"github.com/incodi404/hookr.git/pkg/models"
	"github.com/sirupsen/logrus"
	"github.com/twmb/franz-go/pkg/kgo"
)

type KConsumer struct {
	Client        *kgo.Client
	Logger        *logrus.Logger
	MaxPollRecord int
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
		kgo.ConsumeTopics(cfg.Consumer.ConsumeTopic...),

		// Reduces unnecessary partition reassignment during rebalances.
		kgo.Balancers(kgo.CooperativeStickyBalancer()),

		// application will commit offset after processing
		kgo.DisableAutoCommit(),

		kgo.SessionTimeout(45*time.Second),

		// Configure the rebalance timeout.
		// Maximum time allowed for the consumer to participate in a rebalance.
		kgo.RebalanceTimeout(60*time.Second),

		// Configure the heartbeat interval.
		// Heartbeats help the broker detect consumer failures.
		kgo.HeartbeatInterval(3*time.Second),

		// Maximum time the broker waits before returning fetched records.
		kgo.FetchMaxWait(500*time.Millisecond),

		// Minimum amount of data requested per fetch.
		kgo.FetchMinBytes(1),

		// Maximum total fetch response size.
		kgo.FetchMaxBytes(10*1024*1024),

		// Maximum fetch size per partition.
		kgo.FetchMaxPartitionBytes(1*1024*1024),

		// Limit concurrent fetch requests.
		kgo.MaxConcurrentFetches(3),

		// Prevent rebalancing while processing a polled batch.
		kgo.BlockRebalanceOnPoll(),
	)
	if err != nil {
		return nil, err
	}

	return &KConsumer{
		Client:        consumer,
		Logger:        logger,
		MaxPollRecord: cfg.Consumer.MaxPollRecord,
	}, nil
}

func (r *KConsumer) KClose(ctx context.Context) {
	r.Client.Flush(ctx)
	r.Client.Close()
}
