package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/yunhes45/kerux/internal/service"
)

func (r *MemberRepo) FindByUsername(ctx context.Context, username string) (service.MemberRef, bool, error) {
	row, err := r.q.FindMemberByUsername(ctx, username)
	if errors.Is(err, pgx.ErrNoRows) {
		return service.MemberRef{}, false, nil
	}
	if err != nil {
		return service.MemberRef{}, false, err
	}

	return service.MemberRef{MemberID: row.MemberID, Username: row.Username}, true, nil
}
