package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	permissions "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/permissions"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/infra/services/websocketservice"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/interfaces/http/dto"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/interfaces/http/handlers/websocket/hub"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/shared/models"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/shared/usecases"

	"github.com/gin-gonic/gin"
)

type StartTrackingRequest struct {
	UserID *uint64 `json:"userId"`
	Notes  string  `json:"notes"`
}

type EndTrackingRequest struct {
	UserID *uint64 `json:"userId"`
	Notes  string  `json:"notes"`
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

// @Summary Cria uma entrada manual de tempo
// @Description Cria uma entrada manual de tempo para um usuário específico
// @Tags Tracking
// @Produce json
// @Param i// @Param id path int true "ID da entidade"

func (h *TrackingHandler) GetTracking(c *gin.Context) {
	user, errResp := h.permissionService.GetUser(c)
	if errResp != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": errResp.Error()})
		return
	}

	isAdmin, _ := h.permissionService.IsAdmin(user.Roles)
	isUser, _ := h.permissionService.IsUser(user.Roles)

	entityType := c.Param("type")
	userIdStr := c.Param("id")
	startDateStr := c.Query("startDate")
	endDateStr := c.Query("endDate")

	parsedUserID, _ := strconv.ParseUint(userIdStr, 10, 64)
	parsedStartDate, _ := time.Parse("2006-01-02", startDateStr)
	parsedEndDate, _ := time.Parse("2006-01-02", endDateStr)

	var userID *uint64

	if isAdmin {
		userID = &parsedUserID
	} else if isUser {
		userID = &user.ID
	}

	tracking, err := h.trackingUseCase.GetTracking(entityType, user.CompanyID, userID, parsedStartDate, parsedEndDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tracking", "tracking": tracking})
}

func (h *TrackingHandler) GetManualTimeEntry(c *gin.Context) {
	user, errResp := h.permissionService.GetUser(c)
	if errResp != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": errResp.Error()})
		return
	}

	isAdmin, _ := h.permissionService.IsAdmin(user.Roles)

	var userID *uint64

	if isAdmin {
		userIDStr := c.Query("userId")
		if userIDStr != "" {
			parsedUserID, _ := strconv.ParseUint(userIDStr, 10, 64)
			userID = &parsedUserID
		}
	} else {
		userID = &user.ID
	}

	entityID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID da entidade inválido"})
		return
	}

	entityType := c.Param("type")

	manualTimeEntry, err := h.trackingUseCase.GetManualTimeEntry(entityID, entityType, userID, user.CompanyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Manual time entry", "manualTimeEntry": manualTimeEntry})
}

func (h *TrackingHandler) GetAllEntitySessionByUser(c *gin.Context) {
	user, errResp := h.permissionService.GetUser(c)
	if errResp != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": errResp.Error()})
		return
	}

	entityType := c.Param("type")
	if entityType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tipo da entidade é obrigatório"})
		return
	}

	userIdStr := c.Query("userId")
	startDateStr := c.Query("startDate")
	endDateStr := c.Query("endDate")

	isAdmin, _ := h.permissionService.IsAdmin(user.Roles)

	var userId uint64

	if isAdmin {
		if userIdStr != "" {
			userId, _ = strconv.ParseUint(userIdStr, 10, 64)
		}
	} else {
		userId = user.ID
	}

	var startDate, endDate time.Time

	if startDateStr != "" {
		startDate, _ = time.Parse("2006-01-02", startDateStr)
	}

	if endDateStr != "" {
		endDate, _ = time.Parse("2006-01-02", endDateStr)
	}

	var entitySessions []models.TimeTrackingSession
	var err error

	if isAdmin {
		entitySessions, err = h.trackingUseCase.GetAllEntitySessionByUserAndCompany(entityType, userId, *user.CompanyID, startDate, endDate)
	} else {
		entitySessions, err = h.trackingUseCase.GetAllEntitySessionByUser(entityType, userId, startDate, endDate)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tracking by user", "user": entitySessions})
}
func (h *TrackingHandler) CreateTracking(c *gin.Context) {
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

	// var req dto.CreateTrackingRequest
	// if err := c.ShouldBindJSON(&req); err != nil {
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": "Requisição inválida: " + err.Error()})
	// 	return
	// }

	findLastTracking, _ := h.trackingUseCase.FindLastTracking(user.ID, entityType)

	details := "Entrada"
	if findLastTracking.Details == "Entrada" && findLastTracking.EventTimestamp.Format("2006-01-02") == time.Now().Format("2006-01-02") {
		details = "Saída"
	}

	now := time.Now()
	event := &models.TimeTrackingEvent{
		UserID:         user.ID,
		EventType:      models.EventPonto,
		EventTimestamp: now,
		Details:        details,
	}

	if err := h.trackingUseCase.CreateTracking(entityID, entityType, event); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Tracking criado com sucesso"})
}

