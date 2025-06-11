package repositories

import (
	"time"

	databaseHandler "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/database"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/internal/domain/repository"
	"gitlab.com/whodo-projects/saas/whodo-api-tracking/shared/models"

	"gorm.io/gorm"
)

type trackingRepository struct {
	db *gorm.DB
}

func NewTrackingRepository() repository.TrackingRepository {
	return &trackingRepository{
		db: databaseHandler.GetDB(),
	}
}

func (r *trackingRepository) GetManualTimeEntry(entityID uint64, entityType string, userID *uint64, companyID *uint64) ([]models.ManualTimeEntry, error) {
	var manualTimeEntry []models.ManualTimeEntry

	query := r.db.Where("entity_id = ? AND entity_type = ?", entityID, entityType)

	if userID != nil {
		query = query.Where("user_id = ?", userID)
	}

	if companyID != nil {
		query = query.Joins("INNER JOIN users ON manual_time_entries.user_id = users.id AND users.company_id = ?", companyID)
	}

	query = query.Preload("User")

	err := query.Find(&manualTimeEntry).Error
	return manualTimeEntry, err

}

func (r *trackingRepository) GetTracking(entityType string, companyID *uint64, userID *uint64, startDate, endDate time.Time) ([]models.TimeTrackingEvent, error) {
	var tracking []models.TimeTrackingEvent
	query := r.db.Where("event_type = ?", entityType)
	if companyID != nil {
		query = query.Joins("INNER JOIN users ON time_tracking_events.user_id = users.id AND users.company_id = ?", companyID)
	}
	if userID != nil {
		query = query.Where("user_id = ?", userID)
	}
	if !startDate.IsZero() {
		query = query.Where("DATE(event_timestamp) >= DATE(?)", startDate)
	}
	if !endDate.IsZero() {
		query = query.Where("DATE(event_timestamp) <= DATE(?)", endDate)
	}
	err := query.Find(&tracking).Error
	return tracking, err
}

func (r *trackingRepository) CreateTimeTrackingSession(session *models.TimeTrackingSession) error {
	return r.db.Create(session).Error
}

func (r *trackingRepository) UpdateTimeTrackingSession(session *models.TimeTrackingSession) error {
	return r.db.Save(session).Error
}

func (r *trackingRepository) FindActiveSession(entityID *uint64, entityType string, userID uint64) (*models.TimeTrackingSession, error) {
	var session models.TimeTrackingSession
	query := r.db.Where("entity_type = ? AND user_id = ? AND status = ?",
		entityType, userID, models.StatusActive)
	if entityID != nil {
		query = query.Where("entity_id = ?", entityID)
	}
	err := query.First(&session).Error

	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	return &session, err
}

func (r *trackingRepository) ListUserSessions(entityID uint64, entityType string, userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error) {
	var sessions []models.TimeTrackingSession
	query := r.db.Model(&models.TimeTrackingSession{}).
		Where("time_tracking_sessions.entity_id = ? AND time_tracking_sessions.entity_type = ?", entityID, entityType)

	if userID > 0 {
		query = query.Where("time_tracking_sessions.user_id = ?", userID)
	}
	if !startDate.IsZero() {
		query = query.Where("time_tracking_sessions.start_time >= ?", startDate)
	}
	if !endDate.IsZero() {
		query = query.Where("time_tracking_sessions.start_time <= ?", endDate)
	}

	query = query.Joins("LEFT JOIN manual_time_entries ON time_tracking_sessions.id = manual_time_entries.entity_id")
	query = query.Joins("LEFT JOIN users ON time_tracking_sessions.user_id = users.id")
	query = query.Select("time_tracking_sessions.*, manual_time_entries.*")

	err := query.Order("time_tracking_sessions.start_time desc").Find(&sessions).Error

	return sessions, err
}

func (r *trackingRepository) CreateTimeTracking(event *models.TimeTrackingEvent) error {
	return r.db.Create(event).Error
}

func (r *trackingRepository) ListSessionEvents(sessionID uint64) ([]models.TimeTrackingEvent, error) {
	var events []models.TimeTrackingEvent
	err := r.db.Where("session_id = ?", sessionID).Order("event_timestamp").Find(&events).Error
	return events, err
}

// func (r *trackingRepository) UpdateDailySummary(summary *models.TimeTrackingDailySummary) error {
// 	return r.db.Save(summary).Error
// }

// func (r *trackingRepository) GetDailySummary(entityID uint64, entityType string, userID uint64, date time.Time) (*models.TimeTrackingDailySummary, error) {
// 	var summary models.TimeTrackingDailySummary
// 	err := r.db.Where("entity_id = ? AND entity_type = ? AND user_id = ? AND work_date = ?",
// 		entityID, entityType, userID, date).First(&summary).Error
// 	if err == gorm.ErrRecordNotFound {
// 		return nil, nil
// 	}
// 	return &summary, err
// }

