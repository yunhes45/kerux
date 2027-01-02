package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/yunhes45/kerux/internal/service"
)

type participantItem struct {
	MemberID    int64  `json:"member_id"`
	Username    string `json:"username,omitempty"`
	LastReadSeq int64  `json:"last_read_seq"`
}

type messageListResponse struct {
	Messages []messageItem     `json:"messages"`
	HasMore  bool              `json:"has_more"`
	Members  []participantItem `json:"members"`
}

func RegisterMessageList(mux *http.ServeMux, reader service.MessageReader) {
	mux.HandleFunc("GET /api/v1/rooms/{id}/messages", listMessages(reader))
}

func listMessages(reader service.MessageReader) http.HandlerFunc {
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

		before, err := optionalInt(r, "before")
		if err != nil {
			http.Error(w, "잘못된 요청", http.StatusBadRequest)
			return
		}

		limit, err := optionalInt(r, "limit")
		if err != nil {
			http.Error(w, "잘못된 요청", http.StatusBadRequest)
			return
		}

		page, err := service.ListMessages(r.Context(), reader, roomID, me, before, int(limit))
		if errors.Is(err, service.ErrInvalidRequest) {
			http.Error(w, "잘못된 요청", http.StatusBadRequest)
			return
		}
		if errors.Is(err, service.ErrNotFound) {
			http.Error(w, "방을 찾을 수 없음", http.StatusNotFound)
			return
		}
		if err != nil {
			log.Printf("list messages: %v", err)
			http.Error(w, "서버 오류", http.StatusInternalServerError)
			return
		}

		items := make([]messageItem, 0, len(page.Messages))
		for _, message := range page.Messages {
			items = append(items, toMessageItem(message))
		}

		members := make([]participantItem, 0, len(page.Members))
		for _, member := range page.Members {
			members = append(members, participantItem{
				MemberID:    member.MemberID,
				Username:    member.Username,
				LastReadSeq: member.LastReadSeq,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(messageListResponse{Messages: items, HasMore: page.HasMore, Members: members})
	}
}

func optionalInt(r *http.Request, key string) (int64, error) {
	raw := r.URL.Query().Get(key)
	if raw == "" {
		return 0, nil
	}

	return strconv.ParseInt(raw, 10, 64)
}
