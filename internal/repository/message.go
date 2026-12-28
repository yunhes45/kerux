package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yunhes45/kerux/internal/repository/sqlcgen"
	"github.com/yunhes45/kerux/internal/service"
)

type MessageRepo struct {
	pool *pgxpool.Pool
}

func NewMessageRepo(pool *pgxpool.Pool) *MessageRepo {
	return &MessageRepo{pool: pool}
}

func (r *MessageRepo) InTx(ctx context.Context, fn func(tx service.MessageTx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := fn(&messageTx{q: sqlcgen.New(tx)}); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

type messageTx struct {
	q *sqlcgen.Queries
}

func (t *messageTx) LockRoomForMember(ctx context.Context, conversationID, memberID int64) (bool, error) {
	_, err := t.q.LockRoomForMember(ctx, sqlcgen.LockRoomForMemberParams{
		ConversationID: conversationID,
		MemberID:       memberID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return true, nil
}

func (t *messageTx) FindByClientMsgID(ctx context.Context, conversationID, senderID int64, clientMsgID uuid.UUID) (service.Message, bool, error) {
	row, err := t.q.FindMessageByClientMsgID(ctx, sqlcgen.FindMessageByClientMsgIDParams{
		ConversationID: conversationID,
		SenderID:       senderID,
		ClientMsgID:    clientMsgID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return service.Message{}, false, nil
	}
	if err != nil {
		return service.Message{}, false, err
	}

	return toMessage(row), true, nil
}

func (t *messageTx) AdvanceRoom(ctx context.Context, conversationID int64) (int64, error) {
	return t.q.AdvanceRoom(ctx, conversationID)
}

func (t *messageTx) Insert(ctx context.Context, message service.NewMessage) (service.Message, error) {
	row, err := t.q.InsertMessage(ctx, sqlcgen.InsertMessageParams{
		ConversationID: message.ConversationID,
		Seq:            message.Seq,
		SenderID:       message.SenderID,
		ClientMsgID:    message.ClientMsgID,
		Body:           message.Body,
	})
	if err != nil {
		return service.Message{}, err
	}

	return toMessage(row), nil
}

func (t *messageTx) MarkRead(ctx context.Context, conversationID, memberID, seq int64) error {
	return t.q.MarkReadUpTo(ctx, sqlcgen.MarkReadUpToParams{
		Seq:            seq,
		ConversationID: conversationID,
		MemberID:       memberID,
	})
}

func (t *messageTx) ListMemberIDs(ctx context.Context, conversationID int64) ([]int64, error) {
	rows, err := t.q.ListRoomMembers(ctx, []int64{conversationID})
	if err != nil {
		return nil, err
	}

	memberIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		memberIDs = append(memberIDs, row.MemberID)
	}

	return memberIDs, nil
}

func toMessage(row sqlcgen.Message) service.Message {
	return service.Message{
		ConversationID: row.ConversationID,
		Seq:            row.Seq,
		SenderID:       row.SenderID,
		ClientMsgID:    row.ClientMsgID,
		Body:           row.Body,
		CreatedAt:      row.CreatedAt.Time,
	}
}
