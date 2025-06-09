package repository

import (
	"time"

	"gitlab.com/whodo-projects/saas/whodo-api-tracking/shared/models"
)

type TrackingRepository interface {
	CreateTimeTrackingSession(session *models.TimeTrackingSession) error
	GetTracking(entityType string, companyID *uint64, userID *uint64, startDate, endDate time.Time) ([]models.TimeTrackingEvent, error)
	GetManualTimeEntry(entityID uint64, entityType string, userID *uint64, companyID *uint64) ([]models.ManualTimeEntry, error)
	UpdateTimeTrackingSession(session *models.TimeTrackingSession) error
	FindActiveSession(entityID *uint64, entityType string, userID uint64) (*models.TimeTrackingSession, error)
	ListUserSessions(entityID uint64, entityType string, userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error)
	CreateManualTimeEntry(event *models.TimeTrackingEvent, manual *models.ManualTimeEntry) error
	CreateTimeTracking(event *models.TimeTrackingEvent) error
	ListSessionEvents(sessionID uint64) ([]models.TimeTrackingEvent, error)
	FindLastTracking(userID uint64, entityType string) (*models.TimeTrackingEvent, error)
	CreateTracking(entityID uint64, entityType string, event *models.TimeTrackingEvent) error
	// UpdateDailySummary(summary *models.TimeTrackingDailySummary) error
	// GetDailySummary(entityID uint64, entityType string, userID uint64, date time.Time) (*models.TimeTrackingDailySummary, error)
	// GetUserWorkStats(entityID uint64, entityType string, userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingDailySummary, error)
	GetAllTrackingHistory(userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error)
	GetAllUsersTrackingHistory(entityID uint64, entityType string, companyID *uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error)
	GetAllEntityByUser(entityID *uint64, entityType string, userID *uint64, startDate, endDate time.Time) ([]models.ManualTimeEntry, error)
	GetAllEntityByUserAndCompany(entityType string, userID *uint64, companyID uint64, startDate, endDate time.Time) ([]models.ManualTimeEntry, error)
	GetAllEntitySessionByUser(entityType string, userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error)
	GetAllEntitySessionByUserAndCompany(entityType string, userID uint64, companyID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error)
}
