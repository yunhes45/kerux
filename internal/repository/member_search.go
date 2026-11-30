package repository

import (
	"context"

	"github.com/yunhes45/kerux/internal/service"
)

func (r *MemberRepo) FindByUsername(ctx context.Context, username string) ([]service.MemberRef, error) {
	rows, err := r.q.FindMembersByUsername(ctx, username)
	if err != nil {
		return nil, err
	}

	members := make([]service.MemberRef, 0, len(rows))
	for _, row := range rows {
		members = append(members, service.MemberRef{MemberID: row.MemberID, Username: row.Username})
	}

	return members, nil
}
