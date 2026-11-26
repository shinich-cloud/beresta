package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"beresta/internal/middleware"
	"beresta/internal/service"
	"beresta/internal/websocket"
)

type MessageHandler struct {
	service *service.MessageService
	hub     *websocket.Hub
}

func NewMessageHandler(s *service.MessageService, hub *websocket.Hub) *MessageHandler {
	return &MessageHandler{
		service: s,
		hub:     hub,
	}
}

func (h *MessageHandler) Send(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ChatID  int64  `json:"chat_id"`
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	userID := r.Context().Value(middleware.UserIDKey).(int64)

	err := h.service.Send(req.ChatID, userID, req.Content)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	payload, _ := json.Marshal(map[string]interface{}{
		"chat_id": req.ChatID,
		"sender":  userID,
		"content": req.Content,
	})

	h.hub.BroadcastToRoom(req.ChatID, payload)

	w.Write([]byte("ok"))
}

func (h *MessageHandler) Get(w http.ResponseWriter, r *http.Request) {
	chatIDStr := r.URL.Query().Get("chat_id")
	chatID, err := strconv.ParseInt(chatIDStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid chat_id", http.StatusBadRequest)
		return
	}

	data, err := h.service.GetMessages(chatID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(data)
}
