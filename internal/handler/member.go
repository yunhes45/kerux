package handler

import (
	"errors"
	"net/http"

	"github.com/yunhes45/kerux/internal/auth"
)

func currentMember(r *http.Request) (int64, error) {
	id, ok := auth.MemberID(r.Context())
	if !ok {
		return 0, errors.New("인증 필요")
	}

	return id, nil
}
