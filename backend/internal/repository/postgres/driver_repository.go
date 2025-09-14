package postgres

import (
	"context"
	"database/sql"
	"f1-dashboard-backend/internal/models"
	"f1-dashboard-backend/internal/repository"
	"fmt"
	"time"
)

type driverRepository struct {
	db *sql.DB
}

// NewDriverRepository creates a new driver repository
func NewDriverRepository(db *sql.DB) repository.DriverRepository {
	return &driverRepository{db: db}
}

func (r *driverRepository) GetDrivers(ctx context.Context, raceID int) ([]models.Driver, error) {
	query := `
		SELECT d.id, d.name, d.team_id, d.number, d.photo, d.nationality, d.points, d.position, d.created_at, d.updated_at
		FROM drivers d
		INNER JOIN lap_times lt ON d.id = lt.driver_id
		WHERE lt.race_id = $1
		GROUP BY d.id, d.name, d.team_id, d.number, d.photo, d.nationality, d.points, d.position, d.created_at, d.updated_at
		ORDER BY d.position ASC
	`

	rows, err := r.db.QueryContext(ctx, query, raceID)
	if err != nil {
		return nil, fmt.Errorf("failed to query drivers: %w", err)
	}
	defer rows.Close()

	var drivers []models.Driver
	for rows.Next() {
		var driver models.Driver

		err := rows.Scan(
			&driver.ID,
			&driver.Name,
			&driver.Team,
			&driver.Number,
			&driver.Photo,
			&driver.Nationality,
			&driver.Points,
			&driver.Position,
			&driver.CreatedAt,
			&driver.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan driver: %w", err)
		}

		drivers = append(drivers, driver)
	}

	return drivers, nil
}

func (r *driverRepository) GetDriverByID(ctx context.Context, id int) (*models.Driver, error) {
	query := `
		SELECT d.id, d.name, d.team_id, d.number, d.photo, d.nationality, d.points, d.position, d.created_at, d.updated_at
		FROM drivers d
		WHERE d.id = $1
	`

	var driver models.Driver

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&driver.ID,
		&driver.Name,
		&driver.Team,
		&driver.Number,
		&driver.Photo,
		&driver.Nationality,
		&driver.Points,
		&driver.Position,
		&driver.CreatedAt,
		&driver.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("driver not found")
		}
		return nil, fmt.Errorf("failed to query driver: %w", err)
	}

	return &driver, nil
}

func (r *driverRepository) GetDriversByRace(ctx context.Context, raceID int) ([]models.Driver, error) {
	// This is the same as GetDrivers for now
	return r.GetDrivers(ctx, raceID)
}

func (r *driverRepository) CreateDriver(ctx context.Context, driver *models.Driver) error {
	query := `
		INSERT INTO drivers (name, team_id, number, photo, nationality, points, position, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`

	now := time.Now()
	driver.CreatedAt = now
	driver.UpdatedAt = now

	err := r.db.QueryRowContext(ctx, query,
		driver.Name,
		driver.Team,
		driver.Number,
		driver.Photo,
		driver.Nationality,
		driver.Points,
		driver.Position,
		driver.CreatedAt,
		driver.UpdatedAt,
	).Scan(&driver.ID)

	if err != nil {
		return fmt.Errorf("failed to create driver: %w", err)
	}

	return nil
}

func (r *driverRepository) UpdateDriver(ctx context.Context, driver *models.Driver) error {
	query := `
		UPDATE drivers
		SET name = $2, team_id = $3, number = $4, photo = $5, nationality = $6, 
		    points = $7, position = $8, updated_at = $9
		WHERE id = $1
	`

	driver.UpdatedAt = time.Now()

	result, err := r.db.ExecContext(ctx, query,
		driver.ID,
		driver.Name,
		driver.Team,
		driver.Number,
		driver.Photo,
		driver.Nationality,
		driver.Points,
		driver.Position,
		driver.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update driver: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("driver not found")
	}

	return nil
}

func (r *driverRepository) DeleteDriver(ctx context.Context, id int) error {
	query := `DELETE FROM drivers WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete driver: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("driver not found")
	}

	return nil
}
