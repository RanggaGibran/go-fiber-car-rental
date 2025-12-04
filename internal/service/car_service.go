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

type CarService struct {
	repo *repository.CarRepository
}

func NewCarService(repo *repository.CarRepository) *CarService {
	return &CarService{repo: repo}
}

func (s *CarService) CreateCar(req *dto.CreateCarRequest) (*models.Car, error) {
	// Check for duplicate license plate
	existing, _ := s.repo.FindByLicensePlate(req.LicensePlate)
	if existing != nil {
		return nil, errors.New("license plate already registered")
	}

	car := &models.Car{
		Name:         req.Name,
		Brand:        req.Brand,
		Year:         req.Year,
		Capacity:     req.Capacity,
		Transmission: req.Transmission,
		LicensePlate: req.LicensePlate,
		PricePerDay:  req.PricePerDay,
		Status:       models.CarStatusAvailable,
	}

	if err := s.repo.Create(car); err != nil {
		return nil, fmt.Errorf("failed to create car: %w", err)
	}

	return car, nil
}

func (s *CarService) GetAllCars(status string) ([]models.Car, error) {
	return s.repo.FindAll(status)
}

func (s *CarService) GetCarByID(id uuid.UUID) (*models.Car, error) {
	car, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("car not found")
	}
	return car, nil
}

func (s *CarService) UpdateCar(id uuid.UUID, req *dto.UpdateCarRequest) (*models.Car, error) {
	car, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("car not found")
	}

	// Check for duplicate license plate if updating
	if req.LicensePlate != "" && req.LicensePlate != car.LicensePlate {
		existing, _ := s.repo.FindByLicensePlate(req.LicensePlate)
		if existing != nil {
			return nil, errors.New("license plate already registered")
		}
		car.LicensePlate = req.LicensePlate
	}

	if req.Name != "" {
		car.Name = req.Name
	}
	if req.Brand != "" {
		car.Brand = req.Brand
	}
	if req.Year != 0 {
		car.Year = req.Year
	}
	if req.Capacity != 0 {
		car.Capacity = req.Capacity
	}
	if req.Transmission != "" {
		car.Transmission = req.Transmission
	}
	if req.PricePerDay != 0 {
		car.PricePerDay = req.PricePerDay
	}
	if req.Status != "" {
		car.Status = models.CarStatus(req.Status)
	}

	if err := s.repo.Update(car); err != nil {
		return nil, fmt.Errorf("failed to update car: %w", err)
	}

	return car, nil
}

func (s *CarService) DeleteCar(id uuid.UUID) error {
	car, err := s.repo.FindByID(id)
	if err != nil {
		return errors.New("car not found")
	}

	if car.Status == models.CarStatusRented {
		return errors.New("cannot delete a car that is currently rented")
	}

	return s.repo.Delete(id)
}

func (s *CarService) UploadPhoto(id uuid.UUID, file *multipart.FileHeader) (*models.Car, error) {
	car, err := s.repo.FindByID(id)
	if err != nil {
		return nil, errors.New("car not found")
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
	uploadPath := filepath.Join(config.AppConfig.Upload.Path, "cars")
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
	if car.PhotoURL != "" {
		oldPath := filepath.Join(".", car.PhotoURL)
		os.Remove(oldPath)
	}

	// Update car with new photo URL
	car.PhotoURL = "/uploads/cars/" + filename
	if err := s.repo.Update(car); err != nil {
		return nil, fmt.Errorf("failed to update car: %w", err)
	}

	return car, nil
}
