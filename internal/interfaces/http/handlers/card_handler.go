package handlers

// import (
// 	"encoding/json"
// 	"log"
// 	"net/http"
// 	"strconv"
// 	"time"

// 	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/application/usecases"
// 	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/domain/models"
// 	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/domain/services"
// 	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/infra/services/websocketservice"
// 	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/interfaces/http/dto"
// 	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/interfaces/http/handlers/websocket/hub"
// 	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/utils"

// 	"github.com/gin-gonic/gin"
// )

// type CardHandler struct {
// 	cardUseCase   usecases.CardUseCase
// 	hub           *hub.Hub
// 	permissionSvc services.PermissionService
// }

// func NewCardHandler(cardUseCase usecases.CardUseCase, h *hub.Hub, permissionSvc services.PermissionService) *CardHandler {
// 	return &CardHandler{
// 		cardUseCase:   cardUseCase,
// 		hub:           h,
// 		permissionSvc: permissionSvc,
// 	}
// }

// // @Summary Cria um novo card
// // @Description Cria um novo card no sistema
// // @Tags Card
// // @Accept json
// // @Produce json
// // @Param card body dto.CreateCardDTO true "Dados do card para criação"
// // @Success 201 {object} models.Card
// // @Failure 400 {object} map[string]string
// // @Router /api/v1/cards [post]
// func (h *CardHandler) CreateCard(c *gin.Context) {
// 	var req dto.CreateCardDTO
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Requisição inválida: " + err.Error()})
// 		return
// 	}

// 	parseTime := func(value *string) *time.Time {
// 		if value == nil || *value == "" {
// 			return nil
// 		}
// 		t, err := time.Parse(time.RFC3339, *value)
// 		if err != nil {
// 			log.Println("Erro ao converter data:", err)
// 			return nil
// 		}
// 		return &t
// 	}

// 	card := &models.Card{
// 		Title:             req.Title,
// 		CustomData:        req.CustomData,
// 		Comments:          req.Comments,
// 		Status:            req.Status,
// 		Priority:          req.Priority,
// 		EstimatedDelivery: parseTime(req.EstimatedDelivery),
// 		DevelopmentHours:  req.DevelopmentHours,
// 		CompanyID:         req.CompanyID,
// 		IsRecurring:       req.IsRecurring,
// 		RecurrenceType:    req.RecurrenceType,
// 		SyncRecurrence:    req.SyncRecurrence,
// 		RecurrenceID:      req.RecurrenceID,
// 		TrackingStartedAt: parseTime(req.TrackingStartedAt),
// 		TotalTrackedTime:  req.TotalTrackedTime,
// 		ToggleCount:       req.ToggleCount,
// 		StartDate:         parseTime(req.StartDate),
// 		EndDate:           parseTime(req.EndDate),
// 		TaskID:            req.TaskID,
// 		Scheduled:         req.Scheduled,
// 		ImageURL:          *req.ImageURL,
// 	}

// 	if err := h.cardUseCase.CreateCard(card); err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao criar card: " + err.Error()})
// 		return
// 	}

// 	wsService := websocketservice.NewWebSocketService(h.hub)
// 	cardData, err := json.Marshal(card)
// 	if err == nil {
// 		if card.AssignedUser != nil {
// 			wsService.Publish("user", "calendar", card.AssignedUser.ID, cardData)
// 		}
// 		wsService.Publish("admin", "calendar", 0, cardData)
// 	}

// 	c.JSON(http.StatusCreated, card)
// }

// // @Summary Atualiza um card
// // @Description Atualiza os dados de um card existente
// // @Tags Card
// // @Accept json
// // @Produce json
// // @Param id path int true "ID do card"
// // @Param card body dto.UpdateCardDTO true "Dados atualizados do card"
// // @Success 200 {object} models.Card
// // @Failure 400 {object} map[string]string
// // @Failure 404 {object} map[string]string
// // @Router /api/v1/cards/{id} [put]
// func (h *CardHandler) UpdateCard(c *gin.Context) {
// 	idParam := c.Param("id")
// 	id, err := strconv.ParseUint(idParam, 10, 64)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
// 		return
// 	}

// 	var req dto.UpdateCardDTO
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "Requisição inválida: " + err.Error()})
// 		return
// 	}

// 	card, err := h.cardUseCase.FindCardByID(id)
// 	if err != nil {
// 		c.JSON(http.StatusNotFound, gin.H{"error": "Card não encontrado"})
// 		return
// 	}

