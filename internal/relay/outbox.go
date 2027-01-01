package relay

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/yunhes45/kerux/internal/service"
)

const (
	pollInterval    = 200 * time.Millisecond
	retryInterval   = 3 * time.Second
	deliveryTimeout = 10 * time.Second
)

type kafkaPublisher struct {
	client *kgo.Client
}

func (p *kafkaPublisher) Publish(ctx context.Context, entries []service.OutboxEntry) error {
	records := make([]*kgo.Record, 0, len(entries))
	for _, entry := range entries {
		records = append(records, &kgo.Record{
			Topic: entry.Topic,
			Key:   []byte(entry.Key),
			Value: entry.Payload,
		})
	}

	return p.client.ProduceSync(ctx, records...).FirstErr()
}

func RunOutbox(ctx context.Context, brokers []string, store service.OutboxStore) error {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.RecordDeliveryTimeout(deliveryTimeout),
	)
	if err != nil {
		return fmt.Errorf("kafka client: %w", err)
	}
	defer client.Close()

	publisher := &kafkaPublisher{client: client}

	for {
		sent, err := service.RelayOutbox(ctx, store, publisher)

		wait := pollInterval
		if err != nil {
			log.Printf("outbox relay: %v", err)
			wait = retryInterval
		} else if sent == service.OutboxBatchSize {
			wait = 0
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
	}
}
