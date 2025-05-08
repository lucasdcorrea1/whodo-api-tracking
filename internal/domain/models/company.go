package models

import "time"

type Company struct {
	ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Name        string    `json:"name" gorm:"size:255;not null"`
	Description string    `json:"description"`
	LogoUrl     string    `json:"logoUrl"`
	CreatedAt   time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt   time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	// Theme    *CompanyTheme    `json:"theme"`
	// Template *CompanyTemplate `json:"template"`
	// Sectors  *[]*Sector       `json:"sectors" gorm:"many2many:company_sectors;"`

	// CompanySector []CompanySector `json:"company" gorm:"foreignKey:CompanyID;references:ID"`
}
