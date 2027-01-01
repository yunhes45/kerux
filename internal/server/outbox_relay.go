package server

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yunhes45/kerux/internal/config"
	"github.com/yunhes45/kerux/internal/relay"
	"github.com/yunhes45/kerux/internal/repository"
)

func startOutboxRelay(ctx context.Context, cfg config.Config, pool *pgxpool.Pool) {
	outboxRepo := repository.NewOutboxRepo(pool)

	go func() {
		err := relay.RunOutbox(ctx, cfg.KafkaBrokers, outboxRepo)
		if err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("outbox relay stopped: %v", err)
		}
	}()
}
