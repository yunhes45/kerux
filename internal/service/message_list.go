package service

import (
	"context"
	"math"
	"slices"
)

const (
	defaultPageSize = 50
	maxPageSize     = 100
)

type Participant struct {
	MemberID    int64
	Username    string
	LastReadSeq int64
}

type MessagePage struct {
	Messages []Message
	HasMore  bool
	Members  []Participant
}

type MessageReader interface {
	IsMember(ctx context.Context, conversationID, memberID int64) (bool, error)
	ListNewestBefore(ctx context.Context, conversationID, beforeSeq int64, limit int) ([]Message, error)
	ListParticipants(ctx context.Context, conversationID int64) ([]Participant, error)
}

func ListMessages(ctx context.Context, reader MessageReader, conversationID, memberID, beforeSeq int64, limit int) (MessagePage, error) {
	if conversationID <= 0 || memberID <= 0 || beforeSeq < 0 {
		return MessagePage{}, ErrInvalidRequest
	}
	if limit == 0 {
		limit = defaultPageSize
	}
	if limit < 0 || limit > maxPageSize {
		return MessagePage{}, ErrInvalidRequest
	}
	if beforeSeq == 0 {
		beforeSeq = math.MaxInt64
	}

	isMember, err := reader.IsMember(ctx, conversationID, memberID)
	if err != nil {
		return MessagePage{}, err
	}
	if !isMember {
		return MessagePage{}, ErrNotFound
	}

	messages, err := reader.ListNewestBefore(ctx, conversationID, beforeSeq, limit+1)
	if err != nil {
		return MessagePage{}, err
	}

	hasMore := len(messages) > limit
	if hasMore {
		messages = messages[:limit]
	}
	slices.Reverse(messages)

	members, err := reader.ListParticipants(ctx, conversationID)
	if err != nil {
		return MessagePage{}, err
	}

	return MessagePage{Messages: messages, HasMore: hasMore, Members: members}, nil
}
