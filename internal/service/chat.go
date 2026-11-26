package service

import (
	"beresta/internal/model"
	"beresta/internal/repository"
)

type ChatService struct {
	repo *repository.ChatRepository
}

func NewChatService(r *repository.ChatRepository) *ChatService {
	return &ChatService{repo: r}
}

func (s *ChatService) Create(title string, userID int64) (int64, error) {
	return s.repo.CreateChat(title, "private", userID)
}

func (s *ChatService) GetUserChats(userID int64) ([]model.Chat, error) {
	return s.repo.GetUserChats(userID)
}
