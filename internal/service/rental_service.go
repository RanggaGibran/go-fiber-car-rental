package service

import (
	"errors"
	"fmt"
	"math"
	"time"

	"car-rental-api/internal/dto"
	"car-rental-api/internal/models"
	"car-rental-api/internal/repository"

	"github.com/google/uuid"
)

const dateLayout = "2006-01-02"

type RentalService struct {
	rentalRepo *repository.RentalRepository
	carRepo    *repository.CarRepository
	renterRepo *repository.RenterRepository
}

func NewRentalService(
	rentalRepo *repository.RentalRepository,
	carRepo *repository.CarRepository,
	renterRepo *repository.RenterRepository,
) *RentalService {
	return &RentalService{
		rentalRepo: rentalRepo,
		carRepo:    carRepo,
		renterRepo: renterRepo,
	}
}

func (s *RentalService) CreateRental(req *dto.CreateRentalRequest) (*models.Rental, error) {
	// Parse dates
	startDate, err := time.Parse(dateLayout, req.StartDate)
	if err != nil {
		return nil, errors.New("invalid start date format, use YYYY-MM-DD")
	}

	endDate, err := time.Parse(dateLayout, req.EndDate)
	if err != nil {
		return nil, errors.New("invalid end date format, use YYYY-MM-DD")
	}

	// Validate date range
	if endDate.Before(startDate) {
		return nil, errors.New("end date must be after start date")
	}

	if startDate.Before(time.Now().Truncate(24 * time.Hour)) {
		return nil, errors.New("start date cannot be in the past")
	}

	// Check if car exists
	car, err := s.carRepo.FindByID(req.CarID)
	if err != nil {
		return nil, errors.New("car not found")
	}

	if car.Status == models.CarStatusMaintenance {
		return nil, errors.New("car is under maintenance")
	}

	// Check if renter exists
	_, err = s.renterRepo.FindByID(req.RenterID)
	if err != nil {
		return nil, errors.New("renter not found")
	}

	// Check car availability for the date range
	available, err := s.rentalRepo.CheckCarAvailability(req.CarID, startDate, endDate, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to check car availability: %w", err)
	}

	if !available {
		return nil, errors.New("car is not available for the selected dates")
	}

	// Calculate total cost
	days := int(math.Ceil(endDate.Sub(startDate).Hours()/24)) + 1
	totalCost := float64(days) * car.PricePerDay

	rental := &models.Rental{
		RenterID:  req.RenterID,
		CarID:     req.CarID,
		StartDate: startDate,
		EndDate:   endDate,
		TotalCost: totalCost,
		Status:    models.RentalStatusBooked,
	}

	if err := s.rentalRepo.Create(rental); err != nil {
		return nil, fmt.Errorf("failed to create rental: %w", err)
	}

	// Update car status if rental starts today
	if startDate.Equal(time.Now().Truncate(24 * time.Hour)) {
		rental.Status = models.RentalStatusInProgress
		s.rentalRepo.Update(rental)
		s.carRepo.UpdateStatus(req.CarID, models.CarStatusRented)
	}

	// Reload with relations
	return s.rentalRepo.FindByID(rental.ID)
}

func (s *RentalService) GetAllRentals(status string) ([]models.Rental, error) {
	return s.rentalRepo.FindAll(status)
}

func (s *RentalService) GetRentalByID(id uuid.UUID) (*models.Rental, error) {
	rental, err := s.rentalRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("rental not found")
	}
	return rental, nil
}

