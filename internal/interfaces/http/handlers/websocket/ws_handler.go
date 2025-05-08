package websocket

import (
	"log"
	"net/http"
	"strconv"

	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/interfaces/http/handlers/websocket/hub"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func WsHandler(h *hub.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		group := c.Query("group")
		role := c.Query("role")
		userIDStr := c.Query("user")

		var userID uint64
		if userIDStr != "" {
			var err error
			userID, err = strconv.ParseUint(userIDStr, 10, 64)
			if err != nil {
				log.Println("Erro ao converter userID:", err)
				userID = 0
			}
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			log.Println("Erro no upgrade:", err)
			return
		}

		client := &hub.Connection{
			WS:     conn,
			Groups: make(map[string]bool),
			Role:   role,
			UserID: userID,
		}
		if group != "" {
			client.Groups[group] = true
		}

		h.Register <- client

		go func() {
			defer func() {
				h.Unregister <- client
			}()
			for {
				if _, _, err := conn.ReadMessage(); err != nil {
					break
				}
			}
		}()
	}
}
