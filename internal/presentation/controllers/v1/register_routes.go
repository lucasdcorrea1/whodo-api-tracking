package v1

import (
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/domain/repository"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/interfaces/http/handlers/websocket/hub"

	roleUseCase "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/usecases"
	userUseCase "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/usecases"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine, trackingRepo repository.TrackingRepository, h *hub.Hub, authMiddleware gin.HandlerFunc, userUseCase userUseCase.UserUseCase, roleUseCase roleUseCase.RoleUseCase) {
	RegisterTrackingRoutes(router, trackingRepo, h, authMiddleware, userUseCase, roleUseCase)
}
