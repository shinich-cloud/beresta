package repository

import (
	"database/sql"

	"beresta/internal/model"
)

type ChatRepository struct {
	db *sql.DB
}

func NewChatRepository(db *sql.DB) *ChatRepository {
	return &ChatRepository{db: db}
}

func (r *ChatRepository) CreateChat(title, chatType string, userID int64) (int64, error) {
	var chatID int64

	err := r.db.QueryRow(
		"INSERT INTO chats (title, type, created_by) VALUES ($1, $2, $3) RETURNING id",
		title, chatType, userID,
	).Scan(&chatID)
	if err != nil {
		return 0, err
	}

	_, err = r.db.Exec(
		"INSERT INTO chat_members (chat_id, user_id) VALUES ($1, $2)",
		chatID, userID,
	)
	if err != nil {
		return 0, err
	}

	return chatID, nil
}

func (r *ChatRepository) GetUserChats(userID int64) ([]model.Chat, error) {
	rows, err := r.db.Query(`
		SELECT
			c.id,
			c.title,
			c.type,
			c.created_by,
			COALESCE((
				SELECT m.content
				FROM messages m
				WHERE m.chat_id = c.id
				ORDER BY m.id DESC
				LIMIT 1
			), '') AS last_message
		FROM chats c
		JOIN chat_members cm ON cm.chat_id = c.id
		WHERE cm.user_id = $1
		ORDER BY c.id DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chats []model.Chat

	for rows.Next() {
		var chat model.Chat
		err := rows.Scan(
			&chat.ID,
			&chat.Title,
			&chat.Type,
			&chat.CreatedBy,
			&chat.LastMessage,
		)
		if err != nil {
			return nil, err
		}
		chats = append(chats, chat)
	}

	return chats, nil
}
