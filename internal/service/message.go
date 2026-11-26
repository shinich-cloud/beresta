package service

import (
	"beresta/internal/model"
	"beresta/internal/repository"
)

type MessageService struct {
	repo *repository.MessageRepository
}

func NewMessageService(r *repository.MessageRepository) *MessageService {
	return &MessageService{repo: r}
}

func (s *MessageService) Send(chatID int64, userID int64, content string) error {
	return s.repo.Create(chatID, userID, content)
}

func (s *MessageService) GetMessages(chatID int64) ([]model.Message, error) {
	return s.repo.Get(chatID)
}
