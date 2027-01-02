package service

import (
	"context"
	"time"
)

const RoomTypeDirect = "DIRECT"

type RoomSummary struct {
	ID            int64
	Type          string
	PeerID        int64
	PeerUsername  string
	LastSeq       int64
	LastReadSeq   int64
	LastMessageAt *time.Time
}

func (s RoomSummary) Unread() int64 {
	unread := s.LastSeq - s.LastReadSeq
	if unread < 0 {
		return 0
	}
	return unread
}

type RoomMember struct {
	ID       int64
	Username string
}

type RoomLister interface {
	ListByMember(ctx context.Context, memberID int64) ([]RoomSummary, error)
	ListMembers(ctx context.Context, roomIDs []int64) (map[int64][]RoomMember, error)
}

func ListRooms(ctx context.Context, lister RoomLister, memberID int64) ([]RoomSummary, error) {
	if memberID <= 0 {
		return nil, ErrInvalidRequest
	}

	rooms, err := lister.ListByMember(ctx, memberID)
	if err != nil {
		return nil, err
	}

	directIDs := make([]int64, 0, len(rooms))
	for _, room := range rooms {
		if room.Type == RoomTypeDirect {
			directIDs = append(directIDs, room.ID)
		}
	}
	if len(directIDs) == 0 {
		return rooms, nil
	}

	members, err := lister.ListMembers(ctx, directIDs)
	if err != nil {
		return nil, err
	}

	for i := range rooms {
		if rooms[i].Type != RoomTypeDirect {
			continue
		}
		for _, member := range members[rooms[i].ID] {
			if member.ID != memberID {
				rooms[i].PeerID = member.ID
				rooms[i].PeerUsername = member.Username
			}
		}
	}

	return rooms, nil
}
