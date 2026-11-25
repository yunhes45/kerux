package service

import (
	"context"
	"strings"
)

type Member struct {
	MemberID           int64
	Username           string
	Email              string
	Realname           string
	Mobile             string
	ProfileImgPath     *string
	ProfileImgSaveName *string
	Version            int64
}

type MemberStore interface {
	Upsert(ctx context.Context, member Member) (applied bool, err error)
	Delete(ctx context.Context, memberID int64) error
}

func ApplyMember(ctx context.Context, store MemberStore, member Member) (bool, error) {
	if member.MemberID <= 0 || strings.TrimSpace(member.Username) == "" || member.Version <= 0 {
		return false, ErrInvalidRequest
	}

	return store.Upsert(ctx, member)
}

func RemoveMember(ctx context.Context, store MemberStore, memberID int64) error {
	if memberID <= 0 {
		return ErrInvalidRequest
	}

	return store.Delete(ctx, memberID)
}
