package repository

import (
	"time"

	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/domain/models"
)

type TrackingRepository interface {
	CreateTimeTrackingSession(session *models.TimeTrackingSession) error
	UpdateTimeTrackingSession(session *models.TimeTrackingSession) error
	FindActiveSession(entityID uint64, entityType string, userID uint64) (*models.TimeTrackingSession, error)
	ListUserSessions(entityID uint64, entityType string, userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error)

	CreateTimeTrackingEvent(event *models.TimeTrackingEvent) error
	ListSessionEvents(sessionID uint64) ([]models.TimeTrackingEvent, error)

	UpdateDailySummary(summary *models.TimeTrackingDailySummary) error
	GetDailySummary(entityID uint64, entityType string, userID uint64, date time.Time) (*models.TimeTrackingDailySummary, error)
	GetUserWorkStats(entityID uint64, entityType string, userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingDailySummary, error)
	GetAllTrackingHistory(userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error)
	GetAllUsersTrackingHistory(entityID uint64, entityType string, companyID *uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error)
}
