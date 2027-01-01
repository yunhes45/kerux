package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/twmb/franz-go/pkg/kgo"
)

const MessageTopic = "message.v1"

type Deliverer interface {
	Deliver(memberIDs []int64, payload []byte)
}

func RunMessage(ctx context.Context, brokers []string, deliverer Deliverer) error {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.ConsumeTopics(MessageTopic),
		kgo.ConsumeStartOffset(kgo.NewOffset().AtEnd()),
	)
	if err != nil {
		return fmt.Errorf("kafka client: %w", err)
	}
	defer client.Close()

	for {
		fetches := client.PollFetches(ctx)
		if fetches.IsClientClosed() || ctx.Err() != nil {
			return ctx.Err()
		}

		fetches.EachError(func(topic string, partition int32, err error) {
			log.Printf("message fetch %s/%d: %v", topic, partition, err)
		})

		fetches.EachRecord(func(record *kgo.Record) {
			if err := deliverMessage(deliverer, record.Value); err != nil {
				log.Printf("message %s/%d@%d: %v", record.Topic, record.Partition, record.Offset, err)
			}
		})
	}
}

func deliverMessage(deliverer Deliverer, value []byte) error {
	var event map[string]json.RawMessage
	if err := json.Unmarshal(value, &event); err != nil {
		return err
	}

	var recipientIDs []int64
	if err := json.Unmarshal(event["recipient_ids"], &recipientIDs); err != nil {
		return fmt.Errorf("recipient_ids: %w", err)
	}
	delete(event, "recipient_ids")

	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	deliverer.Deliver(recipientIDs, payload)
	return nil
}
