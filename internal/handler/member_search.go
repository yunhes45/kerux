package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/yunhes45/kerux/internal/service"
)

type memberSearchResponse struct {
	MemberID int64  `json:"member_id"`
	Username string `json:"username"`
}

func RegisterMemberSearch(mux *http.ServeMux, finder service.MemberFinder) {
	mux.HandleFunc("GET /api/v1/members/search", searchMember(finder))
}

func searchMember(finder service.MemberFinder) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, err := currentMember(r); err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		member, err := service.FindMemberByUsername(r.Context(), finder, r.URL.Query().Get("username"))
		if errors.Is(err, service.ErrInvalidRequest) {
			http.Error(w, "잘못된 요청", http.StatusBadRequest)
			return
		}
		if errors.Is(err, service.ErrNotFound) {
			http.Error(w, "회원을 찾을 수 없음", http.StatusNotFound)
			return
		}
		if err != nil {
			log.Printf("search member: %v", err)
			http.Error(w, "서버 오류", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(memberSearchResponse{MemberID: member.MemberID, Username: member.Username})
	}
}
