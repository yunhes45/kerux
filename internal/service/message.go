package service

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
)

const maxMessageLength = 4000

type Message struct {
	ConversationID int64
	Seq            int64
	SenderID       int64
	ClientMsgID    uuid.UUID
	Body           string
	CreatedAt      time.Time
}

type NewMessage struct {
	ConversationID int64
	Seq            int64
	SenderID       int64
	ClientMsgID    uuid.UUID
	Body           string
}

type Sent struct {
	Message Message
	Created bool
}

type MessageSent struct {
	Message      Message
	RecipientIDs []int64
}

type MessageTx interface {
	LockRoomForMember(ctx context.Context, conversationID, memberID int64) (isMember bool, err error)
	FindByClientMsgID(ctx context.Context, conversationID, senderID int64, clientMsgID uuid.UUID) (message Message, found bool, err error)
	AdvanceRoom(ctx context.Context, conversationID int64) (seq int64, err error)
	Insert(ctx context.Context, message NewMessage) (Message, error)
	MarkRead(ctx context.Context, conversationID, memberID, seq int64) error
	ListMemberIDs(ctx context.Context, conversationID int64) ([]int64, error)
	EnqueueMessageSent(ctx context.Context, event MessageSent) error
}

type MessageStore interface {
	InTx(ctx context.Context, fn func(tx MessageTx) error) error
}

func SendMessage(ctx context.Context, store MessageStore, conversationID, senderID int64, clientMsgID, body string) (Sent, error) {
	msgID, err := uuid.Parse(clientMsgID)
	if err != nil || msgID == uuid.Nil {
		return Sent{}, ErrInvalidRequest
	}
	if conversationID <= 0 || senderID <= 0 {
		return Sent{}, ErrInvalidRequest
	}
	if strings.TrimSpace(body) == "" || utf8.RuneCountInString(body) > maxMessageLength {
		return Sent{}, ErrInvalidRequest
	}

	var sent Sent

	err = store.InTx(ctx, func(tx MessageTx) error {
		isMember, err := tx.LockRoomForMember(ctx, conversationID, senderID)
		if err != nil {
			return err
		}
		if !isMember {
			return ErrNotFound
		}

		existing, found, err := tx.FindByClientMsgID(ctx, conversationID, senderID, msgID)
		if err != nil {
			return err
		}
		if found {
			sent = Sent{Message: existing}
			return nil
		}

		seq, err := tx.AdvanceRoom(ctx, conversationID)
		if err != nil {
			return err
		}

		message, err := tx.Insert(ctx, NewMessage{
			ConversationID: conversationID,
			Seq:            seq,
			SenderID:       senderID,
			ClientMsgID:    msgID,
			Body:           body,
		})
		if err != nil {
			return err
		}

		if err := tx.MarkRead(ctx, conversationID, senderID, message.Seq); err != nil {
			return err
		}

		recipientIDs, err := tx.ListMemberIDs(ctx, conversationID)
		if err != nil {
			return err
		}
		if err := tx.EnqueueMessageSent(ctx, MessageSent{Message: message, RecipientIDs: recipientIDs}); err != nil {
			return err
		}

		sent = Sent{Message: message, Created: true}
		return nil
	})
	if err != nil {
		return Sent{}, err
	}

	return sent, nil
}
