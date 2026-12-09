package consumer

import (
	"context"
	"fmt"

	"github.com/twmb/franz-go/pkg/kgo"
)

func Log(r *KConsumer, str string) {
	r.Logger.Info(str)
	fmt.Println(str)
}

func (r *KConsumer) EventConsumer(ctx context.Context) error {
	// stop when application is shut down
	if ctx.Err() != nil {
		Log(r, "[KAFKA] Application is closed, consumer stopped.")
		return nil
	}

	// fetch 500 records on a single poll
	fetches := r.Client.PollRecords(ctx, r.MaxPollRecord)

	// exit if client is closed
	if fetches.IsClientClosed() == true {
		Log(r, "[KAFKA] Consumer client is closed")
		return nil
	}

	// handle fetch errors
	fetches.EachError(func(topic string, partition int32, err error) {
		r.Logger.Error(
			fmt.Sprintf("[KAFKA] Cosumer error: topic=%s partition=%d error=%v", topic, partition, err),
		)
	})

	// data
	var processedRecords []kgo.Record
	var processingErr error

	// iterate through fetched partitons
	fetches.EachPartition(func(ftp kgo.FetchTopicPartition) {

	})

	return nil
}
