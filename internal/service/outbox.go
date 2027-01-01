package service

import "context"

const OutboxBatchSize = 100

type OutboxEntry struct {
	ID      int64
	Topic   string
	Key     string
	Payload []byte
}

type OutboxTx interface {
	LockBatch(ctx context.Context, limit int) ([]OutboxEntry, error)
	Delete(ctx context.Context, ids []int64) error
}

type OutboxStore interface {
	InOutboxTx(ctx context.Context, fn func(tx OutboxTx) error) error
}

type Publisher interface {
	Publish(ctx context.Context, entries []OutboxEntry) error
}

func RelayOutbox(ctx context.Context, store OutboxStore, publisher Publisher) (int, error) {
	sent := 0

	err := store.InOutboxTx(ctx, func(tx OutboxTx) error {
		entries, err := tx.LockBatch(ctx, OutboxBatchSize)
		if err != nil {
			return err
		}
		if len(entries) == 0 {
			return nil
		}

		if err := publisher.Publish(ctx, entries); err != nil {
			return err
		}

		ids := make([]int64, 0, len(entries))
		for _, entry := range entries {
			ids = append(ids, entry.ID)
		}
		if err := tx.Delete(ctx, ids); err != nil {
			return err
		}

		sent = len(entries)
		return nil
	})
	if err != nil {
		return 0, err
	}

	return sent, nil
}
