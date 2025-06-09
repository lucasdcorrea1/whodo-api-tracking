package v1

import (
	"github.com/gin-gonic/gin"
	permissions "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/permissions"
	roleUseCase "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/usecases"
	userUseCase "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/domain/repository"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/interfaces/http/handlers"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/interfaces/http/handlers/websocket/hub"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/shared/usecases"
)

func RegisterTrackingRoutes(router *gin.Engine,
	trackingRepo repository.TrackingRepository,
	h *hub.Hub,
	authMiddleware gin.HandlerFunc,
	userUseCase userUseCase.UserUseCase,
	roleUseCase roleUseCase.RoleUseCase,
) {

	permissionService := permissions.NewPermissionService(userUseCase, roleUseCase)
	trackingUseCase := usecases.NewTrackingUseCase(trackingRepo, permissionService)
	trackingHandler := handlers.NewTrackingHandler(trackingUseCase, permissionService, h)

	api := router.Group("/api/v1")
	api.Use(authMiddleware)
	{
		// Session
		api.POST("/tracking/:type/:id", trackingHandler.CreateTracking)
		api.GET("/tracking/:type/:id", trackingHandler.GetTracking)
		api.POST("/tracking/:type/:id/start", trackingHandler.StartTracking)
		api.POST("/tracking/:type/:id/end", trackingHandler.EndTracking)

		// Manual
		api.POST("/tracking/:type/:id/manual", trackingHandler.CreateManualTimeEntry)
		api.GET("/tracking/:type/:id/manual", trackingHandler.GetManualTimeEntry)

		api.GET("/tracking/:type/:id/history", trackingHandler.GetTrackingHistory)
		api.GET("/tracking/:type/:id/users", trackingHandler.GetTrackingEntityByUser)
		// api.GET("/tracking/:type/:id/all", trackingHandler.GetAllTrackingHistory)
		api.GET("/tracking/:type/users", trackingHandler.GetAllEntityByUser)
		api.GET("/tracking/:type/sessions/users", trackingHandler.GetAllEntitySessionByUser)

		// api.GET("/tracking/history/all", trackingHandler.GetAllTrackingHistory)
	}
}