func (h *TrackingHandler) CreateManualTimeEntry(c *gin.Context) {
	user, errResp := h.permissionService.GetUser(c)
	if errResp != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": errResp.Error()})
		return
	}

	var req dto.CreateManualTimeEntryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Requisição inválida: " + err.Error()})
		return
	}

	now := time.Now()
	event := &models.TimeTrackingEvent{
		UserID:         user.ID,
		EventType:      models.EventManual,
		EventTimestamp: now,
		Details:        req.Description,
	}

	workDate, _ := time.Parse("2006-01-02", req.WorkDate)
	manual := &models.ManualTimeEntry{
		UserID:          user.ID,
		WorkDate:        workDate,
		DurationMinutes: req.Duration,
		EntityType:      req.EntityType,
		Description:     req.Description,
		EntityID:        req.EntityID,
	}

	if err := h.trackingUseCase.CreateManualTimeEntry(event, manual); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Entrada manual criada com sucesso"})
}

func (h *TrackingHandler) GetAllEntityByUser(c *gin.Context) {
	user, errResp := h.permissionService.GetUser(c)
	if errResp != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": errResp.Error()})
		return
	}

	isUser, _ := h.permissionService.IsUser(user.Roles)
	isAdmin, _ := h.permissionService.IsAdmin(user.Roles)

	var startDate, endDate time.Time
	var userID uint64

	startDateStr := c.Query("startDate")
	endDateStr := c.Query("endDate")
	userIdStr := c.Query("userId")

	if userIdStr != "" {
		userID, _ = strconv.ParseUint(userIdStr, 10, 64)
	}

	if startDateStr != "" {
		startDate, _ = time.Parse("2006-01-02", startDateStr)
	} else {
		now := time.Now()
		startDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	}

	if isUser {
		userID = user.ID
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if endDateStr != "" {
		parsedEndDate, _ := time.Parse("2006-01-02", endDateStr)
		if parsedEndDate.After(today) {
			endDate = today
		} else {
			endDate = parsedEndDate
		}
	} else {
		endDate = today
	}

	entityType := c.Param("type")
	if entityType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Tipo da entidade é obrigatório"})
		return
	}

	var entities []models.ManualTimeEntry
	if isAdmin {
		var userIDPtr *uint64
		if userID != 0 {
			userIDPtr = &userID
		}
		entities, _ = h.trackingUseCase.GetAllEntityByUserAndCompany(entityType, userIDPtr, *user.CompanyID, startDate, endDate)
	} else {
		entities, _ = h.trackingUseCase.GetAllEntityByUser(nil, entityType, &userID, startDate, endDate)
	}

	log.Println("entityType, userID, startDate, endDate", entityType, userID, startDate, endDate)
	dailyGroups := make(map[string][]models.ManualTimeEntry)

	currentDate := endDate
	for currentDate.After(startDate) || currentDate.Equal(startDate) {
		dateStr := currentDate.Format("2006-01-02")
		dailyGroups[dateStr] = []models.ManualTimeEntry{}
		currentDate = currentDate.AddDate(0, 0, -1)
	}

	for _, event := range entities {
		date := event.WorkDate.Format("2006-01-02")
		dailyGroups[date] = append(dailyGroups[date], event)
	}

	type DailyGroup struct {
		Date   string                   `json:"date"`
		Events []models.ManualTimeEntry `json:"events"`
	}

	var dates []string
	for date := range dailyGroups {
		dates = append(dates, date)
	}

	sort.Slice(dates, func(i, j int) bool {
		dateI, _ := time.Parse("2006-01-02", dates[i])
		dateJ, _ := time.Parse("2006-01-02", dates[j])
		return dateI.After(dateJ)
	})

	var orderedGroups []DailyGroup
	for _, date := range dates {
		orderedGroups = append(orderedGroups, DailyGroup{
			Date:   date,
			Events: dailyGroups[date],
		})
	}

	c.JSON(http.StatusOK, orderedGroups)
}

