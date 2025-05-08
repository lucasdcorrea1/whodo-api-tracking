package websocketservice

import "gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/interfaces/http/handlers/websocket/hub"

type WebSocketService struct {
	Hub *hub.Hub
}

func NewWebSocketService(h *hub.Hub) *WebSocketService {
	return &WebSocketService{Hub: h}
}

func (s *WebSocketService) Publish(group, role string, userID uint64, data []byte) {
	s.Hub.Broadcast <- hub.Message{
		Group:  group,
		Role:   role,
		UserID: userID,
		Data:   data,
	}
}
