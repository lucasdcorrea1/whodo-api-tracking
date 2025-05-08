package models

type UserRole struct {
	UserID uint64 `gorm:"primaryKey" json:"user_id"`
	RoleID uint   `gorm:"primaryKey" json:"role_id"`
}
