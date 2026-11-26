package repository

import (
	"database/sql"

	"beresta/internal/model"
)

type MessageRepository struct {
	db *sql.DB
}

func NewMessageRepository(db *sql.DB) *MessageRepository {
	return &MessageRepository{db: db}
}

func (r *MessageRepository) Create(chatID, userID int64, content string) error {
	_, err := r.db.Exec(
		"INSERT INTO messages (chat_id, sender_id, content) VALUES ($1, $2, $3)",
		chatID, userID, content,
	)
	return err
}

func (r *MessageRepository) Get(chatID int64) ([]model.Message, error) {
	rows, err := r.db.Query(
		"SELECT id, chat_id, sender_id, content FROM messages WHERE chat_id = $1 ORDER BY id ASC",
		chatID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []model.Message

	for rows.Next() {
		var msg model.Message
		err := rows.Scan(&msg.ID, &msg.ChatID, &msg.SenderID, &msg.Content)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, nil
}
