package model

type Message struct {
	ID       int64  `json:"id"`
	ChatID   int64  `json:"chat_id"`
	SenderID int64  `json:"sender"`
	Content  string `json:"content"`
}
