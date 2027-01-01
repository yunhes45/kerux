package server

import (
	"context"
	"errors"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/yunhes45/kerux/internal/config"
	"github.com/yunhes45/kerux/internal/consumer"
	"github.com/yunhes45/kerux/internal/realtime"
	"github.com/yunhes45/kerux/internal/repository"
)

func startMemberConsumer(ctx context.Context, cfg config.Config, pool *pgxpool.Pool) {
	memberRepo := repository.NewMemberRepo(pool)

	go func() {
		err := consumer.RunMember(ctx, cfg.KafkaBrokers, memberRepo)
		if err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("member consumer stopped: %v", err)
		}
	}()
}

func startMessageConsumer(ctx context.Context, cfg config.Config, hub *realtime.Hub) {
	go func() {
		err := consumer.RunMessage(ctx, cfg.KafkaBrokers, hub)
		if err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("message consumer stopped: %v", err)
		}
	}()
}
