package transport

import (
	"net/http"

	"beresta/internal/handler"
	"beresta/internal/middleware"
	"beresta/internal/websocket"
)

func NewRouter(
	authHandler *handler.AuthHandler,
	chatHandler *handler.ChatHandler,
	messageHandler *handler.MessageHandler,
	wsHandler *websocket.WSHandler,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/auth/register", authHandler.Register)
	mux.HandleFunc("/auth/login", authHandler.Login)

	mux.HandleFunc("/chats/create", middleware.Auth(chatHandler.Create))
	mux.HandleFunc("/chats", middleware.Auth(chatHandler.Get))

	mux.HandleFunc("/messages/send", middleware.Auth(messageHandler.Send))
	mux.HandleFunc("/messages", middleware.Auth(messageHandler.Get))

	mux.HandleFunc("/ws", wsHandler.Handle)

	return enableCORS(mux)
}

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
