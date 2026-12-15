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

func (r *KConsumer) EventConsumer(
	ctx context.Context,
	eventCh chan<- *kgo.Record, // shipping records outside the consumer function
) error {
	for {
		// stop when application is shut down
		if ctx.Err() != nil {
			Log(r, "[KAFKA] Application is closed, consumer stopped.")
			return ctx.Err()
		}

		// fetch 500 records on a single poll
		fetches := r.Client.PollRecords(ctx, r.MaxPollRecord)

		// exit if client is closed
		if fetches.IsClientClosed() == true {
			Log(r, "[KAFKA] Consumer client is closed")
			return fmt.Errorf("[KAFKA] Consumer client is closed")
		}

		// handle fetch errors
		fetches.EachError(func(topic string, partition int32, err error) {
			r.Logger.Error(
				fmt.Sprintf("[KAFKA] Cosumer error: topic=%s partition=%d error=%v", topic, partition, err),
			)
			fmt.Printf(fmt.Sprintf("[KAFKA] Cosumer error: topic=%s partition=%d error=%v\n", topic, partition, err))
		})

		// data
		var processedRecords []*kgo.Record

		// iterate through fetched partitons
		fetches.EachPartition(func(ftp kgo.FetchTopicPartition) {
			// iterate over records
			for _, record := range ftp.Records {
				eventCh <- record // passing data out from the function through channel
				processedRecords = append(processedRecords, record)
			}
		})

		// commiting records to update offsets
		if len(processedRecords) > 0 {
			if err := r.Client.CommitRecords(ctx, processedRecords...); err != nil {
				Log(r, fmt.Sprintf("[KAFKA] Error commiting records: %w", err))
			}
		}

		// We configure to stop rebalancing while fetching records. Now after getting a batch, we must enable pending rebalancing.
		r.Client.AllowRebalance()

		return nil
	}
}
