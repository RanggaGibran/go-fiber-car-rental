package handler

import (
	"car-rental-api/internal/dto"
	"car-rental-api/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type RentalHandler struct {
	service   *service.RentalService
	validator *validator.Validate
}

func NewRentalHandler(service *service.RentalService) *RentalHandler {
	return &RentalHandler{
		service:   service,
		validator: validator.New(),
	}
}

// GetAllRentals godoc
// @Summary Get all rentals
// @Description Retrieve all rental transactions with optional status filter
// @Tags Rentals
// @Accept json
// @Produce json
// @Param status query string false "Filter by status (booked, in-progress, completed, cancelled)"
// @Success 200 {object} dto.APIResponse
// @Router /rentals [get]
func (h *RentalHandler) GetAllRentals(c *fiber.Ctx) error {
	status := c.Query("status")
	rentals, err := h.service.GetAllRentals(status)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse("Failed to get rentals", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Rentals retrieved successfully", rentals))
}

// GetRentalByID godoc
// @Summary Get rental by ID
// @Description Retrieve a specific rental transaction by its ID
// @Tags Rentals
// @Accept json
// @Produce json
// @Param id path string true "Rental ID"
// @Success 200 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Router /rentals/{id} [get]
func (h *RentalHandler) GetRentalByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid ID format", err.Error()))
	}

	rental, err := h.service.GetRentalByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse("Rental not found", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Rental retrieved successfully", rental))
}

// CreateRental godoc
// @Summary Create a new rental
// @Description Book a car for rental
// @Tags Rentals
// @Accept json
// @Produce json
// @Param rental body dto.CreateRentalRequest true "Rental data"
// @Success 201 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Router /rentals [post]
func (h *RentalHandler) CreateRental(c *fiber.Ctx) error {
	var req dto.CreateRentalRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid request body", err.Error()))
	}

	if err := h.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Validation failed", err.Error()))
	}

	rental, err := h.service.CreateRental(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Failed to create rental", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(dto.SuccessResponse("Rental created successfully", rental))
}

// UpdateRental godoc
// @Summary Update a rental
// @Description Update an existing rental's information
// @Tags Rentals
// @Accept json
// @Produce json
// @Param id path string true "Rental ID"
// @Param rental body dto.UpdateRentalRequest true "Rental data"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Router /rentals/{id} [put]
func (h *RentalHandler) UpdateRental(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid ID format", err.Error()))
	}

	var req dto.UpdateRentalRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid request body", err.Error()))
	}

	if err := h.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Validation failed", err.Error()))
	}

	rental, err := h.service.UpdateRental(id, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Failed to update rental", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Rental updated successfully", rental))
}

// ReturnCar godoc
// @Summary Return a rented car
// @Description Process car return and calculate final payment
// @Tags Rentals
// @Accept json
// @Produce json
// @Param id path string true "Rental ID"
// @Param return body dto.ReturnCarRequest true "Return data"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Router /rentals/{id}/return [post]
func (h *RentalHandler) ReturnCar(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid ID format", err.Error()))
	}

	var req dto.ReturnCarRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid request body", err.Error()))
	}

	if err := h.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Validation failed", err.Error()))
	}

	rental, err := h.service.ReturnCar(id, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Failed to return car", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Car returned successfully", rental))
}

// CancelRental godoc
// @Summary Cancel a rental
// @Description Cancel a booked rental
// @Tags Rentals
// @Accept json
// @Produce json
// @Param id path string true "Rental ID"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Router /rentals/{id} [delete]
func (h *RentalHandler) CancelRental(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid ID format", err.Error()))
	}

	rental, err := h.service.CancelRental(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Failed to cancel rental", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Rental cancelled successfully", rental))
}

// GetRentalsByRenter godoc
// @Summary Get rentals by renter
// @Description Retrieve all rentals for a specific renter
// @Tags Rentals
// @Accept json
// @Produce json
// @Param renter_id path string true "Renter ID"
// @Success 200 {object} dto.APIResponse
// @Router /rentals/renter/{renter_id} [get]
func (h *RentalHandler) GetRentalsByRenter(c *fiber.Ctx) error {
	renterID, err := uuid.Parse(c.Params("renter_id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid renter ID format", err.Error()))
	}

	rentals, err := h.service.GetRentalsByRenter(renterID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse("Failed to get rentals", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Rentals retrieved successfully", rentals))
}

// GetRentalsByCar godoc
// @Summary Get rentals by car
// @Description Retrieve all rentals for a specific car
// @Tags Rentals
// @Accept json
// @Produce json
// @Param car_id path string true "Car ID"
// @Success 200 {object} dto.APIResponse
// @Router /rentals/car/{car_id} [get]
func (h *RentalHandler) GetRentalsByCar(c *fiber.Ctx) error {
	carID, err := uuid.Parse(c.Params("car_id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid car ID format", err.Error()))
	}

	rentals, err := h.service.GetRentalsByCar(carID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse("Failed to get rentals", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Rentals retrieved successfully", rentals))
}
