package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CarStatus string

const (
	CarStatusAvailable   CarStatus = "available"
	CarStatusRented      CarStatus = "rented"
	CarStatusMaintenance CarStatus = "maintenance"
)

type Car struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	Name         string         `gorm:"size:100;not null" json:"name"`
	Brand        string         `gorm:"size:50;not null" json:"brand"`
	Year         int            `gorm:"not null" json:"year"`
	Capacity     int            `gorm:"not null" json:"capacity"`
	Transmission string         `gorm:"size:20;not null" json:"transmission"`
	LicensePlate string         `gorm:"size:20;not null;uniqueIndex" json:"license_plate"`
	PricePerDay  float64        `gorm:"not null" json:"price_per_day"`
	Status       CarStatus      `gorm:"size:20;default:'available'" json:"status"`
	PhotoURL     string         `gorm:"size:255" json:"photo_url"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
	Rentals      []Rental       `gorm:"foreignKey:CarID" json:"-"`
}

func (c *Car) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

func (Car) TableName() string {
	return "cars"
}
