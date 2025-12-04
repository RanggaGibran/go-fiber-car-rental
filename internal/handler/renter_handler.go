package handler

import (
	"car-rental-api/internal/dto"
	"car-rental-api/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type RenterHandler struct {
	service   *service.RenterService
	validator *validator.Validate
}

func NewRenterHandler(service *service.RenterService) *RenterHandler {
	return &RenterHandler{
		service:   service,
		validator: validator.New(),
	}
}

// GetAllRenters godoc
// @Summary Get all renters
// @Description Retrieve all renters
// @Tags Renters
// @Accept json
// @Produce json
// @Param search query string false "Search by name, ID card, or phone"
// @Success 200 {object} dto.APIResponse
// @Router /renters [get]
func (h *RenterHandler) GetAllRenters(c *fiber.Ctx) error {
	search := c.Query("search")
	var renters interface{}
	var err error

	if search != "" {
		renters, err = h.service.SearchRenters(search)
	} else {
		renters, err = h.service.GetAllRenters()
	}

	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ErrorResponse("Failed to get renters", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Renters retrieved successfully", renters))
}

// GetRenterByID godoc
// @Summary Get renter by ID
// @Description Retrieve a specific renter by their ID
// @Tags Renters
// @Accept json
// @Produce json
// @Param id path string true "Renter ID"
// @Success 200 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Router /renters/{id} [get]
func (h *RenterHandler) GetRenterByID(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid ID format", err.Error()))
	}

	renter, err := h.service.GetRenterByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(dto.ErrorResponse("Renter not found", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Renter retrieved successfully", renter))
}

// CreateRenter godoc
// @Summary Create a new renter
// @Description Add a new renter to the system
// @Tags Renters
// @Accept json
// @Produce json
// @Param renter body dto.CreateRenterRequest true "Renter data"
// @Success 201 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Router /renters [post]
func (h *RenterHandler) CreateRenter(c *fiber.Ctx) error {
	var req dto.CreateRenterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid request body", err.Error()))
	}

	if err := h.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Validation failed", err.Error()))
	}

	renter, err := h.service.CreateRenter(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Failed to create renter", err.Error()))
	}

	return c.Status(fiber.StatusCreated).JSON(dto.SuccessResponse("Renter created successfully", renter))
}

// UpdateRenter godoc
// @Summary Update a renter
// @Description Update an existing renter's information
// @Tags Renters
// @Accept json
// @Produce json
// @Param id path string true "Renter ID"
// @Param renter body dto.UpdateRenterRequest true "Renter data"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Router /renters/{id} [put]
func (h *RenterHandler) UpdateRenter(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid ID format", err.Error()))
	}

	var req dto.UpdateRenterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid request body", err.Error()))
	}

	if err := h.validator.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Validation failed", err.Error()))
	}

	renter, err := h.service.UpdateRenter(id, &req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Failed to update renter", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Renter updated successfully", renter))
}

// DeleteRenter godoc
// @Summary Delete a renter
// @Description Remove a renter from the system
// @Tags Renters
// @Accept json
// @Produce json
// @Param id path string true "Renter ID"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Failure 404 {object} dto.APIResponse
// @Router /renters/{id} [delete]
func (h *RenterHandler) DeleteRenter(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid ID format", err.Error()))
	}

	if err := h.service.DeleteRenter(id); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Failed to delete renter", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Renter deleted successfully", nil))
}

// UploadRenterPhoto godoc
// @Summary Upload renter ID card photo
// @Description Upload an ID card photo for a specific renter
// @Tags Renters
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "Renter ID"
// @Param photo formData file true "ID card photo"
// @Success 200 {object} dto.APIResponse
// @Failure 400 {object} dto.APIResponse
// @Router /renters/{id}/photo [post]
func (h *RenterHandler) UploadRenterPhoto(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Invalid ID format", err.Error()))
	}

	file, err := c.FormFile("photo")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Photo file is required", err.Error()))
	}

	renter, err := h.service.UploadPhoto(id, file)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ErrorResponse("Failed to upload photo", err.Error()))
	}

	return c.JSON(dto.SuccessResponse("Photo uploaded successfully", renter))
}