func (r *trackingRepository) GetAllTrackingHistory(userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error) {
	var sessions []models.TimeTrackingSession
	query := r.db.Model(&models.TimeTrackingSession{}).
		Where("time_tracking_sessions.user_id = ?", userID)

	if !startDate.IsZero() {
		query = query.Where("time_tracking_sessions.start_time >= ?", startDate)
	}
	if !endDate.IsZero() {
		query = query.Where("time_tracking_sessions.start_time <= ?", endDate)
	}

	// Use Joins em vez de Preload para obter dados do usuário
	query = query.Joins("LEFT JOIN users ON time_tracking_sessions.user_id = users.id")
	query = query.Select("time_tracking_sessions.*")

	err := query.Order("time_tracking_sessions.start_time desc").Find(&sessions).Error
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

func (r *trackingRepository) GetAllEntityByUser(entityID *uint64, entityType string, userID *uint64, startDate, endDate time.Time) ([]models.ManualTimeEntry, error) {
	var sessions []models.ManualTimeEntry

	var query *gorm.DB

	query = r.db.Where("entity_type = ?", entityType)
	if entityID != nil {
		query = query.Where("entity_id = ?", entityID)
	}
	if userID != nil {
		query = query.Where("user_id = ?", userID)
	}

	if !startDate.IsZero() {
		query = query.Where("DATE(work_date) >= DATE(?)", startDate)
	}
	if !endDate.IsZero() {
		endDate = time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 999999999, endDate.Location())
		query = query.Where("DATE(work_date) <= DATE(?)", endDate)
	}
	err := query.Order("work_date asc").Find(&sessions).Error
	return sessions, err
}

func (r *trackingRepository) GetAllEntityByUserAndCompany(entityType string, userID *uint64, companyID uint64, startDate, endDate time.Time) ([]models.ManualTimeEntry, error) {
	var sessions []models.ManualTimeEntry
	query := r.db.Model(&models.ManualTimeEntry{}).
		Where("entity_type = ?", entityType)

	query = query.Joins("INNER JOIN users ON manual_time_entries.user_id = users.id AND users.company_id = ?", companyID)

	if userID != nil {
		query = query.Where("user_id = ?", userID)
	}
	if !startDate.IsZero() {
		query = query.Where("DATE(work_date) >= DATE(?)", startDate)
	}
	if !endDate.IsZero() {
		query = query.Where("DATE(work_date) <= DATE(?)", endDate)
	}
	err := query.Order("work_date asc").Preload("User").Find(&sessions).Error
	return sessions, err
}

func (r *trackingRepository) CreateManualTimeEntry(event *models.TimeTrackingEvent, manual *models.ManualTimeEntry) error {
	return r.db.Create(manual).Error
}

func (r *trackingRepository) CreateTracking(entityID uint64, entityType string, event *models.TimeTrackingEvent) error {
	return r.db.Create(event).Error
}

func (r *trackingRepository) FindLastTracking(userID uint64, entityType string) (*models.TimeTrackingEvent, error) {
	var event models.TimeTrackingEvent
	err := r.db.Where("user_id = ? AND event_type = ?", userID, entityType).Order("event_timestamp desc").First(&event).Error
	return &event, err
}

func (r *trackingRepository) GetAllEntitySessionByUser(entityType string, userID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error) {
	var sessions []models.TimeTrackingSession
	query := r.db.Model(&models.TimeTrackingSession{}).
		Preload("User").
		Where("entity_type = ? AND user_id = ?", entityType, userID)

	if !startDate.IsZero() {
		query = query.Where("DATE(start_time) >= DATE(?)", startDate)
	}

	if !endDate.IsZero() {
		endDate = time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 999999999, endDate.Location())
		query = query.Where("DATE(start_time) <= DATE(?)", endDate)
	}

	err := query.Find(&sessions).Error
	return sessions, err
}

func (r *trackingRepository) GetAllEntitySessionByUserAndCompany(entityType string, userID uint64, companyID uint64, startDate, endDate time.Time) ([]models.TimeTrackingSession, error) {
	var sessions []models.TimeTrackingSession
	query := r.db.Model(&models.TimeTrackingSession{}).
		Joins("LEFT JOIN users ON time_tracking_sessions.user_id = users.id").
		Where("entity_type = ? AND users.company_id = ?", entityType, companyID).
		Preload("User")

	if userID > 0 {
		query = query.Where("time_tracking_sessions.user_id = ?", userID)
	}

	if !startDate.IsZero() {
		query = query.Where("DATE(start_time) >= DATE(?)", startDate)
	}

	if !endDate.IsZero() {
		endDate = time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 999999999, endDate.Location())
		query = query.Where("DATE(start_time) <= DATE(?)", endDate)
	}

	err := query.Find(&sessions).Error
	return sessions, err
}
