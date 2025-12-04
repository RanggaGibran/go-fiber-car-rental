package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Renter struct {
	ID             uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	Name           string         `gorm:"size:100;not null" json:"name"`
	IDCardNumber   string         `gorm:"size:30;not null;uniqueIndex" json:"id_card_number"`
	Phone          string         `gorm:"size:20;not null" json:"phone"`
	Address        string         `gorm:"type:text" json:"address"`
	LicenseNumber  string         `gorm:"size:30;not null" json:"license_number"`
	IDCardPhotoURL string         `gorm:"size:255" json:"id_card_photo_url"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
	Rentals        []Rental       `gorm:"foreignKey:RenterID" json:"-"`
}

func (r *Renter) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

func (Renter) TableName() string {
	return "renters"
}
