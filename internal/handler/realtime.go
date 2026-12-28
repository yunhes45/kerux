package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"time"

	"github.com/coder/websocket"

	"github.com/yunhes45/kerux/internal/auth"
	"github.com/yunhes45/kerux/internal/realtime"
)

const authTimeout = 5 * time.Second

var readyFrame = []byte(`{"type":"ready"}`)

type authFrame struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

func RegisterRealtime(mux *http.ServeMux, hub *realtime.Hub, secret []byte, allowedOrigins []string) {
	mux.HandleFunc("GET /api/v1/ws", serveRealtime(hub, secret, originHosts(allowedOrigins)))
}

func serveRealtime(hub *realtime.Hub, secret []byte, originPatterns []string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: originPatterns})
		if err != nil {
			return
		}
		defer conn.CloseNow()

		memberID, err := authenticate(r.Context(), conn, secret)
		if err != nil {
			conn.Close(websocket.StatusPolicyViolation, "인증 필요")
			return
		}

		if err := conn.Write(r.Context(), websocket.MessageText, readyFrame); err != nil {
			return
		}

		err = realtime.Serve(r.Context(), hub, conn, memberID)
		if err != nil && !errors.Is(err, context.Canceled) && websocket.CloseStatus(err) == -1 {
			log.Printf("realtime member %d: %v", memberID, err)
		}
	}
}

func authenticate(ctx context.Context, conn *websocket.Conn, secret []byte) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, authTimeout)
	defer cancel()

	_, data, err := conn.Read(ctx)
	if err != nil {
		return 0, err
	}

	var frame authFrame
	if err := json.Unmarshal(data, &frame); err != nil || frame.Type != "auth" {
		return 0, errors.New("인증 프레임 아님")
	}

	return auth.Verify(secret, frame.Token)
}

func originHosts(origins []string) []string {
	hosts := make([]string, 0, len(origins))
	for _, origin := range origins {
		parsed, err := url.Parse(origin)
		if err == nil && parsed.Host != "" {
			hosts = append(hosts, parsed.Host)
		}
	}

	return hosts
}
