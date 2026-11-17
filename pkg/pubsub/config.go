package pubsub

import (
	"context"
	"fmt"

	"github.com/incodi404/hookr.git/pkg/models"
	"github.com/nats-io/nats.go"
	"github.com/sirupsen/logrus"
)

type NJClient struct {
	NATSConn  *nats.Conn
	NJContext nats.JetStreamContext
	Logger    *logrus.Logger
}

func ConnectNATS(ctx context.Context, cfg models.NJConfig, logger *logrus.Logger) *NJClient {
	nc, err := nats.Connect(
		fmt.Sprintf("nats://%s:%s", cfg.Host, cfg.Port),
		nats.UserInfo(cfg.Username, cfg.Password),
	)
	if err != nil {
		logger.Error("[NATS] NATS Connection has been failed: ", err)
		fmt.Println("[NATS] NATS Connection has been failed: ", err)
	}

	defer nc.Close()

	js, err := nc.JetStream()
	if err != nil {
		logger.Error("[NATS] Jetstream Connection has been failed: ", err)
		fmt.Println("[NATS] Jetstream Connection has been failed: ", err)
	}

	return &NJClient{
		NATSConn:  nc,
		NJContext: js,
	}
}
