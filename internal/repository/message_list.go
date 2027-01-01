package repository

import (
	"context"

	"github.com/yunhes45/kerux/internal/repository/sqlcgen"
	"github.com/yunhes45/kerux/internal/service"
)

func (r *MessageRepo) IsMember(ctx context.Context, conversationID, memberID int64) (bool, error) {
	return sqlcgen.New(r.pool).IsRoomMember(ctx, sqlcgen.IsRoomMemberParams{
		ConversationID: conversationID,
		MemberID:       memberID,
	})
}

func (r *MessageRepo) ListNewestBefore(ctx context.Context, conversationID, beforeSeq int64, limit int) ([]service.Message, error) {
	rows, err := sqlcgen.New(r.pool).ListMessagesBefore(ctx, sqlcgen.ListMessagesBeforeParams{
		ConversationID: conversationID,
		BeforeSeq:      beforeSeq,
		PageSize:       int32(limit),
	})
	if err != nil {
		return nil, err
	}

	messages := make([]service.Message, 0, len(rows))
	for _, row := range rows {
		messages = append(messages, toMessage(row))
	}

	return messages, nil
}

func (r *MessageRepo) ListReadPositions(ctx context.Context, conversationID int64) ([]service.ReadPosition, error) {
	rows, err := sqlcgen.New(r.pool).ListReadPositions(ctx, conversationID)
	if err != nil {
		return nil, err
	}

	positions := make([]service.ReadPosition, 0, len(rows))
	for _, row := range rows {
		positions = append(positions, service.ReadPosition{MemberID: row.MemberID, LastReadSeq: row.LastReadSeq})
	}

	return positions, nil
}
