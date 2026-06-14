package ws

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/chessai/backend/internal/service"
	"github.com/chessai/backend/pkg/logger"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

// inbound is the message envelope clients send.
type inbound struct {
	Type string `json:"type"` // "move" | "resign" | "ping"
	Move string `json:"move,omitempty"`
}

// outbound is the message envelope the server sends.
type outbound struct {
	Type  string `json:"type"` // "state" | "error" | "pong"
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

// Client wraps a single WebSocket connection.
type Client struct {
	conn   *websocket.Conn
	out    chan []byte
	gameID string
}

func (c *Client) send(msg []byte) {
	select {
	case c.out <- msg:
	default:
		// Drop slow clients rather than blocking the hub.
	}
}

// Handler upgrades HTTP connections to WebSocket and drives the game protocol.
type Handler struct {
	hub      *Hub
	games    *service.GameService
	upgrader websocket.Upgrader
}

// NewHandler constructs a WebSocket Handler. allowedOrigin "*" disables the
// origin check (development); otherwise origins are validated.
func NewHandler(hub *Hub, games *service.GameService, checkOrigin func(*http.Request) bool) *Handler {
	return &Handler{
		hub:   hub,
		games: games,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin:     checkOrigin,
		},
	}
}

// ServeWS handles GET /ws/games/{id}.
func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
	gameID := mux.Vars(r)["id"]
	if _, err := uuid.Parse(gameID); err != nil {
		http.Error(w, "invalid game id", http.StatusBadRequest)
		return
	}

	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		logger.FromContext(r.Context()).Warn("ws upgrade failed", "error", err)
		return
	}

	client := &Client{conn: conn, out: make(chan []byte, 16), gameID: gameID}
	h.hub.join(gameID, client)

	go h.writePump(client)
	h.readPump(r.Context(), client)
}

func (h *Handler) readPump(ctx context.Context, c *Client) {
	defer func() {
		h.hub.leave(c.gameID, c)
		_ = c.conn.Close()
		close(c.out)
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	// Push current state on connect.
	h.pushState(ctx, c)

	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		var msg inbound
		if err := json.Unmarshal(raw, &msg); err != nil {
			c.send(encode(outbound{Type: "error", Error: "invalid message"}))
			continue
		}
		h.handle(ctx, c, msg)
	}
}

func (h *Handler) handle(ctx context.Context, c *Client, msg inbound) {
	gameID, _ := uuid.Parse(c.gameID)
	switch msg.Type {
	case "ping":
		c.send(encode(outbound{Type: "pong"}))
	case "move":
		view, err := h.games.SubmitMove(ctx, gameID, msg.Move)
		if err != nil {
			c.send(encode(outbound{Type: "error", Error: err.Error()}))
			return
		}
		h.hub.Broadcast(c.gameID, encode(outbound{Type: "state", Data: view}))
	case "resign":
		view, err := h.games.Resign(ctx, gameID)
		if err != nil {
			c.send(encode(outbound{Type: "error", Error: err.Error()}))
			return
		}
		h.hub.Broadcast(c.gameID, encode(outbound{Type: "state", Data: view}))
	default:
		c.send(encode(outbound{Type: "error", Error: "unknown message type"}))
	}
}

func (h *Handler) pushState(ctx context.Context, c *Client) {
	gameID, _ := uuid.Parse(c.gameID)
	view, err := h.games.GetGame(ctx, gameID)
	if err != nil {
		c.send(encode(outbound{Type: "error", Error: err.Error()}))
		return
	}
	c.send(encode(outbound{Type: "state", Data: view}))
}

func (h *Handler) writePump(c *Client) {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	for {
		select {
		case msg, ok := <-c.out:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func encode(o outbound) []byte {
	b, _ := json.Marshal(o)
	return b
}
