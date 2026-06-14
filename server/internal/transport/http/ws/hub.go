// Package ws implements WebSocket game communication. The Hub tracks clients
// grouped by game ID so updates can be broadcast to every participant/spectator
// of a game. This is the foundation for future real-time multiplayer.
package ws

import "sync"

// Hub maintains the set of active clients per game room.
type Hub struct {
	mu    sync.RWMutex
	rooms map[string]map[*Client]struct{}
}

// NewHub creates an empty Hub.
func NewHub() *Hub {
	return &Hub{rooms: make(map[string]map[*Client]struct{})}
}

func (h *Hub) join(gameID string, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[gameID] == nil {
		h.rooms[gameID] = make(map[*Client]struct{})
	}
	h.rooms[gameID][c] = struct{}{}
}

func (h *Hub) leave(gameID string, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if room, ok := h.rooms[gameID]; ok {
		delete(room, c)
		if len(room) == 0 {
			delete(h.rooms, gameID)
		}
	}
}

// Broadcast sends a message to every client in a game room.
func (h *Hub) Broadcast(gameID string, msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.rooms[gameID] {
		c.send(msg)
	}
}