// 	if req.Title != nil {
// 		card.Title = *req.Title
// 	}
// 	if req.CustomData != nil {
// 		card.CustomData = *req.CustomData
// 	}
// 	if req.Comments != nil {
// 		card.Comments = *req.Comments
// 	}
// 	if req.Status != nil {
// 		card.Status = *req.Status
// 	}
// 	if req.Priority != nil {
// 		card.Priority = *req.Priority
// 	}
// 	if req.EstimatedDelivery != nil {
// 		card.EstimatedDelivery = parseTime(req.EstimatedDelivery)
// 	}
// 	if req.DevelopmentHours != nil {
// 		card.DevelopmentHours = *req.DevelopmentHours
// 	}
// 	if req.CompanyID != nil {
// 		card.CompanyID = req.CompanyID
// 	}
// 	if req.IsRecurring != nil {
// 		card.IsRecurring = *req.IsRecurring
// 	}
// 	if req.RecurrenceType != nil {
// 		card.RecurrenceType = *req.RecurrenceType
// 	}
// 	if req.SyncRecurrence != nil {
// 		card.SyncRecurrence = *req.SyncRecurrence
// 	}
// 	if req.RecurrenceID != nil {
// 		card.RecurrenceID = *req.RecurrenceID
// 	}
// 	if req.TrackingStartedAt != nil {
// 		card.TrackingStartedAt = parseTime(req.TrackingStartedAt)
// 	}
// 	if req.TotalTrackedTime != nil {
// 		card.TotalTrackedTime = *req.TotalTrackedTime
// 	}
// 	if req.ToggleCount != nil {
// 		card.ToggleCount = *req.ToggleCount
// 	}
// 	if req.StartDate != nil {
// 		card.StartDate = parseTime(req.StartDate)
// 	}
// 	if req.EndDate != nil {
// 		card.EndDate = parseTime(req.EndDate)
// 	}
// 	if req.TaskID != nil {
// 		card.TaskID = *req.TaskID
// 	}
// 	if req.Scheduled != nil {
// 		card.Scheduled = *req.Scheduled
// 	}
// 	if req.ImageURL != nil {
// 		card.ImageURL = *req.ImageURL
// 	}

// 	if err := h.cardUseCase.UpdateCard(card); err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao atualizar card: " + err.Error()})
// 		return
// 	}

// 	wsService := websocketservice.NewWebSocketService(h.hub)
// 	cardData, err := json.Marshal(card)
// 	if err == nil {
// 		if req.AssignedUser != nil && req.AssignedUser.ID != 0 {
// 			wsService.Publish("user", "calendar", req.AssignedUser.ID, cardData)
// 		}
// 		wsService.Publish("admin", "calendar", 0, cardData)
// 	}

// 	c.JSON(http.StatusOK, card)
// }

// // @Summary Remove um card
// // @Description Remove um card existente
// // @Tags Card
// // @Produce json
// // @Param id path int true "ID do card"
// // @Success 204 "Sem conteúdo"
// // @Failure 400 {object} map[string]string
// // @Failure 404 {object} map[string]string
// // @Router /api/v1/cards/{id} [delete]
// func (h *CardHandler) DeleteCard(c *gin.Context) {
// 	idParam := c.Param("id")
// 	id, err := strconv.ParseUint(idParam, 10, 64)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
// 		return
// 	}

// 	if err := h.cardUseCase.DeleteCard(id); err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao remover card: " + err.Error()})
// 		return
// 	}

// 	c.Status(http.StatusNoContent)
// }

// // @Summary Lista os cards
// // @Description Retorna uma lista de cards, opcionalmente filtrada por empresa, usuário e período
// // @Tags Card
// // @Produce json
// // @Param companyId query int false "ID da empresa para filtrar os cards"
// // @Param userId query int false "ID do usuário para filtrar os cards"
// // @Param startDate query string false "Data inicial para filtrar os cards (formato: 2006-01-02)"
// // @Param endDate query string false "Data final para filtrar os cards (formato: 2006-01-02)"
// // @Success 200 {array} models.Card
// // @Failure 400 {object} map[string]string
// // @Failure 500 {object} map[string]string
// // @Router /api/v1/cards [get]
// func (h *CardHandler) ListCards(c *gin.Context) {
// 	claims, err := utils.GetUserClaims(c)
// 	if err != nil {
// 		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
// 		return
// 	}

// 	userID, err := strconv.ParseUint(claims.Sub, 10, 64)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "ID do usuário inválido"})
// 		return
// 	}

// 	isAdmin, err := h.permissionSvc.IsAdmin(userID)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	companyId := c.Query("companyId")
// 	filterUserID := c.Query("userId")
// 	startDateStr := c.Query("startDate")
// 	endDateStr := c.Query("endDate")

