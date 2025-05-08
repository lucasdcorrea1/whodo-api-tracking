package models

import "time"

type User struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string    `gorm:"type:varchar(255);not null" json:"username"`
	Email     string    `gorm:"type:varchar(255);unique;not null" json:"email"`
	Password  string    `gorm:"type:varchar(255);not null" json:"-"`
	Active    bool      `gorm:"default:true" json:"active"`
	Roles     []Role    `gorm:"many2many:user_roles;" json:"roles"`
	Profile   *Profile  `json:"profile" gorm:"foreignKey:UserID;references:ID"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
