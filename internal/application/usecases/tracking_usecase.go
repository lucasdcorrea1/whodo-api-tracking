package usecases

import (
	"errors"
	"time"

	permissions "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/permissions"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/domain/models"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/domain/repository"
)

type TrackingUseCase interface {
	ValidateUser(userID uint64) error
	StartTracking(session *models.TimeTrackingSession, event *models.TimeTrackingEvent, isAdmin bool) error
	EndTracking(entityID uint64, entityType string, event *models.TimeTrackingEvent, isAdmin bool) error
	GetTrackingHistory(entityID uint64, entityType string) ([]models.TimeTrackingSession, error)
	GetAllTrackingHistory(userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error)
	GetAllUsersTrackingHistory(entityID uint64, entityType string, companyID *uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error)
	GetTrackingHistoryByUser(entityID uint64, entityType string, userID uint64) ([]models.TimeTrackingSession, error)
	GetTrackingEntityByUser(entityID uint64, entityType string, userID uint64) ([]models.TimeTrackingSession, error)
}

type trackingUseCase struct {
	trackingRepo      repository.TrackingRepository
	permissionService *permissions.PermissionService
}

func NewTrackingUseCase(trackingRepo repository.TrackingRepository, permissionService *permissions.PermissionService) TrackingUseCase {
	return &trackingUseCase{
		trackingRepo:      trackingRepo,
		permissionService: permissionService,
	}
}

func (uc *trackingUseCase) GetTrackingEntityByUser(entityID uint64, entityType string, userID uint64) ([]models.TimeTrackingSession, error) {
	return uc.trackingRepo.ListUserSessions(entityID, entityType, userID, time.Time{}, time.Now())
}

func (uc *trackingUseCase) ValidateUser(userID uint64) error {
	// user, err := uc.permissionService.GetUser(userID)
	// if err != nil {
	// 	return err
	// }
	// if user == nil {
	// 	return errors.New("usuário não encontrado")
	// }
	return nil
}

func (uc *trackingUseCase) StartTracking(session *models.TimeTrackingSession, event *models.TimeTrackingEvent, isAdmin bool) error {
	activeSessions, err := uc.trackingRepo.ListUserSessions(0, session.EntityType, session.UserID, time.Time{}, time.Now())
	if err != nil {
		return err
	}

	for _, s := range activeSessions {
		if s.Status == models.StatusActive {
			return errors.New("já existe uma sessão ativa para este usuário neste tipo de entidade")
		}
	}

	if err := uc.trackingRepo.CreateTimeTrackingSession(session); err != nil {
		return err
	}

	event.SessionID = session.ID
	return uc.trackingRepo.CreateTimeTrackingEvent(event)
}

func (uc *trackingUseCase) EndTracking(entityID uint64, entityType string, event *models.TimeTrackingEvent, isAdmin bool) error {
	activeSession, err := uc.trackingRepo.FindActiveSession(entityID, entityType, event.UserID)
	if err != nil {
		return err
	}
	if activeSession == nil {
		return errors.New("não existe uma sessão ativa para este usuário nesta entidade")
	}

	activeSession.Status = models.StatusCompleted
	now := event.EventTimestamp
	activeSession.EndTime = &now

	duration := now.Sub(activeSession.StartTime)
	activeSession.TotalTimeMinutes = duration.Minutes()

	if err := uc.trackingRepo.UpdateTimeTrackingSession(activeSession); err != nil {
		return err
	}

	event.SessionID = activeSession.ID
	return uc.trackingRepo.CreateTimeTrackingEvent(event)
}

func (uc *trackingUseCase) GetTrackingHistory(entityID uint64, entityType string) ([]models.TimeTrackingSession, error) {
	return uc.trackingRepo.ListUserSessions(entityID, entityType, 0, time.Time{}, time.Now())
}

func (uc *trackingUseCase) GetAllTrackingHistory(userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error) {
	if err := uc.ValidateUser(userID); err != nil {
		return nil, err
	}

	if startDate.IsZero() && endDate.IsZero() {
		return uc.trackingRepo.GetAllTrackingHistory(userID, time.Time{}, time.Time{})
	}

	if startDate.IsZero() {
		startDate = time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	if endDate.IsZero() {
		endDate = time.Now()
	}

	return uc.trackingRepo.GetAllTrackingHistory(userID, startDate, endDate)
}

func (uc *trackingUseCase) GetAllUsersTrackingHistory(entityID uint64, entityType string, companyID *uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error) {
	if startDate.IsZero() && endDate.IsZero() {
		return uc.trackingRepo.GetAllUsersTrackingHistory(entityID, entityType, companyID, time.Time{}, time.Time{})
	}

	if startDate.IsZero() {
		startDate = time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	if endDate.IsZero() {
		endDate = time.Now()
	}

	return uc.trackingRepo.GetAllUsersTrackingHistory(entityID, entityType, companyID, startDate, endDate)
}

func (uc *trackingUseCase) GetTrackingHistoryByUser(entityID uint64, entityType string, userID uint64) ([]models.TimeTrackingSession, error) {
	return uc.trackingRepo.ListUserSessions(entityID, entityType, userID, time.Time{}, time.Now())
}
