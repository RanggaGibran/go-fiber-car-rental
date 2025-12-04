package repository

import (
	"time"

	"car-rental-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RentalRepository struct {
	db *gorm.DB
}

func NewRentalRepository(db *gorm.DB) *RentalRepository {
	return &RentalRepository{db: db}
}

func (r *RentalRepository) Create(rental *models.Rental) error {
	return r.db.Create(rental).Error
}

func (r *RentalRepository) FindAll(status string) ([]models.Rental, error) {
	var rentals []models.Rental
	query := r.db.Preload("Renter").Preload("Car")

	if status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Order("created_at DESC").Find(&rentals).Error
	return rentals, err
}

func (r *RentalRepository) FindByID(id uuid.UUID) (*models.Rental, error) {
	var rental models.Rental
	err := r.db.Preload("Renter").Preload("Car").First(&rental, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &rental, nil
}

func (r *RentalRepository) Update(rental *models.Rental) error {
	return r.db.Save(rental).Error
}

func (r *RentalRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Rental{}, "id = ?", id).Error
}

// CheckCarAvailability checks if a car is available for the given date range
// Returns true if the car is available (no conflicting rentals)
func (r *RentalRepository) CheckCarAvailability(carID uuid.UUID, startDate, endDate time.Time, excludeRentalID *uuid.UUID) (bool, error) {
	var count int64
	query := r.db.Model(&models.Rental{}).
		Where("car_id = ?", carID).
		Where("status IN ?", []models.RentalStatus{
			models.RentalStatusBooked,
			models.RentalStatusInProgress,
		}).
		Where("NOT (end_date < ? OR start_date > ?)", startDate, endDate)

	if excludeRentalID != nil {
		query = query.Where("id != ?", *excludeRentalID)
	}

	err := query.Count(&count).Error
	if err != nil {
		return false, err
	}

	return count == 0, nil
}

func (r *RentalRepository) FindByRenterID(renterID uuid.UUID) ([]models.Rental, error) {
	var rentals []models.Rental
	err := r.db.Preload("Car").Where("renter_id = ?", renterID).Order("created_at DESC").Find(&rentals).Error
	return rentals, err
}

func (r *RentalRepository) FindByCarID(carID uuid.UUID) ([]models.Rental, error) {
	var rentals []models.Rental
	err := r.db.Preload("Renter").Where("car_id = ?", carID).Order("created_at DESC").Find(&rentals).Error
	return rentals, err
}
