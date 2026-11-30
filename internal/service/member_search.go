package service

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
)

var ErrNotFound = errors.New("찾을 수 없음")

const maxUsernameLength = 50

type MemberRef struct {
	MemberID int64
	Username string
}

type MemberFinder interface {
	FindByUsername(ctx context.Context, username string) ([]MemberRef, error)
}

func FindMemberByUsername(ctx context.Context, finder MemberFinder, username string) (MemberRef, error) {
	username = strings.TrimSpace(username)
	if username == "" || utf8.RuneCountInString(username) > maxUsernameLength {
		return MemberRef{}, ErrInvalidRequest
	}

	members, err := finder.FindByUsername(ctx, username)
	if err != nil {
		return MemberRef{}, err
	}
	if len(members) == 0 {
		return MemberRef{}, ErrNotFound
	}

	return slices.MaxFunc(members, func(a, b MemberRef) int {
		return cmp.Compare(a.MemberID, b.MemberID)
	}), nil
}
