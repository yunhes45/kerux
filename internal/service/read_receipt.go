package service

import "context"

type ReadState struct {
	LastSeq     int64
	LastReadSeq int64
}

type ReadUpdated struct {
	ConversationID int64
	MemberID       int64
	LastReadSeq    int64
	RecipientIDs   []int64
}

type ReadTx interface {
	LockReadState(ctx context.Context, conversationID, memberID int64) (state ReadState, isMember bool, err error)
	MarkRead(ctx context.Context, conversationID, memberID, seq int64) error
	ListMemberIDs(ctx context.Context, conversationID int64) ([]int64, error)
	EnqueueReadUpdated(ctx context.Context, event ReadUpdated) error
}

type ReadStore interface {
	InReadTx(ctx context.Context, fn func(tx ReadTx) error) error
}

func MarkRead(ctx context.Context, store ReadStore, conversationID, memberID, seq int64) error {
	if conversationID <= 0 || memberID <= 0 || seq <= 0 {
		return ErrInvalidRequest
	}

	return store.InReadTx(ctx, func(tx ReadTx) error {
		state, isMember, err := tx.LockReadState(ctx, conversationID, memberID)
		if err != nil {
			return err
		}
		if !isMember {
			return ErrNotFound
		}

		readSeq := min(seq, state.LastSeq)
		if readSeq <= state.LastReadSeq {
			return nil
		}

		if err := tx.MarkRead(ctx, conversationID, memberID, readSeq); err != nil {
			return err
		}

		recipientIDs, err := tx.ListMemberIDs(ctx, conversationID)
		if err != nil {
			return err
		}

		return tx.EnqueueReadUpdated(ctx, ReadUpdated{
			ConversationID: conversationID,
			MemberID:       memberID,
			LastReadSeq:    readSeq,
			RecipientIDs:   recipientIDs,
		})
	})
}
