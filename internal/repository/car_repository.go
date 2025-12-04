package repository

import (
	"car-rental-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CarRepository struct {
	db *gorm.DB
}

func NewCarRepository(db *gorm.DB) *CarRepository {
	return &CarRepository{db: db}
}

func (r *CarRepository) Create(car *models.Car) error {
	return r.db.Create(car).Error
}

func (r *CarRepository) FindAll(status string) ([]models.Car, error) {
	var cars []models.Car
	query := r.db

	if status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Order("created_at DESC").Find(&cars).Error
	return cars, err
}

func (r *CarRepository) FindByID(id uuid.UUID) (*models.Car, error) {
	var car models.Car
	err := r.db.First(&car, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &car, nil
}

func (r *CarRepository) FindByLicensePlate(plate string) (*models.Car, error) {
	var car models.Car
	err := r.db.First(&car, "license_plate = ?", plate).Error
	if err != nil {
		return nil, err
	}
	return &car, nil
}

func (r *CarRepository) Update(car *models.Car) error {
	return r.db.Save(car).Error
}

func (r *CarRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Car{}, "id = ?", id).Error
}

func (r *CarRepository) UpdateStatus(id uuid.UUID, status models.CarStatus) error {
	return r.db.Model(&models.Car{}).Where("id = ?", id).Update("status", status).Error
}
