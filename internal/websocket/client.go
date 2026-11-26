package websocket

import "github.com/gorilla/websocket"

type Client struct {
	Conn   *websocket.Conn
	UserID int64
	ChatID int64
}
