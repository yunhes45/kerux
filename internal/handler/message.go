package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/yunhes45/kerux/internal/service"
)

const maxSendBodyBytes = 64 << 10

type sendMessageRequest struct {
	ClientMsgID string `json:"client_msg_id"`
	Body        string `json:"body"`
}

type messageItem struct {
	ConversationID int64     `json:"conversation_id"`
	Seq            int64     `json:"seq"`
	SenderID       int64     `json:"sender_id"`
	ClientMsgID    string    `json:"client_msg_id"`
	Body           string    `json:"body"`
	CreatedAt      time.Time `json:"created_at"`
}

func RegisterMessages(mux *http.ServeMux, store service.MessageStore) {
	mux.HandleFunc("POST /api/v1/rooms/{id}/messages", sendMessage(store))
}

func sendMessage(store service.MessageStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		me, err := currentMember(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		roomID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "잘못된 요청", http.StatusBadRequest)
			return
		}

		var req sendMessageRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSendBodyBytes)).Decode(&req); err != nil {
			http.Error(w, "잘못된 요청", http.StatusBadRequest)
			return
		}

		sent, err := service.SendMessage(r.Context(), store, roomID, me, req.ClientMsgID, req.Body)
		if errors.Is(err, service.ErrInvalidRequest) {
			http.Error(w, "잘못된 요청", http.StatusBadRequest)
			return
		}
		if errors.Is(err, service.ErrNotFound) {
			http.Error(w, "방을 찾을 수 없음", http.StatusNotFound)
			return
		}
		if err != nil {
			log.Printf("send message: %v", err)
			http.Error(w, "서버 오류", http.StatusInternalServerError)
			return
		}

		status := http.StatusOK
		if sent.Created {
			status = http.StatusCreated
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(toMessageItem(sent.Message))
	}
}

func toMessageItem(message service.Message) messageItem {
	return messageItem{
		ConversationID: message.ConversationID,
		Seq:            message.Seq,
		SenderID:       message.SenderID,
		ClientMsgID:    message.ClientMsgID.String(),
		Body:           message.Body,
		CreatedAt:      message.CreatedAt,
	}
}
