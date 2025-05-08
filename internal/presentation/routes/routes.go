package routes

import (
	"gitlab.com/whodo-projects/saas/whodo-api-auth/shared/permissions"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/application/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/domain/repository"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/interfaces/http/handlers"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/interfaces/http/handlers/websocket/hub"

	"github.com/gin-gonic/gin"
	roleUseCase "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/usecases"
	userUseCase "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/usecases"
)

func SetupRoutes(api *gin.RouterGroup, trackingRepo repository.TrackingRepository, h *hub.Hub, userUseCase userUseCase.UserUseCase, roleUseCase roleUseCase.RoleUseCase) {
	permissionSvc := permissions.NewPermissionService(userUseCase, roleUseCase)
	trackingUseCase := usecases.NewTrackingUseCase(trackingRepo, permissionSvc)
	trackingHandler := handlers.NewTrackingHandler(trackingUseCase, permissionSvc, h)

	api.POST("/tracking/:type/:id/start", trackingHandler.StartTracking)
	api.POST("/tracking/:type/:id/end", trackingHandler.EndTracking)
	api.GET("/tracking/:type/:id/history", trackingHandler.GetTrackingHistory)
	api.GET("/tracking/history/all", trackingHandler.GetAllTrackingHistory)
}
