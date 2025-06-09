package usecases

import (
	"errors"
	"time"

	permissions "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/permissions"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/domain/repository"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/shared/models"
)

type TrackingUseCase interface {
	CreateTracking(entityID uint64, entityType string, event *models.TimeTrackingEvent) error
	GetTracking(entityType string, companyID *uint64, userID *uint64, startDate, endDate time.Time) ([]models.TimeTrackingEvent, error)
	GetManualTimeEntry(entityID uint64, entityType string, userID *uint64, companyID *uint64) ([]models.ManualTimeEntry, error)
	CreateManualTimeEntry(event *models.TimeTrackingEvent, manual *models.ManualTimeEntry) error
	ValidateUser(userID uint64) error
	StartTracking(session *models.TimeTrackingSession, event *models.TimeTrackingEvent, isAdmin bool) error
	EndTracking(entityID uint64, entityType string, session *models.TimeTrackingSession, event *models.TimeTrackingEvent, isAdmin bool) error
	GetTrackingHistory(entityID uint64, entityType string) ([]models.TimeTrackingSession, error)
	GetAllTrackingHistory(userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error)
	GetAllUsersTrackingHistory(entityID uint64, entityType string, companyID *uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error)
	GetTrackingHistoryByUser(entityID uint64, entityType string, userID uint64) ([]models.TimeTrackingSession, error)
	GetTrackingEntityByUser(entityID *uint64, entityType string, userID *uint64) ([]models.ManualTimeEntry, error)
	FindActiveSession(entityID *uint64, entityType string, userID uint64) (*models.TimeTrackingSession, error)
	FindActiveSessionByEntity(entityID uint64, entityType string, userID uint64) (*models.TimeTrackingSession, error)
	GetAllEntityByUser(entityID *uint64, entityType string, userID *uint64, startDate, endDate time.Time) ([]models.ManualTimeEntry, error)
	GetAllEntityByUserAndCompany(entityType string, userID *uint64, companyID uint64, startDate, endDate time.Time) ([]models.ManualTimeEntry, error)
	FindLastTracking(userID uint64, entityType string) (*models.TimeTrackingEvent, error)
	GetAllEntitySessionByUser(entityType string, userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error)
	GetAllEntitySessionByUserAndCompany(entityType string, userID uint64, companyID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error)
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

func (uc *trackingUseCase) GetTracking(entityType string, companyID *uint64, userID *uint64, startDate, endDate time.Time) ([]models.TimeTrackingEvent, error) {
	return uc.trackingRepo.GetTracking(entityType, companyID, userID, startDate, endDate)
}
func (uc *trackingUseCase) GetManualTimeEntry(entityID uint64, entityType string, userID *uint64, companyID *uint64) ([]models.ManualTimeEntry, error) {
	return uc.trackingRepo.GetManualTimeEntry(entityID, entityType, userID, companyID)
}

func (uc *trackingUseCase) GetAllEntitySessionByUserAndCompany(entityType string, userID uint64, companyID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error) {
	return uc.trackingRepo.GetAllEntitySessionByUserAndCompany(entityType, userID, companyID, startDate, endDate)
}

func (uc *trackingUseCase) GetAllEntitySessionByUser(entityType string, userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error) {
	return uc.trackingRepo.GetAllEntitySessionByUser(entityType, userID, startDate, endDate)
}

func (uc *trackingUseCase) FindLastTracking(userID uint64, entityType string) (*models.TimeTrackingEvent, error) {
	return uc.trackingRepo.FindLastTracking(userID, entityType)
}

func (uc *trackingUseCase) CreateTracking(entityID uint64, entityType string, event *models.TimeTrackingEvent) error {
	return uc.trackingRepo.CreateTracking(entityID, entityType, event)
}

func (uc *trackingUseCase) CreateManualTimeEntry(event *models.TimeTrackingEvent, manual *models.ManualTimeEntry) error {
	return uc.trackingRepo.CreateManualTimeEntry(event, manual)
}

func (uc *trackingUseCase) GetAllEntityByUserAndCompany(entityType string, userID *uint64, companyID uint64, startDate, endDate time.Time) ([]models.ManualTimeEntry, error) {
	return uc.trackingRepo.GetAllEntityByUserAndCompany(entityType, userID, companyID, startDate, endDate)
}

func (uc *trackingUseCase) GetAllEntityByUser(entityID *uint64, entityType string, userID *uint64, startDate, endDate time.Time) ([]models.ManualTimeEntry, error) {
	return uc.trackingRepo.GetAllEntityByUser(entityID, entityType, userID, startDate, endDate)
}

func (uc *trackingUseCase) FindActiveSessionByEntity(entityID uint64, entityType string, userID uint64) (*models.TimeTrackingSession, error) {
	return uc.trackingRepo.FindActiveSession(&entityID, entityType, userID)
}

func (uc *trackingUseCase) FindActiveSession(entityID *uint64, entityType string, userID uint64) (*models.TimeTrackingSession, error) {
	return uc.trackingRepo.FindActiveSession(nil, entityType, userID)
}

func (uc *trackingUseCase) GetTrackingEntityByUser(entityID *uint64, entityType string, userID *uint64) ([]models.ManualTimeEntry, error) {
	return uc.trackingRepo.GetAllEntityByUser(entityID, entityType, userID, time.Time{}, time.Now())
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
	activeSessions, err := uc.trackingRepo.ListUserSessions(*session.EntityID, *session.EntityType, session.UserID, time.Time{}, time.Now())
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

	event.SessionID = &session.ID
	return uc.trackingRepo.CreateTimeTracking(event)
}

func (uc *trackingUseCase) EndTracking(entityID uint64, entityType string, session *models.TimeTrackingSession, event *models.TimeTrackingEvent, isAdmin bool) error {
	if err := uc.trackingRepo.UpdateTimeTrackingSession(session); err != nil {
		return err
	}

	return uc.trackingRepo.CreateTimeTracking(event)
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
