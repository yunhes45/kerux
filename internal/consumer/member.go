package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"

	"github.com/yunhes45/kerux/internal/service"
)

const (
	MemberTopic    = "member.v1"
	MemberDLQTopic = "member.dlq.v1"
	memberGroup    = "kerux-member"
)

var errPoison = errors.New("처리할 수 없는 메시지")

type memberEvent struct {
	MemberID           int64   `json:"memberId"`
	Username           string  `json:"username"`
	Email              string  `json:"email"`
	Realname           string  `json:"realname"`
	Mobile             string  `json:"mobile"`
	ProfileImgPath     *string `json:"profileImgPath"`
	ProfileImgSaveName *string `json:"profileImgSaveName"`
	Version            int64   `json:"version"`
}

func RunMember(ctx context.Context, brokers []string, store service.MemberStore) error {
	client, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.ConsumerGroup(memberGroup),
		kgo.ConsumeTopics(MemberTopic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.DisableAutoCommit(),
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
			log.Printf("member fetch %s/%d: %v", topic, partition, err)
		})

		var records []*kgo.Record
		fetches.EachRecord(func(record *kgo.Record) {
			records = append(records, record)
		})

		for _, record := range records {
			if !processMember(ctx, client, store, record) {
				return ctx.Err()
			}
		}

		if len(records) == 0 {
			continue
		}

		if err := client.CommitRecords(ctx, records...); err != nil {
			log.Printf("member commit: %v", err)
		}
	}
}

func processMember(ctx context.Context, client *kgo.Client, store service.MemberStore, record *kgo.Record) bool {
	for attempt := 1; ; attempt++ {
		err := applyMemberRecord(ctx, store, record.Key, record.Value)
		if err == nil {
			return true
		}

		if errors.Is(err, errPoison) {
			return sendToDLQ(ctx, client, record, err)
		}

		log.Printf("member %s/%d@%d attempt %d: %v",
			record.Topic, record.Partition, record.Offset, attempt, err)

		select {
		case <-ctx.Done():
			return false
		case <-time.After(backoff(attempt)):
		}
	}
}

func sendToDLQ(ctx context.Context, client *kgo.Client, record *kgo.Record, cause error) bool {
	for attempt := 1; ; attempt++ {
		dead := &kgo.Record{
			Topic: MemberDLQTopic,
			Key:   record.Key,
			Value: record.Value,
			Headers: []kgo.RecordHeader{
				{Key: "reason", Value: []byte(cause.Error())},
				{Key: "source-topic", Value: []byte(record.Topic)},
				{Key: "source-offset", Value: []byte(strconv.FormatInt(record.Offset, 10))},
			},
		}

		err := client.ProduceSync(ctx, dead).FirstErr()
		if err == nil {
			log.Printf("member dead letter %s/%d@%d: %v", record.Topic, record.Partition, record.Offset, cause)
			return true
		}

		log.Printf("member dlq attempt %d: %v", attempt, err)

		select {
		case <-ctx.Done():
			return false
		case <-time.After(backoff(attempt)):
		}
	}
}

func applyMemberRecord(ctx context.Context, store service.MemberStore, key, value []byte) error {
	if value == nil {
		memberID, err := strconv.ParseInt(string(key), 10, 64)
		if err != nil {
			return fmt.Errorf("%w: key %q", errPoison, key)
		}

		return poisonIfInvalid(service.RemoveMember(ctx, store, memberID))
	}

	var event memberEvent
	if err := json.Unmarshal(value, &event); err != nil {
		return fmt.Errorf("%w: %v", errPoison, err)
	}

	_, err := service.ApplyMember(ctx, store, service.Member{
		MemberID:           event.MemberID,
		Username:           event.Username,
		Email:              event.Email,
		Realname:           event.Realname,
		Mobile:             event.Mobile,
		ProfileImgPath:     event.ProfileImgPath,
		ProfileImgSaveName: event.ProfileImgSaveName,
		Version:            event.Version,
	})

	return poisonIfInvalid(err)
}

func poisonIfInvalid(err error) error {
	if errors.Is(err, service.ErrInvalidRequest) {
		return fmt.Errorf("%w: %v", errPoison, err)
	}

	return err
}

func backoff(attempt int) time.Duration {
	delay := time.Duration(attempt) * 500 * time.Millisecond
	if delay > 10*time.Second {
		return 10 * time.Second
	}

	return delay
}
