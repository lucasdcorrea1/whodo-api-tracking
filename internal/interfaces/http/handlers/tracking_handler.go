package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	permissions "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/permissions"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/application/usecases"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/infra/services/websocketservice"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/interfaces/http/handlers/websocket/hub"

	"github.com/gin-gonic/gin"
)

type StartTrackingRequest struct {
	UserID uint64 `json:"userId" binding:"required"`
	Notes  string `json:"notes"`
}

type EndTrackingRequest struct {
	UserID uint64 `json:"userId" binding:"required"`
	Notes  string `json:"notes"`
}

type TrackingHandler struct {
	trackingUseCase   usecases.TrackingUseCase
	permissionService *permissions.PermissionService
	hub               *hub.Hub
}

func NewTrackingHandler(trackingUseCase usecases.TrackingUseCase, permissionService *permissions.PermissionService, h *hub.Hub) *TrackingHandler {
	return &TrackingHandler{
		trackingUseCase:   trackingUseCase,
		permissionService: permissionService,
		hub:               h,
	}
}

func (h *TrackingHandler) GetTrackingEntityByUser(c *gin.Context) {
	user, errResp := h.permissionService.GetUser(c)
	if errResp != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": errResp.Error()})
		return
	}

	isAdmin, err := h.permissionService.IsAdmin(user.Roles)
	isSuperAdmin, err := h.permissionService.IsSuperAdmin(user.Roles)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	entityID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID da entidade inválido"})
		return
	}

	userId, err := strconv.ParseUint(c.Query("userId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID do usuário inválido"})
		return
	}

	if user.ID != userId && !isAdmin && !isSuperAdmin {
		c.JSON(http.StatusForbidden, gin.H{"error": "Você não tem permissão para visualizar os dados deste usuário"})
		return
	}

	entityType := c.Param("type")
	if entityType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tipo da entidade é obrigatório"})
		return
	}

	users, err := h.trackingUseCase.GetTrackingEntityByUser(entityID, entityType, userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tracking by user", "user": users})
}

// @Summary Inicia o tracking de uma entidade
// @Description Inicia o tracking de tempo de uma entidade específica
// @Tags Tracking
// @Produce json
// @Param id path int true "ID da entidade"
// @Param type path string true "Tipo da entidade"
// @Success 200 {object} models.TimeTrackingSession
// @Failure 400 {object} map[string]string
// @Router /api/v1/tracking/{type}/{id}/start [post]
func (h *TrackingHandler) StartTracking(c *gin.Context) {
	user, errResp := h.permissionService.GetUser(c)
	if errResp != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": errResp.Error()})
		return
	}

	entityID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID da entidade inválido"})
		return
	}

	entityType := c.Param("type")
	if entityType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tipo da entidade é obrigatório"})
		return
	}

	var req StartTrackingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Requisição inválida: " + err.Error()})
		return
	}

	if errResp != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": errResp.Error()})
		return
	}

	isAdmin, err := h.permissionService.IsAdmin(user.Roles)
	isSuperAdmin, err := h.permissionService.IsSuperAdmin(user.Roles)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !isAdmin && !isSuperAdmin && user.ID != req.UserID {
		c.JSON(http.StatusForbidden, gin.H{"error": "você não tem permissão para iniciar tracking para outro usuário"})
		return
	}

	if !isAdmin {
		req.UserID = user.ID
	}

	now := time.Now()
	session := &models.TimeTrackingSession{
		EntityID:   entityID,
		EntityType: entityType,
		UserID:     req.UserID,
		StartTime:  now,
		Status:     models.StatusActive,
	}

	event := &models.TimeTrackingEvent{
		UserID:         req.UserID,
		EventType:      models.EventStart,
		EventTimestamp: now,
		Details:        req.Notes,
	}

	if err := h.trackingUseCase.StartTracking(session, event, isAdmin); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	wsService := websocketservice.NewWebSocketService(h.hub)
	eventData, _ := json.Marshal(event)
	wsService.Publish("", "", 0, eventData)
	if err == nil {
		if event.UserID != 0 {
			wsService.Publish("user", "tracking-list", event.UserID, eventData)
		}
		wsService.Publish("admin", "tracking-list", 0, eventData)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tracking iniciado com sucesso", "session": session})
}

