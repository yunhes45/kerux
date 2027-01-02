package repository

import (
	"context"

	"github.com/yunhes45/kerux/internal/repository/sqlcgen"
	"github.com/yunhes45/kerux/internal/service"
)

func (r *RoomRepo) ListByMember(ctx context.Context, memberID int64) ([]service.RoomSummary, error) {
	rows, err := sqlcgen.New(r.pool).ListRoomsByMember(ctx, memberID)
	if err != nil {
		return nil, err
	}

	list := make([]service.RoomSummary, 0, len(rows))
	for _, row := range rows {
		summary := service.RoomSummary{
			ID:          row.ID,
			Type:        row.Type,
			LastSeq:     row.LastSeq,
			LastReadSeq: row.LastReadSeq,
		}
		if row.LastMessageAt.Valid {
			at := row.LastMessageAt.Time
			summary.LastMessageAt = &at
		}
		list = append(list, summary)
	}

	return list, nil
}

func (r *RoomRepo) ListMembers(ctx context.Context, roomIDs []int64) (map[int64][]service.RoomMember, error) {
	rows, err := sqlcgen.New(r.pool).ListRoomMemberProfiles(ctx, roomIDs)
	if err != nil {
		return nil, err
	}

	members := make(map[int64][]service.RoomMember, len(roomIDs))
	for _, row := range rows {
		members[row.ConversationID] = append(members[row.ConversationID], service.RoomMember{
			ID:       row.MemberID,
			Username: row.Username,
		})
	}

	return members, nil
}
