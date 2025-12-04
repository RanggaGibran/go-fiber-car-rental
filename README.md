# Car Rental API

REST API backend for ABC Company car rental management system. Built with **Golang** using **Fiber Framework**.

## Features

- **Car Management** - CRUD operations for car data including photo upload
- **Renter Management** - CRUD operations for customer/renter data
- **Rental Transaction** - Rental transaction management with availability checking
- **Car Return** - Car return process with penalty calculation

## Tech Stack

- **Language**: Go 1.22
- **Framework**: Fiber v2
- **Database**: PostgreSQL 15
- **ORM**: GORM
- **Documentation**: Swagger/OpenAPI
- **Containerization**: Docker & Docker Compose

## Project Structure

```
car-rental-api/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/                  # Configuration management
│   ├── database/                # Database connection
│   ├── models/                  # GORM models (Car, Renter, Rental)
│   ├── repository/              # Data access layer
│   ├── service/                 # Business logic layer
│   ├── handler/                 # HTTP handlers
│   ├── routes/                  # Route definitions
│   └── dto/                     # Data transfer objects
├── docs/                        # Swagger documentation
├── uploads/                     # Uploaded files storage
│   ├── cars/
│   └── renters/
├── .env.example
├── docker-compose.yml
├── Dockerfile
├── Makefile
└── README.md
```

## Database Schema (ERD)

```
┌─────────────────────┐       ┌─────────────────────┐
│        cars         │       │       renters       │
├─────────────────────┤       ├─────────────────────┤
│ id (UUID) PK        │       │ id (UUID) PK        │
│ name                │       │ name                │
│ brand               │       │ id_card_number (UQ) │
│ year                │       │ phone               │
│ capacity            │       │ address             │
│ transmission        │       │ license_number      │
│ license_plate (UQ)  │       │ id_card_photo_url   │
│ price_per_day       │       │ created_at          │
│ status              │       │ updated_at          │
│ photo_url           │       │ deleted_at          │
│ created_at          │       └──────────┬──────────┘
│ updated_at          │                  │
│ deleted_at          │                  │
└──────────┬──────────┘                  │
           │                             │
           │         ┌───────────────────┘
           │         │
           ▼         ▼
    ┌─────────────────────┐
    │       rentals       │
    ├─────────────────────┤
    │ id (UUID) PK        │
    │ car_id (FK)         │──► cars.id
    │ renter_id (FK)      │──► renters.id
    │ start_date          │
    │ end_date            │
    │ total_cost          │
    │ status              │
    │ return_condition    │
    │ penalty_fee         │
    │ final_payment       │
    │ returned_at         │
    │ created_at          │
    │ updated_at          │
    │ deleted_at          │
    └─────────────────────┘

Status Values:
- Car: available, rented, maintenance
- Rental: booked, in-progress, completed, cancelled
```

## Getting Started

### Prerequisites

- Go 1.22 or later
- Docker & Docker Compose
- PostgreSQL (if running without Docker)

### Running with Docker (Recommended)

1. Clone repository
```bash
git clone <repository-url>
cd car-rental-api
```

2. Run with Docker Compose
```bash
docker-compose up -d
```

3. API will be running at `http://localhost:3000`

4. Access Swagger documentation at `http://localhost:3000/swagger/index.html`

### Running Locally (Development)

1. Clone repository
```bash
git clone <repository-url>
cd car-rental-api
```

2. Copy environment file
```bash
cp .env.example .env
```

3. Update `.env` with your database configuration

4. Install dependencies
```bash
go mod download
go mod tidy
```

5. Run the application
```bash
go run ./cmd/api
```

### Using Makefile

```bash
# Download dependencies
make deps

# Build application
make build

# Run application
make run

# Run with Docker
make docker-up

# Stop Docker containers
make docker-down
```

## API Endpoints

### Health Check
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Check API health status |

