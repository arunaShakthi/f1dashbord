package repository

import (
	"context"
	"f1-dashboard-backend/internal/models"
)

// RaceRepository defines the interface for race data operations
type RaceRepository interface {
	GetRaces(ctx context.Context, limit, offset int) ([]models.Race, error)
	GetRaceByID(ctx context.Context, id int) (*models.Race, error)
	GetRaceOverview(ctx context.Context, id int) (*models.Race, error)
	CreateRace(ctx context.Context, race *models.Race) error
	UpdateRace(ctx context.Context, race *models.Race) error
	DeleteRace(ctx context.Context, id int) error
}

// DriverRepository defines the interface for driver data operations
type DriverRepository interface {
	GetDrivers(ctx context.Context, raceID int) ([]models.Driver, error)
	GetDriverByID(ctx context.Context, id int) (*models.Driver, error)
	GetDriversByRace(ctx context.Context, raceID int) ([]models.Driver, error)
	CreateDriver(ctx context.Context, driver *models.Driver) error
	UpdateDriver(ctx context.Context, driver *models.Driver) error
	DeleteDriver(ctx context.Context, id int) error
}

// ConstructorRepository defines the interface for constructor data operations
type ConstructorRepository interface {
	GetConstructors(ctx context.Context, raceID int) ([]models.Constructor, error)
	GetConstructorByID(ctx context.Context, id int) (*models.Constructor, error)
	CreateConstructor(ctx context.Context, constructor *models.Constructor) error
	UpdateConstructor(ctx context.Context, constructor *models.Constructor) error
	DeleteConstructor(ctx context.Context, id int) error
}

// LapTimeRepository defines the interface for lap time data operations
type LapTimeRepository interface {
	GetLapTimes(ctx context.Context, raceID int, driverIDs []int) ([]models.LapTime, error)
	GetLapTimesByDriver(ctx context.Context, raceID, driverID int) ([]models.LapTime, error)
	GetPersonalBest(ctx context.Context, raceID, driverID int) (*models.LapTime, error)
	CreateLapTime(ctx context.Context, lapTime *models.LapTime) error
	CreateLapTimes(ctx context.Context, lapTimes []models.LapTime) error
}

// TelemetryRepository defines the interface for telemetry data operations
type TelemetryRepository interface {
	GetTelemetry(ctx context.Context, raceID int, driverIDs []int) ([]models.Telemetry, error)
	GetTelemetryByDriver(ctx context.Context, raceID, driverID int) ([]models.Telemetry, error)
	CreateTelemetry(ctx context.Context, telemetry *models.Telemetry) error
	CreateTelemetryBatch(ctx context.Context, telemetry []models.Telemetry) error
}

// Repository defines the main repository interface
type Repository interface {
	Race() RaceRepository
	Driver() DriverRepository
	Constructor() ConstructorRepository
	LapTime() LapTimeRepository
	Telemetry() TelemetryRepository
	Close() error
}
