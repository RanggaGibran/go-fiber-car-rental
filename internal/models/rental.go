package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RentalStatus string

const (
	RentalStatusBooked     RentalStatus = "booked"
	RentalStatusInProgress RentalStatus = "in-progress"
	RentalStatusCompleted  RentalStatus = "completed"
	RentalStatusCancelled  RentalStatus = "cancelled"
)

type Rental struct {
	ID              uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	RenterID        uuid.UUID      `gorm:"type:uuid;not null" json:"renter_id"`
	CarID           uuid.UUID      `gorm:"type:uuid;not null" json:"car_id"`
	StartDate       time.Time      `gorm:"type:date;not null" json:"start_date"`
	EndDate         time.Time      `gorm:"type:date;not null" json:"end_date"`
	TotalCost       float64        `gorm:"not null" json:"total_cost"`
	Status          RentalStatus   `gorm:"size:20;default:'booked'" json:"status"`
	ReturnCondition string         `gorm:"size:255" json:"return_condition"`
	PenaltyFee      float64        `gorm:"default:0" json:"penalty_fee"`
	FinalPayment    float64        `gorm:"default:0" json:"final_payment"`
	ReturnedAt      *time.Time     `json:"returned_at"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
	Renter          Renter         `gorm:"foreignKey:RenterID" json:"renter"`
	Car             Car            `gorm:"foreignKey:CarID" json:"car"`
}

func (r *Rental) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}

func (Rental) TableName() string {
	return "rentals"
}
