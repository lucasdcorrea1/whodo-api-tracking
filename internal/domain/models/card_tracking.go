package models

// import "time"

// type WorkSessionStatus string

// const (
// 	StatusActive    WorkSessionStatus = "active"
// 	StatusPaused    WorkSessionStatus = "paused"
// 	StatusCompleted WorkSessionStatus = "completed"
// )

// type EventType string

// const (
// 	EventStart  EventType = "start"
// 	EventPause  EventType = "pause"
// 	EventResume EventType = "resume"
// 	EventStop   EventType = "stop"
// )

// type CardWorkSession struct {
// 	ID               uint64            `json:"id" gorm:"primaryKey;autoIncrement"`
// 	CardID           uint64            `json:"cardId" gorm:"index:idx_card_user"`
// 	UserID           uint64            `json:"userId" gorm:"index:idx_card_user"`
// 	User             *User             `json:"user" gorm:"foreignKey:UserID;references:ID"`
// 	StartTime        time.Time         `json:"startTime"`
// 	EndTime          *time.Time        `json:"endTime"`
// 	TotalTimeMinutes float64           `json:"totalTimeMinutes"`
// 	Status           WorkSessionStatus `json:"status" gorm:"index"`
// 	CreatedAt        time.Time         `json:"createdAt"`
// 	UpdatedAt        time.Time         `json:"updatedAt"`
// }

// type WorkSessionEvent struct {
// 	ID             uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
// 	SessionID      uint64    `json:"sessionId" gorm:"index:idx_session_timestamp"`
// 	UserID         uint64    `json:"userId" gorm:"index"`
// 	EventType      EventType `json:"eventType"`
// 	EventTimestamp time.Time `json:"eventTimestamp" gorm:"index:idx_session_timestamp"`
// 	Details        string    `json:"details"`
// 	CreatedAt      time.Time `json:"createdAt"`
// }

// type DailyWorkSummary struct {
// 	ID               uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
// 	CardID           uint64    `json:"cardId"`
// 	UserID           uint64    `json:"userId"`
// 	WorkDate         time.Time `json:"workDate" gorm:"type:date;uniqueIndex:uk_card_user_date"`
// 	TotalTimeMinutes float64   `json:"totalTimeMinutes"`
// 	NumberOfSessions int       `json:"numberOfSessions"`
// 	CreatedAt        time.Time `json:"createdAt"`
// 	UpdatedAt        time.Time `json:"updatedAt"`
// }
