package service

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"car-rental-api/internal/config"
	"car-rental-api/internal/dto"
	"car-rental-api/internal/models"
	"car-rental-api/internal/repository"

	"github.com/google/uuid"
)

type RenterService struct {
	repo *repository.RenterRepository
}

func NewRenterService(repo *repository.RenterRepository) *RenterService {
	return &RenterService{repo: repo}
}

func (s *RenterService) CreateRenter(req *dto.CreateRenterRequest) (*models.Renter, error) {
	// Check for duplicate ID card
	existing, _ := s.repo.FindByIDCard(req.IDCardNumber)
	if existing != nil {
		return nil, errors.New("ID card number already registered")
	}

	renter := &models.Renter{
		Name:          req.Name,
		IDCardNumber:  req.IDCardNumber,
		Phone:         req.Phone,
		Address:       req.Address,
		LicenseNumber: req.LicenseNumber,
	}

	if err := s.repo.Create(renter); err != nil {
		return nil, fmt.Errorf("failed to create renter: %w", err)
	}

	return renter, nil
}

func (s *RenterService) GetAllRenters() ([]models.Renter, error) {
	return s.repo.FindAll()
}

func (s *RenterService) GetRenterByID(id uuid.UUID) (*models.Renter, error) {
	renter, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("renter not found")
	}
	return renter, nil
}

func (s *RenterService) UpdateRenter(id uuid.UUID, req *dto.UpdateRenterRequest) (*models.Renter, error) {
	renter, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("renter not found")
	}

	// Check for duplicate ID card if updating
	if req.IDCardNumber != "" && req.IDCardNumber != renter.IDCardNumber {
		existing, _ := s.repo.FindByIDCard(req.IDCardNumber)
		if existing != nil {
			return nil, errors.New("ID card number already registered")
		}
		renter.IDCardNumber = req.IDCardNumber
	}

	if req.Name != "" {
		renter.Name = req.Name
	}
	if req.Phone != "" {
		renter.Phone = req.Phone
	}
	if req.Address != "" {
		renter.Address = req.Address
	}
	if req.LicenseNumber != "" {
		renter.LicenseNumber = req.LicenseNumber
	}

	if err := s.repo.Update(renter); err != nil {
		return nil, fmt.Errorf("failed to update renter: %w", err)
	}

	return renter, nil
}

func (s *RenterService) DeleteRenter(id uuid.UUID) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("renter not found")
	}

	return s.repo.Delete(id)
}

func (s *RenterService) SearchRenters(keyword string) ([]models.Renter, error) {
	return s.repo.Search(keyword)
}

func (s *RenterService) UploadPhoto(id uuid.UUID, file *multipart.FileHeader) (*models.Renter, error) {
	renter, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("renter not found")
	}

	// Validate file type
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		return nil, errors.New("only jpg, jpeg, and png files are allowed")
	}

	// Validate file size
	if file.Size > config.AppConfig.Upload.MaxSize {
		return nil, errors.New("file size exceeds the limit")
	}

	// Create upload directory if not exists
	uploadPath := filepath.Join(config.AppConfig.Upload.Path, "renters")
	if err := os.MkdirAll(uploadPath, os.ModePerm); err != nil {
		return nil, fmt.Errorf("failed to create upload directory: %w", err)
	}

	// Generate unique filename
	filename := fmt.Sprintf("%s_%d%s", id.String(), time.Now().Unix(), ext)
	filePath := filepath.Join(uploadPath, filename)

	// Save file
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

	// Delete old photo if exists
	if renter.IDCardPhotoURL != "" {
		oldPath := filepath.Join(".", renter.IDCardPhotoURL)
		os.Remove(oldPath)
	}

	// Update renter with new photo URL
	renter.IDCardPhotoURL = "/uploads/renters/" + filename
	if err := s.repo.Update(renter); err != nil {
		return nil, fmt.Errorf("failed to update renter: %w", err)
	}

	return renter, nil
}
