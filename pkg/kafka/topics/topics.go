package topics

import (
	"time"

	"github.com/incodi404/hookr.git/pkg/models"
)

var (
	DELIVERY_INITIALIZED = "delivery.init"
	DELIVERY_RETRY       = "delivery.retry"
	DELIVERY_FAILED      = "delivery.failed"
	DELIVERY_SUCCESS     = "delivery.success"
	DELIVERY_METRICS     = "delivery.metrics"
)

var TOPICS = []models.KTopicConfig{
	{
		Name:              DELIVERY_INITIALIZED,
		Partition:         3,
		ReplicationFactor: 3,
		Retention:         7 * 24 * time.Hour,
	},
	{
		Name:              DELIVERY_RETRY,
		Partition:         3,
		ReplicationFactor: 3,
		Retention:         7 * 24 * time.Hour,
	},
	{
		Name:              DELIVERY_FAILED,
		Partition:         3,
		ReplicationFactor: 3,
		Retention:         7 * 24 * time.Hour,
	},
	{
		Name:              DELIVERY_SUCCESS,
		Partition:         3,
		ReplicationFactor: 3,
		Retention:         7 * 24 * time.Hour,
	},
	{
		Name:              DELIVERY_METRICS,
		Partition:         3,
		ReplicationFactor: 3,
		Retention:         3 * 24 * time.Hour,
	},
}
