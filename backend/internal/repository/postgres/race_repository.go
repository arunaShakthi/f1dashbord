package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"f1-dashboard-backend/internal/models"
	"f1-dashboard-backend/internal/repository"
	"fmt"
	"time"
)

type raceRepository struct {
	db *sql.DB
}

// NewRaceRepository creates a new race repository
func NewRaceRepository(db *sql.DB) repository.RaceRepository {
	return &raceRepository{db: db}
}

func (r *raceRepository) GetRaces(ctx context.Context, limit, offset int) ([]models.Race, error) {
	query := `
		SELECT id, name, track, country, country_code, date, session_type, weather, created_at, updated_at
		FROM races
		ORDER BY date DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query races: %w", err)
	}
	defer rows.Close()

	var races []models.Race
	for rows.Next() {
		var race models.Race
		var weatherJSON []byte

		err := rows.Scan(
			&race.ID,
			&race.Name,
			&race.Track,
			&race.Country,
			&race.CountryCode,
			&race.Date,
			&race.SessionType,
			&weatherJSON,
			&race.CreatedAt,
			&race.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan race: %w", err)
		}

		// Parse weather JSON
		if err := json.Unmarshal(weatherJSON, &race.Weather); err != nil {
			return nil, fmt.Errorf("failed to unmarshal weather: %w", err)
		}

		races = append(races, race)
	}

	return races, nil
}

func (r *raceRepository) GetRaceByID(ctx context.Context, id int) (*models.Race, error) {
	query := `
		SELECT id, name, track, country, country_code, date, session_type, weather, created_at, updated_at
		FROM races
		WHERE id = $1
	`

	var race models.Race
	var weatherJSON []byte

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&race.ID,
		&race.Name,
		&race.Track,
		&race.Country,
		&race.CountryCode,
		&race.Date,
		&race.SessionType,
		&weatherJSON,
		&race.CreatedAt,
		&race.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("race not found")
		}
		return nil, fmt.Errorf("failed to query race: %w", err)
	}

	// Parse weather JSON
	if err := json.Unmarshal(weatherJSON, &race.Weather); err != nil {
		return nil, fmt.Errorf("failed to unmarshal weather: %w", err)
	}

	return &race, nil
}

func (r *raceRepository) GetRaceOverview(ctx context.Context, id int) (*models.Race, error) {
	// For now, this is the same as GetRaceByID
	// In the future, this might include additional data like weather details, track info, etc.
	return r.GetRaceByID(ctx, id)
}

func (r *raceRepository) CreateRace(ctx context.Context, race *models.Race) error {
	query := `
		INSERT INTO races (name, track, country, country_code, date, session_type, weather, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`

	weatherJSON, err := json.Marshal(race.Weather)
	if err != nil {
		return fmt.Errorf("failed to marshal weather: %w", err)
	}

	now := time.Now()
	race.CreatedAt = now
	race.UpdatedAt = now

	err = r.db.QueryRowContext(ctx, query,
		race.Name,
		race.Track,
		race.Country,
		race.CountryCode,
		race.Date,
		race.SessionType,
		weatherJSON,
		race.CreatedAt,
		race.UpdatedAt,
	).Scan(&race.ID)

	if err != nil {
		return fmt.Errorf("failed to create race: %w", err)
	}

	return nil
}

func (r *raceRepository) UpdateRace(ctx context.Context, race *models.Race) error {
	query := `
		UPDATE races
		SET name = $2, track = $3, country = $4, country_code = $5, date = $6, 
		    session_type = $7, weather = $8, updated_at = $9
		WHERE id = $1
	`

	weatherJSON, err := json.Marshal(race.Weather)
	if err != nil {
		return fmt.Errorf("failed to marshal weather: %w", err)
	}

	race.UpdatedAt = time.Now()

	result, err := r.db.ExecContext(ctx, query,
		race.ID,
		race.Name,
		race.Track,
		race.Country,
		race.CountryCode,
		race.Date,
		race.SessionType,
		weatherJSON,
		race.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to update race: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("race not found")
	}

	return nil
}

func (r *raceRepository) DeleteRace(ctx context.Context, id int) error {
	query := `DELETE FROM races WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete race: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("race not found")
	}

	return nil
}
