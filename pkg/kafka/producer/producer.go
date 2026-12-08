package producer

import (
	"context"
	"fmt"

	"github.com/twmb/franz-go/pkg/kgo"
)

func (r *KProducer) ProduceEvent(
	ctx context.Context,
	topic string,
	key string,
	payload string,
	header *[]map[string]string,
) (*kgo.Record, error) {
	// header
	var kgoHeader []kgo.RecordHeader
	var globalReturnedRec *kgo.Record
	var globalErr error

	// create header
	for _, headerMap := range *header {
		for headerKey, headerValue := range headerMap {
			recordHeader := kgo.RecordHeader{
				Key:   headerKey,
				Value: []byte(headerValue),
			}

			kgoHeader = append(kgoHeader, recordHeader)
		}
	}

	// construct record for produce
	record := &kgo.Record{
		Topic:   topic,
		Key:     []byte(key),
		Value:   []byte(payload),
		Headers: kgoHeader,
	}

	// async produce :: save data to producer's internal buffer
	r.Client.Produce(ctx, record, func(returnedRec *kgo.Record, err error) {
		if err != nil {
			globalErr = err
			globalReturnedRec = nil

			r.Logger.Error(fmt.Errorf("[KAFKA] Event produce has been failed: %w", err))
			r.Logger.Error(fmt.Sprintf("[KAFKA] Failed event payload: %s", payload))
		}

		globalReturnedRec = returnedRec
		globalErr = nil
	})

	return globalReturnedRec, globalErr
}
