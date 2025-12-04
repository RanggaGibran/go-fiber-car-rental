package routes

import (
	"car-rental-api/internal/database"
	"car-rental-api/internal/handler"
	"car-rental-api/internal/repository"
	"car-rental-api/internal/service"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	// Initialize repositories
	carRepo := repository.NewCarRepository(database.DB)
	renterRepo := repository.NewRenterRepository(database.DB)
	rentalRepo := repository.NewRentalRepository(database.DB)

	// Initialize services
	carService := service.NewCarService(carRepo)
	renterService := service.NewRenterService(renterRepo)
	rentalService := service.NewRentalService(rentalRepo, carRepo, renterRepo)

	// Initialize handlers
	carHandler := handler.NewCarHandler(carService)
	renterHandler := handler.NewRenterHandler(renterService)
	rentalHandler := handler.NewRentalHandler(rentalService)

	// API v1 routes
	api := app.Group("/api/v1")

	// Car routes
	cars := api.Group("/cars")
	cars.Get("/", carHandler.GetAllCars)
	cars.Get("/:id", carHandler.GetCarByID)
	cars.Post("/", carHandler.CreateCar)
	cars.Put("/:id", carHandler.UpdateCar)
	cars.Delete("/:id", carHandler.DeleteCar)
	cars.Post("/:id/photo", carHandler.UploadCarPhoto)

	// Renter routes
	renters := api.Group("/renters")
	renters.Get("/", renterHandler.GetAllRenters)
	renters.Get("/:id", renterHandler.GetRenterByID)
	renters.Post("/", renterHandler.CreateRenter)
	renters.Put("/:id", renterHandler.UpdateRenter)
	renters.Delete("/:id", renterHandler.DeleteRenter)
	renters.Post("/:id/photo", renterHandler.UploadRenterPhoto)

	// Rental routes
	rentals := api.Group("/rentals")
	rentals.Get("/", rentalHandler.GetAllRentals)
	rentals.Get("/:id", rentalHandler.GetRentalByID)
	rentals.Post("/", rentalHandler.CreateRental)
	rentals.Put("/:id", rentalHandler.UpdateRental)
	rentals.Delete("/:id", rentalHandler.CancelRental)
	rentals.Post("/:id/return", rentalHandler.ReturnCar)
	rentals.Get("/renter/:renter_id", rentalHandler.GetRentalsByRenter)
	rentals.Get("/car/:car_id", rentalHandler.GetRentalsByCar)
}
