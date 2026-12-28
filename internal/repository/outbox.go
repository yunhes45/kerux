package repository

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/google/uuid"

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
