package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/yunhes45/kerux/internal/repository/sqlcgen"
	"github.com/yunhes45/kerux/internal/service"
)

func (r *MessageRepo) InReadTx(ctx context.Context, fn func(tx service.ReadTx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if err := fn(&messageTx{q: sqlcgen.New(tx)}); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (t *messageTx) LockReadState(ctx context.Context, conversationID, memberID int64) (service.ReadState, bool, error) {
	row, err := t.q.LockReadState(ctx, sqlcgen.LockReadStateParams{
		ConversationID: conversationID,
		MemberID:       memberID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return service.ReadState{}, false, nil
	}
	if err != nil {
		return service.ReadState{}, false, err
	}

	return service.ReadState{LastSeq: row.LastSeq, LastReadSeq: row.LastReadSeq}, true, nil
}
