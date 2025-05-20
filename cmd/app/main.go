package main

import (
	"log"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	databaseHandler "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/database"
	middleware "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/middleware"
	authRepo "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/repositories"
	roleUseCase "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/usecases"
	userUseCase "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/usecases"
	_ "gitlab.com/whodo-projects/saas/whodo-api-tracking/docs"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/app"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/interfaces/http/handlers/websocket"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/interfaces/http/handlers/websocket/hub"
	v1 "gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/presentation/controllers/v1"
	trackingModels "gitlab.com/whodo-projects/saas/whodo-api-tracking/shared/models"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/shared/repositories"
	"go.uber.org/zap"
)

func main() {
	app.LoadEnv()
	databaseHandler.InitDB()

	db := databaseHandler.GetDB()

	db.Config.DisableForeignKeyConstraintWhenMigrating = true

	migrator := db.Migrator()

	migrator.CreateTable(&trackingModels.TimeTrackingSession{})
	migrator.CreateTable(&trackingModels.TimeTrackingEvent{})
	migrator.CreateTable(&trackingModels.ManualTimeEntry{})

	migrator.CreateIndex(&trackingModels.TimeTrackingSession{}, "idx_tts_entity_user")
	migrator.CreateIndex(&trackingModels.TimeTrackingSession{}, "idx_time_tracking_sessions_status")
	migrator.CreateIndex(&trackingModels.ManualTimeEntry{}, "UserID")

	r := gin.Default()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	h := hub.NewHub()
	go h.Run()

	r.GET("/ws", websocket.WsHandler(h))

	trackingRepo := repositories.NewTrackingRepository()

	userRepo := authRepo.NewUserRepository()
	roleRepo := authRepo.NewRoleRepository()
	userUseCase := userUseCase.NewUserUseCase(userRepo)
	roleUseCase := roleUseCase.NewRoleUseCase(roleRepo)

	authMiddleware := middleware.AuthMiddleware(app.GetJwtSecret(), zap.NewExample())
	v1.RegisterRoutes(r, trackingRepo, h, authMiddleware, userUseCase, roleUseCase)

	log.Println("API is running on port 8045")
	if err := r.Run(":8045"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
