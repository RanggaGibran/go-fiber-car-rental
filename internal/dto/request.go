package dto

import "github.com/google/uuid"

// Car DTOs
type CreateCarRequest struct {
	Name         string  `json:"name" validate:"required,min=2,max=100"`
	Brand        string  `json:"brand" validate:"required,min=2,max=50"`
	Year         int     `json:"year" validate:"required,min=1900,max=2100"`
	Capacity     int     `json:"capacity" validate:"required,min=1,max=50"`
	Transmission string  `json:"transmission" validate:"required,oneof=manual automatic"`
	LicensePlate string  `json:"license_plate" validate:"required,min=3,max=20"`
	PricePerDay  float64 `json:"price_per_day" validate:"required,gt=0"`
}

type UpdateCarRequest struct {
	Name         string  `json:"name" validate:"omitempty,min=2,max=100"`
	Brand        string  `json:"brand" validate:"omitempty,min=2,max=50"`
	Year         int     `json:"year" validate:"omitempty,min=1900,max=2100"`
	Capacity     int     `json:"capacity" validate:"omitempty,min=1,max=50"`
	Transmission string  `json:"transmission" validate:"omitempty,oneof=manual automatic"`
	LicensePlate string  `json:"license_plate" validate:"omitempty,min=3,max=20"`
	PricePerDay  float64 `json:"price_per_day" validate:"omitempty,gt=0"`
	Status       string  `json:"status" validate:"omitempty,oneof=available rented maintenance"`
}

// Renter DTOs
type CreateRenterRequest struct {
	Name          string `json:"name" validate:"required,min=2,max=100"`
	IDCardNumber  string `json:"id_card_number" validate:"required,min=10,max=30"`
	Phone         string `json:"phone" validate:"required,min=10,max=20"`
	Address       string `json:"address" validate:"required"`
	LicenseNumber string `json:"license_number" validate:"required,min=5,max=30"`
}

type UpdateRenterRequest struct {
	Name          string `json:"name" validate:"omitempty,min=2,max=100"`
	IDCardNumber  string `json:"id_card_number" validate:"omitempty,min=10,max=30"`
	Phone         string `json:"phone" validate:"omitempty,min=10,max=20"`
	Address       string `json:"address" validate:"omitempty"`
	LicenseNumber string `json:"license_number" validate:"omitempty,min=5,max=30"`
}

// Rental DTOs
type CreateRentalRequest struct {
	RenterID  uuid.UUID `json:"renter_id" validate:"required"`
	CarID     uuid.UUID `json:"car_id" validate:"required"`
	StartDate string    `json:"start_date" validate:"required"` // format: 2006-01-02
	EndDate   string    `json:"end_date" validate:"required"`   // format: 2006-01-02
}

type UpdateRentalRequest struct {
	StartDate string `json:"start_date" validate:"omitempty"` // format: 2006-01-02
	EndDate   string `json:"end_date" validate:"omitempty"`   // format: 2006-01-02
	Status    string `json:"status" validate:"omitempty,oneof=booked in-progress completed cancelled"`
}

type ReturnCarRequest struct {
	ReturnCondition string  `json:"return_condition" validate:"required,max=255"`
	PenaltyFee      float64 `json:"penalty_fee" validate:"gte=0"`
}
