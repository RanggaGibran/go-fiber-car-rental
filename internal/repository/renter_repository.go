package repository

import (
	"car-rental-api/internal/models"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RenterRepository struct {
	db *gorm.DB
}

func NewRenterRepository(db *gorm.DB) *RenterRepository {
	return &RenterRepository{db: db}
}

func (r *RenterRepository) Create(renter *models.Renter) error {
	return r.db.Create(renter).Error
}

func (r *RenterRepository) FindAll() ([]models.Renter, error) {
	var renters []models.Renter
	err := r.db.Order("created_at DESC").Find(&renters).Error
	return renters, err
}

func (r *RenterRepository) FindByID(id uuid.UUID) (*models.Renter, error) {
	var renter models.Renter
	err := r.db.First(&renter, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &renter, nil
}

func (r *RenterRepository) FindByIDCard(idCard string) (*models.Renter, error) {
	var renter models.Renter
	err := r.db.First(&renter, "id_card_number = ?", idCard).Error
	if err != nil {
		return nil, err
	}
	return &renter, nil
}

func (r *RenterRepository) Update(renter *models.Renter) error {
	return r.db.Save(renter).Error
}

func (r *RenterRepository) Delete(id uuid.UUID) error {
	return r.db.Delete(&models.Renter{}, "id = ?", id).Error
}

func (r *RenterRepository) Search(keyword string) ([]models.Renter, error) {
	var renters []models.Renter
	search := "%" + keyword + "%"
	err := r.db.Where("name ILIKE ? OR id_card_number ILIKE ? OR phone ILIKE ?", search, search, search).
		Order("created_at DESC").
		Find(&renters).Error
	return renters, err
}
