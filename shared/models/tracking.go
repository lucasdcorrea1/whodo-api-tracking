package models

import (
	"time"

	authModels "gitlab.com/whodo-projects/saas/whodo-api-auth/shared/models"
	"gorm.io/gorm"
)

// Tipos de status de tracking de tempo
type TimeTrackingStatus string

const (
	StatusActive    TimeTrackingStatus = "active"
	StatusPaused    TimeTrackingStatus = "paused"
	StatusCompleted TimeTrackingStatus = "completed"
)

// Tipos de evento que podem ocorrer durante uma sessão de tracking
type EventType string

const (
	EventStart  EventType = "start"
	EventPause  EventType = "pause"
	EventResume EventType = "resume"
	EventStop   EventType = "stop"
	EventManual EventType = "manual"
	EventPonto  EventType = "ponto"
)

// Sessão de tracking de tempo
type TimeTrackingSession struct {
	ID              uint64           `json:"id" gorm:"primaryKey;autoIncrement"`
	EntityID        *uint64          `json:"entityId,omitempty" gorm:"column:entity_id;index:idx_tts_entity_user;default:null"`
	EntityType      *string          `json:"entityType,omitempty" gorm:"column:entity_type;index:idx_tts_entity_user;default:null"`
	UserID          uint64           `json:"userId" gorm:"column:user_id;index:idx_tts_entity_user"`
	User            *authModels.User `json:"user" gorm:"foreignKey:UserID;references:ID;migration:false"`
	StartTime       time.Time        `json:"startTime" gorm:"column:start_time"`
	EndTime         *time.Time       `json:"endTime,omitempty" gorm:"column:end_time;default:null"`
	DurationMinutes int              `json:"durationMinutes" gorm:"column:duration_minutes;->;default:0"`
	// TotalTimeMinutes float64            `json:"totalTimeMinutes" gorm:"column:total_time_minutes"`
	Status TimeTrackingStatus `json:"status" gorm:"column:status;index"`
	// Notes     string             `json:"notes,omitempty" gorm:"column:notes"`
	CreatedAt       time.Time        `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt       time.Time        `json:"updatedAt" gorm:"column:updated_at"`
	ManualTimeEntry *ManualTimeEntry `json:"manualTimeEntry,omitempty" gorm:"foreignKey:EntityID;references:ID;migration:false"`
}

// TableName define o nome da tabela no banco de dados
func (TimeTrackingSession) TableName() string {
	return "time_tracking_sessions"
}

// Evento de tracking de tempo
type TimeTrackingEvent struct {
	ID             uint64           `json:"id" gorm:"primaryKey;autoIncrement"`
	SessionID      *uint64          `json:"sessionId,omitempty" gorm:"column:session_id;index;default:null;null"`
	UserID         uint64           `json:"userId" gorm:"column:user_id;index"`
	EventType      EventType        `json:"eventType" gorm:"column:event_type"`
	EventTimestamp time.Time        `json:"eventTimestamp" gorm:"column:event_timestamp;index"`
	Details        string           `json:"details,omitempty" gorm:"column:details"`
	CreatedAt      time.Time        `json:"createdAt" gorm:"column:created_at"`
	User           *authModels.User `json:"user" gorm:"foreignKey:UserID;references:ID;migration:false"`
}

// TableName define o nome da tabela no banco de dados
func (TimeTrackingEvent) TableName() string {
	return "time_tracking_events"
}

// Entrada manual de horas
type ManualTimeEntry struct {
	ID              uint64           `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID          uint64           `json:"user_id" gorm:"index;column:user_id"`
	User            *authModels.User `json:"user" gorm:"foreignKey:UserID;references:ID;migration:false"`
	EntityID        *uint64          `json:"entity_id,omitempty" gorm:"column:entity_id;default:null"`
	EntityType      *string          `json:"entity_type,omitempty" gorm:"column:entity_type;default:null"`
	WorkDate        time.Time        `json:"work_date" gorm:"type:date;column:work_date"`
	DurationMinutes int              `json:"duration_minutes" gorm:"column:duration_minutes"`
	Description     string           `json:"description,omitempty" gorm:"column:description"`
	CreatedAt       time.Time        `json:"created_at" gorm:"column:created_at"`
	UpdatedAt       time.Time        `json:"updated_at" gorm:"column:updated_at"`
	SessionID       *uint64          `json:"session_id" gorm:"column:session_id;default:null"`
}

// TableName define o nome da tabela no banco de dados
func (ManualTimeEntry) TableName() string {
	return "manual_time_entries"
}

// PreloadUser carrega os dados do usuário manualmente
func (s *TimeTrackingSession) PreloadUser(db *gorm.DB) error {
	if s.UserID == 0 {
		return nil
	}

	var user authModels.User
	if err := db.Where("id = ?", s.UserID).First(&user).Error; err != nil {
		return err
	}

	s.User = &user
	return nil
}

// PreloadUser carrega os dados do usuário manualmente
func (m *ManualTimeEntry) PreloadUser(db *gorm.DB) error {
	if m.UserID == 0 {
		return nil
	}

	var user authModels.User
	if err := db.Where("id = ?", m.UserID).First(&user).Error; err != nil {
		return err
	}

	m.User = &user
	return nil
}