// @Summary Finaliza o tracking de uma entidade
// @Description Finaliza o tracking de tempo de uma entidade específica
// @Tags Tracking
// @Produce json
// @Param id path int true "ID da entidade"
// @Param type path string true "Tipo da entidade"
// @Success 200 {object} models.TimeTrackingEvent
// @Failure 400 {object} map[string]string
// @Router /api/v1/tracking/{type}/{id}/end [post]
func (h *TrackingHandler) EndTracking(c *gin.Context) {
	user, errResp := h.permissionService.GetUser(c)
	if errResp != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": errResp.Error()})
		return
	}

	entityID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID da entidade inválido"})
		return
	}

	entityType := c.Param("type")
	if entityType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tipo da entidade é obrigatório"})
		return
	}

	var req EndTrackingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Requisição inválida: " + err.Error()})
		return
	}

	isAdmin, err := h.permissionService.IsAdmin(user.Roles)
	isSuperAdmin, err := h.permissionService.IsSuperAdmin(user.Roles)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !isAdmin && !isSuperAdmin && user.ID != req.UserID {
		c.JSON(http.StatusForbidden, gin.H{"error": "você não tem permissão para finalizar tracking de outro usuário"})
		return
	}

	if !isAdmin {
		req.UserID = user.ID
	}

	now := time.Now()
	event := &models.TimeTrackingEvent{
		UserID:         req.UserID,
		EventType:      models.EventStop,
		EventTimestamp: now,
		Details:        req.Notes,
	}

	if err := h.trackingUseCase.EndTracking(entityID, entityType, event, isAdmin); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	wsService := websocketservice.NewWebSocketService(h.hub)
	eventData, _ := json.Marshal(event)
	wsService.Publish("", "", 0, eventData)
	if err == nil {
		if event.UserID != 0 {
			wsService.Publish("user", "tracking-list", event.UserID, eventData)
		}
		wsService.Publish("admin", "tracking-list", 0, eventData)
	}
	c.JSON(http.StatusOK, gin.H{"message": "Tracking finalizado com sucesso", "event": event})
}

// @Summary Obtém histórico de tracking
// @Description Retorna o histórico completo de tracking de uma entidade
// @Tags Tracking
// @Produce json
// @Param id path int true "ID da entidade"
// @Param type path string true "Tipo da entidade"
// @Param userId query int false "ID do usuário para filtrar (apenas para admins)"
// @Success 200 {array} models.TimeTrackingSession
// @Failure 400 {object} map[string]string
// @Router /api/v1/tracking/{type}/{id}/history [get]
func (h *TrackingHandler) GetTrackingHistory(c *gin.Context) {
	user, errResp := h.permissionService.GetUser(c)
	if errResp != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": errResp.Error()})
		return
	}

	entityID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID da entidade inválido"})
		return
	}

	entityType := c.Param("type")
	if entityType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tipo da entidade é obrigatório"})
		return
	}

	isAdmin, err := h.permissionService.IsAdmin(user.Roles)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var sessions []models.TimeTrackingSession

	filterUserID := c.Query("userId")

	if isAdmin {
		if filterUserID != "" {
			filterID, err := strconv.ParseUint(filterUserID, 10, 64)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "ID do usuário para filtro inválido"})
				return
			}
			sessions, err = h.trackingUseCase.GetTrackingHistoryByUser(entityID, entityType, filterID)
		} else {
			sessions, err = h.trackingUseCase.GetTrackingHistory(entityID, entityType)
		}
	} else {
		sessions, err = h.trackingUseCase.GetTrackingHistoryByUser(entityID, entityType, user.ID)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, sessions)
}

func (h *TrackingHandler) GetAllTrackingHistory(c *gin.Context) {
	user, errResp := h.permissionService.GetUser(c)
	if errResp != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": errResp.Error()})
		return
	}

	isAdmin, err := h.permissionService.IsAdmin(user.Roles)
	isSuperAdmin, err := h.permissionService.IsSuperAdmin(user.Roles)
	// isUser, err := h.permissionService.IsUser(user.Roles)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	startDateStr := c.Query("startDate")
	endDateStr := c.Query("endDate")
	filterUserID := c.Query("userId")

	entityID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID da entidade inválido"})
		return
	}

	entityType := c.Param("type")
	if entityType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tipo da entidade é obrigatório"})
		return
	}

	var startDate, endDate time.Time
	var parseErr error

	if startDateStr != "" {
		startDate, parseErr = time.Parse("2006-01-02", startDateStr)
		if parseErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Data inicial inválida"})
			return
		}
	}

	if endDateStr != "" {
		endDate, parseErr = time.Parse("2006-01-02", endDateStr)
		if parseErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Data final inválida"})
			return
		}
	}

	var targetUserID uint64

	if filterUserID != "" {
		targetUserID, err = strconv.ParseUint(filterUserID, 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID do usuário para filtro inválido"})
			return
		}

		if !isAdmin && targetUserID != user.ID {
			c.JSON(http.StatusForbidden, gin.H{"error": "Você não tem permissão para visualizar dados de outro usuário"})
			return
		}
	} else if !isAdmin && !isSuperAdmin {
		targetUserID = user.ID
	}

	var sessions []models.TimeTrackingSession
	var err2 error

	if isSuperAdmin {
		sessions, err2 = h.trackingUseCase.GetAllUsersTrackingHistory(entityID, entityType, nil, startDate, endDate)
	} else if isAdmin {
		companyID := user.CompanyID
		sessions, err2 = h.trackingUseCase.GetAllUsersTrackingHistory(entityID, entityType, companyID, startDate, endDate)
	} else {
		sessions, err2 = h.trackingUseCase.GetAllTrackingHistory(targetUserID, startDate, endDate)
	}

	if err2 != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err2.Error()})
		return
	}

	c.JSON(http.StatusOK, sessions)
}