func (s *RentalService) UpdateRental(id uuid.UUID, req *dto.UpdateRentalRequest) (*models.Rental, error) {
	rental, err := s.rentalRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("rental not found")
	}

	if rental.Status == models.RentalStatusCompleted || rental.Status == models.RentalStatusCancelled {
		return nil, errors.New("cannot update completed or cancelled rental")
	}

	// Handle status change
	if req.Status != "" {
		newStatus := models.RentalStatus(req.Status)

		// Handle status transitions
		switch newStatus {
		case models.RentalStatusInProgress:
			if rental.Status != models.RentalStatusBooked {
				return nil, errors.New("can only start a booked rental")
			}
			s.carRepo.UpdateStatus(rental.CarID, models.CarStatusRented)

		case models.RentalStatusCancelled:
			if rental.Status == models.RentalStatusInProgress {
				return nil, errors.New("cannot cancel an in-progress rental, use return instead")
			}
			s.carRepo.UpdateStatus(rental.CarID, models.CarStatusAvailable)
		}

		rental.Status = newStatus
	}

	// Update dates if provided
	if req.StartDate != "" || req.EndDate != "" {
		startDate := rental.StartDate
		endDate := rental.EndDate

		if req.StartDate != "" {
			parsed, err := time.Parse(dateLayout, req.StartDate)
			if err != nil {
				return nil, errors.New("invalid start date format, use YYYY-MM-DD")
			}
			startDate = parsed
		}

		if req.EndDate != "" {
			parsed, err := time.Parse(dateLayout, req.EndDate)
			if err != nil {
				return nil, errors.New("invalid end date format, use YYYY-MM-DD")
			}
			endDate = parsed
		}

		if endDate.Before(startDate) {
			return nil, errors.New("end date must be after start date")
		}

		// Check availability for new dates
		available, err := s.rentalRepo.CheckCarAvailability(rental.CarID, startDate, endDate, &rental.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to check car availability: %w", err)
		}

		if !available {
			return nil, errors.New("car is not available for the selected dates")
		}

		// Recalculate total cost
		car, _ := s.carRepo.FindByID(rental.CarID)
		days := int(math.Ceil(endDate.Sub(startDate).Hours()/24)) + 1
		rental.TotalCost = float64(days) * car.PricePerDay
		rental.StartDate = startDate
		rental.EndDate = endDate
	}

	if err := s.rentalRepo.Update(rental); err != nil {
		return nil, fmt.Errorf("failed to update rental: %w", err)
	}

	return s.rentalRepo.FindByID(rental.ID)
}

func (s *RentalService) ReturnCar(id uuid.UUID, req *dto.ReturnCarRequest) (*models.Rental, error) {
	rental, err := s.rentalRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("rental not found")
	}

	if rental.Status != models.RentalStatusInProgress && rental.Status != models.RentalStatusBooked {
		return nil, errors.New("rental is not active")
	}

	now := time.Now()
	rental.ReturnedAt = &now
	rental.ReturnCondition = req.ReturnCondition
	rental.PenaltyFee = req.PenaltyFee

	// Calculate late fee if returned after end date
	if now.After(rental.EndDate) {
		car, _ := s.carRepo.FindByID(rental.CarID)
		lateDays := int(math.Ceil(now.Sub(rental.EndDate).Hours() / 24))
		// Late fee is 1.5x the daily rate
		lateFee := float64(lateDays) * car.PricePerDay * 1.5
		rental.PenaltyFee += lateFee
	}

	rental.FinalPayment = rental.TotalCost + rental.PenaltyFee
	rental.Status = models.RentalStatusCompleted

	if err := s.rentalRepo.Update(rental); err != nil {
		return nil, fmt.Errorf("failed to update rental: %w", err)
	}

	// Update car status back to available
	s.carRepo.UpdateStatus(rental.CarID, models.CarStatusAvailable)

	return s.rentalRepo.FindByID(rental.ID)
}

func (s *RentalService) CancelRental(id uuid.UUID) (*models.Rental, error) {
	rental, err := s.rentalRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("rental not found")
	}

	if rental.Status == models.RentalStatusCompleted {
		return nil, errors.New("cannot cancel a completed rental")
	}

	if rental.Status == models.RentalStatusInProgress {
		return nil, errors.New("cannot cancel an in-progress rental, use return instead")
	}

	rental.Status = models.RentalStatusCancelled

	if err := s.rentalRepo.Update(rental); err != nil {
		return nil, fmt.Errorf("failed to cancel rental: %w", err)
	}

	return rental, nil
}

func (s *RentalService) GetRentalsByRenter(renterID uuid.UUID) ([]models.Rental, error) {
	return s.rentalRepo.FindByRenterID(renterID)
}

func (s *RentalService) GetRentalsByCar(carID uuid.UUID) ([]models.Rental, error) {
	return s.rentalRepo.FindByCarID(carID)
}
