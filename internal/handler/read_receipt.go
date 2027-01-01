package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/yunhes45/kerux/internal/service"
)

const maxReadBodyBytes = 1 << 10

type markReadRequest struct {
	Seq int64 `json:"seq"`
}

func RegisterRead(mux *http.ServeMux, store service.ReadStore) {
	mux.HandleFunc("POST /api/v1/rooms/{id}/read", markRead(store))
}

func markRead(store service.ReadStore) http.HandlerFunc {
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

		var req markReadRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxReadBodyBytes)).Decode(&req); err != nil {
			http.Error(w, "잘못된 요청", http.StatusBadRequest)
			return
		}

		err = service.MarkRead(r.Context(), store, roomID, me, req.Seq)
		if errors.Is(err, service.ErrInvalidRequest) {
			http.Error(w, "잘못된 요청", http.StatusBadRequest)
			return
		}
		if errors.Is(err, service.ErrNotFound) {
			http.Error(w, "방을 찾을 수 없음", http.StatusNotFound)
			return
		}
		if err != nil {
			log.Printf("mark read: %v", err)
			http.Error(w, "서버 오류", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
