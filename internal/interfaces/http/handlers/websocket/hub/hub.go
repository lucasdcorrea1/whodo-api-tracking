package hub

import "github.com/gorilla/websocket"

type Hub struct {
	Clients    map[*Connection]bool
	Register   chan *Connection
	Unregister chan *Connection
	Broadcast  chan Message
}

func NewHub() *Hub {
	return &Hub{
		Clients:    make(map[*Connection]bool),
		Register:   make(chan *Connection),
		Unregister: make(chan *Connection),
		Broadcast:  make(chan Message),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case conn := <-h.Register:
			h.Clients[conn] = true
		case conn := <-h.Unregister:
			if _, ok := h.Clients[conn]; ok {
				delete(h.Clients, conn)
				conn.WS.Close()
			}
		case msg := <-h.Broadcast:
			for conn := range h.Clients {
				if msg.UserID != 0 {
					if conn.UserID != msg.UserID {
						continue
					}
				}
				if msg.Group != "" {
					if !conn.Groups[msg.Group] {
						continue
					}
				}
				if msg.Role != "" {
					if conn.Role != msg.Role {
						continue
					}
				}
				if err := conn.WS.WriteMessage(websocket.TextMessage, msg.Data); err != nil {
					delete(h.Clients, conn)
					conn.WS.Close()
				}
			}
		}
	}
}
