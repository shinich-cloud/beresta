package app

import (
	"log"
	"net/http"

	"beresta/internal/handler"
	"beresta/internal/repository"
	"beresta/internal/service"
	"beresta/internal/transport"
	"beresta/internal/websocket"
)

func Run() {
	db := repository.NewPostgresDB()

	userRepo := repository.NewUserRepository(db)
	chatRepo := repository.NewChatRepository(db)
	messageRepo := repository.NewMessageRepository(db)

	authService := service.NewAuthService(userRepo)
	chatService := service.NewChatService(chatRepo)
	messageService := service.NewMessageService(messageRepo)

	hub := websocket.NewHub()

	authHandler := handler.NewAuthHandler(authService)
	chatHandler := handler.NewChatHandler(chatService)
	messageHandler := handler.NewMessageHandler(messageService, hub)
	wsHandler := websocket.NewWSHandler(hub)

	router := transport.NewRouter(
		authHandler,
		chatHandler,
		messageHandler,
		wsHandler,
	)

	log.Println("Beresta V6 started on :8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
