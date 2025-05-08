package hub

import "github.com/gorilla/websocket"

type Connection struct {
	WS     *websocket.Conn
	Groups map[string]bool
	Role   string
	UserID uint64
}
