package models

import "time"

type Profile struct {
	UserID       uint64    `json:"user_id" gorm:"primaryKey"`
	FullName     string    `json:"full_name"`
	PhoneNumber  string    `json:"phone_number"`
	ImageProfile string    `json:"image_profile"`
	CNPJ         string    `json:"cnpj"`
	Address      string    `json:"address"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}