func (h *TrackingHandler) GetTrackingEntityByUser(c *gin.Context) {
	user, errResp := h.permissionService.GetUser(c)
	if errResp != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": errResp.Error()})
		return
	}

	isAdmin, _ := h.permissionService.IsAdmin(user.Roles)
	isSuperAdmin, _ := h.permissionService.IsSuperAdmin(user.Roles)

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

	users, err := h.trackingUseCase.GetTrackingEntityByUser(&entityID, entityType, &userId)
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

	isAdmin, _ := h.permissionService.IsAdmin(user.Roles)
	isSuperAdmin, _ := h.permissionService.IsSuperAdmin(user.Roles)
	isUser, _ := h.permissionService.IsUser(user.Roles)

	if req.UserID != nil {
		if !isAdmin && !isSuperAdmin && user.ID != *req.UserID {
			c.JSON(http.StatusForbidden, gin.H{"error": "você não tem permissão para iniciar tracking para outro usuário"})
			return
		}
	}

	currentSession, err := h.trackingUseCase.FindActiveSession(nil, entityType, user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if isUser && currentSession != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "você já tem um tracking ativo"})
		return
	}

	if !isAdmin {
		req.UserID = &user.ID
	}

	now := time.Now()
	session := &models.TimeTrackingSession{
		EntityID:   &entityID,
		EntityType: &entityType,
		UserID:     *req.UserID,
		StartTime:  now,
		Status:     models.StatusActive,
	}

	event := &models.TimeTrackingEvent{
		UserID:         *req.UserID,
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

	if req.UserID != nil {
		if !isAdmin && !isSuperAdmin && user.ID != *req.UserID {
			c.JSON(http.StatusForbidden, gin.H{"error": "você não tem permissão para finalizar tracking de outro usuário"})
			return
		}
	}

	if !isAdmin {
		req.UserID = &user.ID
	}

	activeSession, err := h.trackingUseCase.FindActiveSession(&entityID, entityType, *req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if activeSession == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "não existe uma sessão ativa para este usuário nesta entidade"})
		return
	}

	now := time.Now()
	activeSession.Status = models.StatusCompleted
	activeSession.EndTime = &now

	duration := now.Sub(activeSession.StartTime)

	entityType = strings.ToLower(entityType)
	manualEntry := &models.ManualTimeEntry{
		UserID:          *req.UserID,
		EntityID:        activeSession.EntityID,
		EntityType:      &entityType,
		WorkDate:        now,
		SessionID:       &activeSession.ID,
		DurationMinutes: int(duration.Minutes()),
	}

	event := &models.TimeTrackingEvent{
		UserID:         user.ID,
		EventType:      models.EventManual,
		EventTimestamp: now,
		Details:        req.Notes,
	}

	if err := h.trackingUseCase.EndTracking(entityID, entityType, activeSession, event, isAdmin); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := h.trackingUseCase.CreateManualTimeEntry(event, manualEntry); err != nil {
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
	isSuperAdmin, err := h.permissionService.IsSuperAdmin(user.Roles)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var sessions []models.TimeTrackingSession
	filterUserID := c.Query("userId")
	var timeEntries []models.ManualTimeEntry

	if isAdmin || isSuperAdmin {
		if filterUserID != "" {
			filterID, err := strconv.ParseUint(filterUserID, 10, 64)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "ID do usuário para filtro inválido"})
				return
			}
			sessions, err = h.trackingUseCase.GetTrackingHistoryByUser(entityID, entityType, filterID)
			timeEntries, _ = h.trackingUseCase.GetManualTimeEntry(entityID, entityType, &user.ID, user.CompanyID)

		} else {
			sessions, err = h.trackingUseCase.GetTrackingHistory(entityID, entityType)
			timeEntries, _ = h.trackingUseCase.GetManualTimeEntry(entityID, entityType, nil, user.CompanyID)
		}
	} else {
		sessions, err = h.trackingUseCase.GetTrackingHistoryByUser(entityID, entityType, user.ID)
		timeEntries, err = h.trackingUseCase.GetManualTimeEntry(entityID, entityType, &user.ID, nil)
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := gin.H{
		"sessions":    sessions,
		"timeEntries": timeEntries,
	}

	c.JSON(http.StatusOK, response)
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
		sessions, err2 = h.trackingUseCase.GetAllUsersTrackingHistory(entityID, entityType, user.CompanyID, startDate, endDate)
	} else {
		sessions, err2 = h.trackingUseCase.GetAllTrackingHistory(targetUserID, startDate, endDate)
	}

	if err2 != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err2.Error()})
		return
	}

	c.JSON(http.StatusOK, sessions)
}