// 	var companyIDUint uint64
// 	var targetUserID uint64
// 	var startDate, endDate time.Time
// 	var parseErr error

// 	if companyId != "" {
// 		companyIDUint, err = strconv.ParseUint(companyId, 10, 64)
// 		if err != nil {
// 			c.JSON(http.StatusBadRequest, gin.H{"error": "ID da empresa inválido"})
// 			return
// 		}
// 	}

// 	if filterUserID != "" {
// 		targetUserID, err = strconv.ParseUint(filterUserID, 10, 64)
// 		if err != nil {
// 			c.JSON(http.StatusBadRequest, gin.H{"error": "ID do usuário para filtro inválido"})
// 			return
// 		}

// 		if !isAdmin && targetUserID != userID {
// 			c.JSON(http.StatusForbidden, gin.H{"error": "Você não tem permissão para visualizar cards de outro usuário"})
// 			return
// 		}
// 	} else if !isAdmin {
// 		targetUserID = userID
// 	}

// 	if startDateStr != "" {
// 		startDate, parseErr = time.Parse("2006-01-02", startDateStr)
// 		if parseErr != nil {
// 			c.JSON(http.StatusBadRequest, gin.H{"error": "Data inicial inválida"})
// 			return
// 		}
// 	}

// 	if endDateStr != "" {
// 		endDate, parseErr = time.Parse("2006-01-02", endDateStr)
// 		if parseErr != nil {
// 			c.JSON(http.StatusBadRequest, gin.H{"error": "Data final inválida"})
// 			return
// 		}
// 	}

// 	cards, err := h.cardUseCase.ListCards(companyIDUint, targetUserID, startDate, endDate)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao listar cards: " + err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, cards)
// }

// func parseTime(value *string) *time.Time {
// 	if value == nil || *value == "" {
// 		return nil
// 	}
// 	t, err := time.Parse(time.RFC3339, *value)
// 	if err != nil {
// 		log.Println("Erro ao converter data:", err)
// 		return nil
// 	}
// 	return &t
// }

// // @Summary Adiciona um usuário a um card
// // @Description Adiciona um usuário a um card existente
// // @Tags Card
// // @Accept json
// // @Produce json
// // @Param card body models.CardAssignedUsers true "Dados da atribuição"
// // @Success 200 {object} models.CardAssignedUsers
// // @Failure 400 {object} map[string]string
// // @Router /api/v1/cards/users [post]
// func (h *CardHandler) AddUserToCard(c *gin.Context) {
// 	var cardAssignedUsers models.CardAssignedUsers
// 	if err := c.ShouldBindJSON(&cardAssignedUsers); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
// 		return
// 	}

// 	if err := h.cardUseCase.AddUserToCard(cardAssignedUsers.CardID, cardAssignedUsers.UserID); err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"message": cardAssignedUsers})
// }

// // @Summary Remove um usuário de um card
// // @Description Remove um usuário de um card existente
// // @Tags Card
// // @Produce json
// // @Param id path int true "ID do card"
// // @Param userId path int true "ID do usuário"
// // @Success 200 {object} map[string]string
// // @Failure 400 {object} map[string]string
// // @Router /api/v1/cards/{id}/users/{userId} [delete]
// func (h *CardHandler) RemoveUserFromCard(c *gin.Context) {
// 	cardIDParam := c.Param("id")
// 	cardID, err := strconv.ParseUint(cardIDParam, 10, 64)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "ID do card inválido"})
// 		return
// 	}

// 	userIDParam := c.Param("userId")
// 	userID, err := strconv.ParseUint(userIDParam, 10, 64)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "ID do usuário inválido"})
// 		return
// 	}

// 	if err := h.cardUseCase.RemoveUserFromCard(cardID, userID); err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, gin.H{"message": "Usuário removido do card com sucesso"})
// }

// // @Summary Lista usuários de um card
// // @Description Retorna a lista de usuários associados a um card
// // @Tags Card
// // @Produce json
// // @Param id path int true "ID do card"
// // @Success 200 {array} models.User
// // @Failure 400 {object} map[string]string
// // @Router /api/v1/cards/{id}/users [get]
// func (h *CardHandler) ListUsersByCard(c *gin.Context) {
// 	cardIDParam := c.Param("id")
// 	cardID, err := strconv.ParseUint(cardIDParam, 10, 64)
// 	if err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{"error": "ID do card inválido"})
// 		return
// 	}

// 	users, err := h.cardUseCase.ListUsersByCard(cardID)
// 	if err != nil {
// 		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
// 		return
// 	}

// 	c.JSON(http.StatusOK, users)
// }
