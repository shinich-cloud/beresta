package websocket

import "sync"

type Hub struct {
	rooms map[int64]map[*Client]bool
	mu    sync.RWMutex
}

func NewHub() *Hub {
	return &Hub{
		rooms: make(map[int64]map[*Client]bool),
	}
}

func (h *Hub) Join(chatID int64, client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.rooms[chatID]; !ok {
		h.rooms[chatID] = make(map[*Client]bool)
	}

	h.rooms[chatID][client] = true
}

func (h *Hub) Leave(chatID int64, client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if room, ok := h.rooms[chatID]; ok {
		delete(room, client)
		if len(room) == 0 {
			delete(h.rooms, chatID)
		}
	}

	_ = client.Conn.Close()
}

func (h *Hub) BroadcastToRoom(chatID int64, msg []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	room, ok := h.rooms[chatID]
	if !ok {
		return
	}

	for client := range room {
		_ = client.Conn.WriteMessage(1, msg)
	}
}
