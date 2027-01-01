package repository

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yunhes45/kerux/internal/repository/sqlcgen"
	"github.com/yunhes45/kerux/internal/service"
)

const messageTopic = "message.v1"

type messageSentPayload struct {
	ConversationID int64     `json:"conversation_id"`
	Seq            int64     `json:"seq"`
	SenderID       int64     `json:"sender_id"`
	ClientMsgID    uuid.UUID `json:"client_msg_id"`
	Body           string    `json:"body"`
	CreatedAt      time.Time `json:"created_at"`
	RecipientIDs   []int64   `json:"recipient_ids"`
	Type           string    `json:"type"`
}

func (t *messageTx) EnqueueMessageSent(ctx context.Context, event service.MessageSent) error {
	payload, err := json.Marshal(messageSentPayload{
		Type:           "message.created",
		ConversationID: event.Message.ConversationID,
		Seq:            event.Message.Seq,
		SenderID:       event.Message.SenderID,
		ClientMsgID:    event.Message.ClientMsgID,
		Body:           event.Message.Body,
		CreatedAt:      event.Message.CreatedAt,
		RecipientIDs:   event.RecipientIDs,
	})
	if err != nil {
		return err
	}

	return t.q.InsertOutbox(ctx, sqlcgen.InsertOutboxParams{
		Topic:      messageTopic,
		MessageKey: strconv.FormatInt(event.Message.ConversationID, 10),
		Payload:    payload,
	})
}

type OutboxRepo struct {
	pool *pgxpool.Pool
}

func NewOutboxRepo(pool *pgxpool.Pool) *OutboxRepo {
	return &OutboxRepo{pool: pool}
}

func (r *OutboxRepo) InOutboxTx(ctx context.Context, fn func(tx service.OutboxTx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := fn(&outboxTx{q: sqlcgen.New(tx)}); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

type outboxTx struct {
	q *sqlcgen.Queries
}

func (t *outboxTx) LockBatch(ctx context.Context, limit int) ([]service.OutboxEntry, error) {
	rows, err := t.q.LockOutboxBatch(ctx, int32(limit))
	if err != nil {
		return nil, err
	}

	entries := make([]service.OutboxEntry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, service.OutboxEntry{
			ID:      row.ID,
			Topic:   row.Topic,
			Key:     row.MessageKey,
			Payload: row.Payload,
		})
	}

	return entries, nil
}

func (t *outboxTx) Delete(ctx context.Context, ids []int64) error {
	return t.q.DeleteOutbox(ctx, ids)
}

type readUpdatedPayload struct {
	Type           string  `json:"type"`
	ConversationID int64   `json:"conversation_id"`
	MemberID       int64   `json:"member_id"`
	LastReadSeq    int64   `json:"last_read_seq"`
	RecipientIDs   []int64 `json:"recipient_ids"`
}

func (t *messageTx) EnqueueReadUpdated(ctx context.Context, event service.ReadUpdated) error {
	payload, err := json.Marshal(readUpdatedPayload{
		Type:           "read.updated",
		ConversationID: event.ConversationID,
		MemberID:       event.MemberID,
		LastReadSeq:    event.LastReadSeq,
		RecipientIDs:   event.RecipientIDs,
	})
	if err != nil {
		return err
	}

	return t.q.InsertOutbox(ctx, sqlcgen.InsertOutboxParams{
		Topic:      messageTopic,
		MessageKey: strconv.FormatInt(event.ConversationID, 10),
		Payload:    payload,
	})
}
