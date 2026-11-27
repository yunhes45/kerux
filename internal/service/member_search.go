package service

import (
	"context"
	"errors"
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
	FindByUsername(ctx context.Context, username string) (member MemberRef, found bool, err error)
}

func FindMemberByUsername(ctx context.Context, finder MemberFinder, username string) (MemberRef, error) {
	username = strings.TrimSpace(username)
	if username == "" || utf8.RuneCountInString(username) > maxUsernameLength {
		return MemberRef{}, ErrInvalidRequest
	}

	member, found, err := finder.FindByUsername(ctx, username)
	if err != nil {
		return MemberRef{}, err
	}
	if !found {
		return MemberRef{}, ErrNotFound
	}

	return member, nil
}