### Cars
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/cars` | Get all cars (filter: ?status=available) |
| GET | `/api/v1/cars/:id` | Get car by ID |
| POST | `/api/v1/cars` | Create new car |
| PUT | `/api/v1/cars/:id` | Update car |
| DELETE | `/api/v1/cars/:id` | Delete car |
| POST | `/api/v1/cars/:id/photo` | Upload car photo |

### Renters
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/renters` | Get all renters (search: ?search=keyword) |
| GET | `/api/v1/renters/:id` | Get renter by ID |
| POST | `/api/v1/renters` | Create new renter |
| PUT | `/api/v1/renters/:id` | Update renter |
| DELETE | `/api/v1/renters/:id` | Delete renter |
| POST | `/api/v1/renters/:id/photo` | Upload ID card photo |

### Rentals
| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/rentals` | Get all rentals (filter: ?status=booked) |
| GET | `/api/v1/rentals/:id` | Get rental by ID |
| POST | `/api/v1/rentals` | Create new rental (book car) |
| PUT | `/api/v1/rentals/:id` | Update rental |
| DELETE | `/api/v1/rentals/:id` | Cancel rental |
| POST | `/api/v1/rentals/:id/return` | Return car |
| GET | `/api/v1/rentals/renter/:renter_id` | Get rentals by renter |
| GET | `/api/v1/rentals/car/:car_id` | Get rentals by car |

## Sample API Requests

### Create Car
```bash
curl -X POST http://localhost:3000/api/v1/cars \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Avanza",
    "brand": "Toyota",
    "year": 2023,
    "capacity": 7,
    "transmission": "automatic",
    "license_plate": "B 1234 XYZ",
    "price_per_day": 350000
  }'
```

### Create Renter
```bash
curl -X POST http://localhost:3000/api/v1/renters \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "id_card_number": "3201234567890001",
    "phone": "081234567890",
    "address": "Jl. Sudirman No. 123, Jakarta",
    "license_number": "SIM123456789"
  }'
```

### Create Rental
```bash
curl -X POST http://localhost:3000/api/v1/rentals \
  -H "Content-Type: application/json" \
  -d '{
    "renter_id": "uuid-renter-id",
    "car_id": "uuid-car-id",
    "start_date": "2024-01-15",
    "end_date": "2024-01-20"
  }'
```

### Return Car
```bash
curl -X POST http://localhost:3000/api/v1/rentals/{id}/return \
  -H "Content-Type: application/json" \
  -d '{
    "return_condition": "Good condition, no damage",
    "penalty_fee": 0
  }'
```

### Upload Car Photo
```bash
curl -X POST http://localhost:3000/api/v1/cars/{id}/photo \
  -F "photo=@/path/to/photo.jpg"
```

## Response Format

### Success Response
```json
{
  "success": true,
  "message": "Operation successful",
  "data": { ... }
}
```

### Error Response
```json
{
  "success": false,
  "message": "Error description",
  "error": "Detailed error message"
}
```

## Business Rules

1. **Car Availability**: One car can only be rented by one renter at a time
2. **Rental Status Flow**: booked → in-progress → completed
3. **Late Return Penalty**: Late return fee is 1.5x the daily rental rate per day
4. **Car Status**: 
   - `available` - Car is available for rent
   - `rented` - Car is currently being rented
   - `maintenance` - Car is under maintenance (cannot be rented)

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| APP_PORT | Server port | 3000 |
| APP_ENV | Environment (development/production) | development |
| DB_HOST | Database host | localhost |
| DB_PORT | Database port | 5432 |
| DB_USER | Database user | postgres |
| DB_PASSWORD | Database password | postgres |
| DB_NAME | Database name | car_rental |
| DB_SSLMODE | SSL mode | disable |
| UPLOAD_PATH | Upload directory path | ./uploads |
| MAX_FILE_SIZE | Max upload file size (bytes) | 5242880 |

## License

This project is licensed under the Apache 2.0 License.
