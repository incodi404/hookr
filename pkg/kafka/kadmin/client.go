package kadmin

import (
	"context"
	"fmt"

	"github.com/incodi404/hookr.git/pkg/models"
	"github.com/sirupsen/logrus"
	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
)

type KAdmin struct {
	Client *kgo.Client
	Logger *logrus.Logger
	Admin  *kadm.Client
}

func KAdminConnect(
	ctx context.Context,
	cfg models.KafkaConfig,
	logger *logrus.Logger,
) (*KAdmin, error) {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(fmt.Sprintf("%s:%s", cfg.Cluster.Host, cfg.Cluster.Port)),
	)
	if err != nil {
		return nil, err
	}

	admin := kadm.NewClient(client)

	return &KAdmin{
		Client: client,
		Logger: logger,
		Admin:  admin,
	}, nil
}

func (a *KAdmin) KClose(ctx context.Context) {
	a.Client.Close()
}
