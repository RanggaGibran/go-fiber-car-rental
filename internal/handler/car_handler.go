package handler

import (
	"car-rental-api/internal/dto"
	"car-rental-api/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CarHandler struct {
	service   *service.CarService
	validator *validator.Validate
}

func NewCarHandler(service *service.CarService) *CarHandler {
	return &CarHandler{
		service:   service,
		validator: validator.New(),
	}
}

// GetAllCars godoc
// @Summary Get all cars
// @Description Retrieve all cars with optional status filter
// @Tags Cars
// @Accept json
// @Produce json
// @Param status query string false "Filter by status (available, rented, maintenance)"
// @Success 200 {object} dto.APIResponse
// @Router /cars [get]
func (h *CarHandler) GetAllCars(c *fiber.Ctx) error {
	status := c.Query("status")
	cars, err := h.service.GetAllCars(status)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse("Failed to get cars", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Cars retrieved successfully", cars))
}

// GetCarByID godoc
// @Summary Get car by ID
// @Description Retrieve a specific car by its ID
// @Tags Cars
// @Accept json
// @Produce json
// @Param id path string true "Car ID"
// @Success 200 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Router /cars/{id} [get]
func (h *CarHandler) GetCarByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid ID format", err.Error()))
	}

	car, err := h.service.GetCarByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse("Car not found", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Car retrieved successfully", car))
}

// CreateCar godoc
// @Summary Create a new car
// @Description Add a new car to the system
// @Tags Cars
// @Accept json
// @Produce json
// @Param car body dto.CreateCarRequest true "Car data"
// @Success 201 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Router /cars [post]
func (h *CarHandler) CreateCar(c *fiber.Ctx) error {
	var req dto.CreateCarRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid request body", err.Error()))
	}

	if err := h.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Validation failed", err.Error()))
	}

	car, err := h.service.CreateCar(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Failed to create car", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(dto.SuccessResponse("Car created successfully", car))
}

// UpdateCar godoc
// @Summary Update a car
// @Description Update an existing car's information
// @Tags Cars
// @Accept json
// @Produce json
// @Param id path string true "Car ID"
// @Param car body dto.UpdateCarRequest true "Car data"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Router /cars/{id} [put]
func (h *CarHandler) UpdateCar(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid ID format", err.Error()))
	}

	var req dto.UpdateCarRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid request body", err.Error()))
	}

	if err := h.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Validation failed", err.Error()))
	}

	car, err := h.service.UpdateCar(id, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Failed to update car", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Car updated successfully", car))
}

// DeleteCar godoc
// @Summary Delete a car
// @Description Remove a car from the system
// @Tags Cars
// @Accept json
// @Produce json
// @Param id path string true "Car ID"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Router /cars/{id} [delete]
func (h *CarHandler) DeleteCar(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid ID format", err.Error()))
	}

	if err := h.service.DeleteCar(id); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Failed to delete car", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Car deleted successfully", nil))
}

// UploadCarPhoto godoc
// @Summary Upload car photo
// @Description Upload a photo for a specific car
// @Tags Cars
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "Car ID"
// @Param photo formData file true "Car photo"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Router /cars/{id}/photo [post]
func (h *CarHandler) UploadCarPhoto(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid ID format", err.Error()))
	}

	file, err := c.FormFile("photo")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Photo file is required", err.Error()))
	}

	car, err := h.service.UploadPhoto(id, file)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Failed to upload photo", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Photo uploaded successfully", car))
}
