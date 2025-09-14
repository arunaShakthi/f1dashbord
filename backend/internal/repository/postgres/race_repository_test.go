package postgres

import (
	"context"
	"database/sql"
	"f1-dashboard-backend/internal/models"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

func setupTestDB(t *testing.T) *sql.DB {
	// This is a placeholder test setup
	// In a real test, you would use a test database
	t.Skip("Skipping test - requires test database setup")
	return nil
}

func TestRaceRepository_CreateRace(t *testing.T) {
	db := setupTestDB(t)
	repo := NewRaceRepository(db)

	ctx := context.Background()
	race := &models.Race{
		Name:        "Monaco Grand Prix",
		Track:       "Circuit de Monaco",
		Country:     "Monaco",
		CountryCode: "MCO",
		Date:        time.Now(),
		SessionType: "Race",
		Weather: models.Weather{
			Temperature: 25.5,
			Humidity:    60.0,
			WindSpeed:   10.0,
			Condition:   "sunny",
		},
	}

	err := repo.CreateRace(ctx, race)
	if err != nil {
		t.Fatalf("Failed to create race: %v", err)
	}

	if race.ID == 0 {
		t.Error("Expected race ID to be set")
	}
}

func TestRaceRepository_GetRaceByID(t *testing.T) {
	db := setupTestDB(t)
	repo := NewRaceRepository(db)

	ctx := context.Background()
	race, err := repo.GetRaceByID(ctx, 1)
	if err != nil {
		t.Fatalf("Failed to get race: %v", err)
	}

	if race == nil {
		t.Error("Expected race to be found")
	}
}

func TestRaceRepository_GetRaces(t *testing.T) {
	db := setupTestDB(t)
	repo := NewRaceRepository(db)

	ctx := context.Background()
	races, err := repo.GetRaces(ctx, 10, 0)
	if err != nil {
		t.Fatalf("Failed to get races: %v", err)
	}

	if len(races) == 0 {
		t.Error("Expected at least one race")
	}
}
