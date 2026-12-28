package realtime

import (
	"context"
	"time"

	"github.com/coder/websocket"
)

const (
	sendBuffer   = 64
	writeTimeout = 10 * time.Second
	pingInterval = 30 * time.Second
)

func Serve(ctx context.Context, hub *Hub, conn *websocket.Conn, memberID int64) error {
	ctx = conn.CloseRead(ctx)

	c := &client{
		send: make(chan []byte, sendBuffer),
		closeSlow: func() {
			go conn.Close(websocket.StatusPolicyViolation, "too slow")
		},
	}
	hub.add(memberID, c)
	defer hub.remove(memberID, c)

	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case payload := <-c.send:
			if err := write(ctx, conn, payload); err != nil {
				return err
			}
		case <-ticker.C:
			if err := ping(ctx, conn); err != nil {
				return err
			}
		}
	}
}

func write(ctx context.Context, conn *websocket.Conn, payload []byte) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()

	return conn.Write(ctx, websocket.MessageText, payload)
}

func ping(ctx context.Context, conn *websocket.Conn) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()

	return conn.Ping(ctx)
}
