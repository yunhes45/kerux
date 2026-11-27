package server

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yunhes45/kerux/internal/handler"
	"github.com/yunhes45/kerux/internal/repository"
)

func mountFeatures(mux *http.ServeMux, pool *pgxpool.Pool) {
	roomRepo := repository.NewRoomRepo(pool)
	memberRepo := repository.NewMemberRepo(pool)

	handler.RegisterHealth(mux)
	handler.RegisterRooms(mux, roomRepo)
	handler.RegisterRoomList(mux, roomRepo)

	handler.RegisterMemberSearch(mux, memberRepo)
}
