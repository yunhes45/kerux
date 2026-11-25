package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yunhes45/kerux/internal/repository/sqlcgen"
	"github.com/yunhes45/kerux/internal/service"
)

type MemberRepo struct {
	q *sqlcgen.Queries
}

func NewMemberRepo(pool *pgxpool.Pool) *MemberRepo {
	return &MemberRepo{q: sqlcgen.New(pool)}
}

func (r *MemberRepo) Upsert(ctx context.Context, member service.Member) (bool, error) {
	rows, err := r.q.UpsertMember(ctx, sqlcgen.UpsertMemberParams{
		MemberID:           member.MemberID,
		Username:           member.Username,
		Email:              member.Email,
		Realname:           member.Realname,
		Mobile:             member.Mobile,
		ProfileImgPath:     toText(member.ProfileImgPath),
		ProfileImgSaveName: toText(member.ProfileImgSaveName),
		Version:            member.Version,
	})
	if err != nil {
		return false, err
	}

	return rows > 0, nil
}

func (r *MemberRepo) Delete(ctx context.Context, memberID int64) error {
	return r.q.DeleteMember(ctx, memberID)
}

func toText(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}

	return pgtype.Text{String: *value, Valid: true}
}
