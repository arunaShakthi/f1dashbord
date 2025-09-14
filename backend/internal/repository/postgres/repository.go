package postgres

import (
	"database/sql"
	"f1-dashboard-backend/internal/repository"
)

type postgresRepository struct {
	db *sql.DB
}

// NewRepository creates a new PostgreSQL repository
func NewRepository(db *sql.DB) repository.Repository {
	return &postgresRepository{db: db}
}

func (r *postgresRepository) Race() repository.RaceRepository {
	return NewRaceRepository(r.db)
}

func (r *postgresRepository) Driver() repository.DriverRepository {
	return NewDriverRepository(r.db)
}

func (r *postgresRepository) Constructor() repository.ConstructorRepository {
	// TODO: Implement constructor repository
	return nil
}

func (r *postgresRepository) LapTime() repository.LapTimeRepository {
	// TODO: Implement lap time repository
	return nil
}

func (r *postgresRepository) Telemetry() repository.TelemetryRepository {
	// TODO: Implement telemetry repository
	return nil
}

func (r *postgresRepository) Close() error {
	return r.db.Close()
}
