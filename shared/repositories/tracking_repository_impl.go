package repositories

import (
	"time"

	databaseHandler "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/database"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/shared/models"

	"gorm.io/gorm"
)

type TrackingRepository interface {
	CreateTimeTrackingSession(session *models.TimeTrackingSession) error
	UpdateTimeTrackingSession(session *models.TimeTrackingSession) error
	FindActiveSession(entityID uint64, entityType string, userID uint64) (*models.TimeTrackingSession, error)
}

type trackingRepository struct {
	db *gorm.DB
}

func NewTrackingRepository() TrackingRepository {
	return &trackingRepository{
		db: databaseHandler.GetDB(),
	}
}

func (r *trackingRepository) CreateTimeTrackingSession(session *models.TimeTrackingSession) error {
	return r.db.Create(session).Error
}

func (r *trackingRepository) UpdateTimeTrackingSession(session *models.TimeTrackingSession) error {
	return r.db.Save(session).Error
}

func (r *trackingRepository) FindActiveSession(entityID uint64, entityType string, userID uint64) (*models.TimeTrackingSession, error) {
	var session models.TimeTrackingSession
	err := r.db.Where("entity_id = ? AND entity_type = ? AND user_id = ? AND status = ?",
		entityID, entityType, userID, models.StatusActive).First(&session).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &session, err
}

func (r *trackingRepository) ListUserSessions(entityID uint64, entityType string, userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error) {
	var sessions []models.TimeTrackingSession
	query := r.db.Where("entity_id = ? AND entity_type = ?", entityID, entityType)
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}
	if !startDate.IsZero() {
		query = query.Where("start_time >= ?", startDate)
	}
	if !endDate.IsZero() {
		query = query.Where("start_time <= ?", endDate)
	}
	err := query.Order("start_time desc").Preload("User").Find(&sessions).Error
	return sessions, err
}

func (r *trackingRepository) CreateTimeTrackingEvent(event *models.TimeTrackingEvent) error {
	return r.db.Create(event).Error
}

func (r *trackingRepository) ListSessionEvents(sessionID uint64) ([]models.TimeTrackingEvent, error) {
	var events []models.TimeTrackingEvent
	err := r.db.Where("session_id = ?", sessionID).Order("event_timestamp").Find(&events).Error
	return events, err
}

func (r *trackingRepository) UpdateDailySummary(summary *models.TimeTrackingDailySummary) error {
	return r.db.Save(summary).Error
}

func (r *trackingRepository) GetDailySummary(entityID uint64, entityType string, userID uint64, date time.Time) (*models.TimeTrackingDailySummary, error) {
	var summary models.TimeTrackingDailySummary
	err := r.db.Where("entity_id = ? AND entity_type = ? AND user_id = ? AND work_date = ?",
		entityID, entityType, userID, date).First(&summary).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &summary, err
}

func (r *trackingRepository) GetUserWorkStats(entityID uint64, entityType string, userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingDailySummary, error) {
	var summaries []models.TimeTrackingDailySummary
	query := r.db.Where("entity_id = ? AND entity_type = ? AND user_id = ?", entityID, entityType, userID)
	if !startDate.IsZero() {
		query = query.Where("work_date >= ?", startDate)
	}
	if !endDate.IsZero() {
		query = query.Where("work_date <= ?", endDate)
	}
	err := query.Order("work_date").Find(&summaries).Error
	return summaries, err
}

func (r *trackingRepository) GetAllTrackingHistory(userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error) {
	var sessions []models.TimeTrackingSession
	query := r.db.Where("user_id = ?", userID)
	if !startDate.IsZero() {
		query = query.Where("start_time >= ?", startDate)
	}
	if !endDate.IsZero() {
		query = query.Where("start_time <= ?", endDate)
	}
	err := query.Order("start_time desc").Preload("User").Find(&sessions).Error
	return sessions, err
}

func (r *trackingRepository) GetAllUsersTrackingHistory(entityID uint64, entityType string, companyID *uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error) {
	var sessions []models.TimeTrackingSession
	query := r.db.Model(&models.TimeTrackingSession{}).
		Joins("LEFT JOIN users ON time_tracking_sessions.user_id = users.id").
		Where("time_tracking_sessions.entity_id = ? AND time_tracking_sessions.entity_type = ?", entityID, entityType)

	if companyID != nil {
		query = query.Where("users.company_id = ?", companyID)
	}

	if !startDate.IsZero() {
		query = query.Where("time_tracking_sessions.start_time >= ?", startDate)
	}
	if !endDate.IsZero() {
		query = query.Where("time_tracking_sessions.start_time <= ?", endDate)
	}

	err := query.Order("time_tracking_sessions.start_time desc").Find(&sessions).Error
	return sessions, err
}
