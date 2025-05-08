package models

import (
	"time"

	"gitlab.com/whodo-projects/saas/whodo-api-auth/shared/models"
)

type TimeTrackingStatus string

const (
	StatusActive    TimeTrackingStatus = "active"
	StatusPaused    TimeTrackingStatus = "paused"
	StatusCompleted TimeTrackingStatus = "completed"
)

type EventType string

const (
	EventStart  EventType = "start"
	EventPause  EventType = "pause"
	EventResume EventType = "resume"
	EventStop   EventType = "stop"
)

type TimeTrackingSession struct {
	ID               uint64             `json:"id" gorm:"primaryKey;autoIncrement"`
	EntityID         uint64             `json:"entityId" gorm:"index:idx_entity_user"`
	EntityType       string             `json:"entityType" gorm:"index:idx_entity_user"`
	UserID           uint64             `json:"userId" gorm:"index:idx_entity_user"`
	User             models.User        `json:"user" gorm:"foreignKey:UserID;references:ID"`
	StartTime        time.Time          `json:"startTime"`
	EndTime          *time.Time         `json:"endTime"`
	TotalTimeMinutes float64            `json:"totalTimeMinutes"`
	Status           TimeTrackingStatus `json:"status" gorm:"index"`
	CreatedAt        time.Time          `json:"createdAt"`
	UpdatedAt        time.Time          `json:"updatedAt"`
}

type TimeTrackingEvent struct {
	ID             uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	SessionID      uint64    `json:"sessionId" gorm:"index:idx_session_timestamp"`
	UserID         uint64    `json:"userId" gorm:"index"`
	EventType      EventType `json:"eventType"`
	EventTimestamp time.Time `json:"eventTimestamp" gorm:"index:idx_session_timestamp"`
	Details        string    `json:"details"`
	CreatedAt      time.Time `json:"createdAt"`
}

type TimeTrackingDailySummary struct {
	ID               uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	EntityID         uint64    `json:"entityId"`
	EntityType       string    `json:"entityType"`
	UserID           uint64    `json:"userId"`
	WorkDate         time.Time `json:"workDate" gorm:"type:date;uniqueIndex:uk_entity_user_date"`
	TotalTimeMinutes float64   `json:"totalTimeMinutes"`
	NumberOfSessions int       `json:"numberOfSessions"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}
