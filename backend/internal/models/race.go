package models

import "time"

// Race represents a Formula 1 race event
type Race struct {
	ID          int       `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Track       string    `json:"track" db:"track"`
	Country     string    `json:"country" db:"country"`
	CountryCode string    `json:"country_code" db:"country_code"`
	Date        time.Time `json:"date" db:"date"`
	SessionType string    `json:"session_type" db:"session_type"`
	Weather     Weather   `json:"weather" db:"weather"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// Weather represents weather conditions
type Weather struct {
	Temperature float64 `json:"temperature"`
	Humidity    float64 `json:"humidity"`
	WindSpeed   float64 `json:"wind_speed"`
	Condition   string  `json:"condition"` // sunny, cloudy, rainy, night
}

// Driver represents a Formula 1 driver
type Driver struct {
	ID          int    `json:"id" db:"id"`
	Name        string `json:"name" db:"name"`
	Team        string `json:"team" db:"team"`
	Number      int    `json:"number" db:"number"`
	Photo       string `json:"photo" db:"photo"`
	Nationality string `json:"nationality" db:"nationality"`
	Points      int    `json:"points" db:"points"`
	Position    int    `json:"position" db:"position"`
}

// Constructor represents a Formula 1 team
type Constructor struct {
	ID      int    `json:"id" db:"id"`
	Name    string `json:"name" db:"name"`
	Logo    string `json:"logo" db:"logo"`
	Color   string `json:"color" db:"color"`
	Points  int    `json:"points" db:"points"`
	Position int   `json:"position" db:"position"`
}

// LapTime represents lap time data
type LapTime struct {
	DriverID    int     `json:"driver_id" db:"driver_id"`
	LapNumber   int     `json:"lap_number" db:"lap_number"`
	Time        float64 `json:"time" db:"time"`
	Sector1     float64 `json:"sector1" db:"sector1"`
	Sector2     float64 `json:"sector2" db:"sector2"`
	Sector3     float64 `json:"sector3" db:"sector3"`
	Position    int     `json:"position" db:"position"`
	IsPersonalBest bool `json:"is_personal_best" db:"is_personal_best"`
}

// Telemetry represents telemetry data
type Telemetry struct {
	DriverID int     `json:"driver_id" db:"driver_id"`
	Distance float64 `json:"distance" db:"distance"`
	Speed    float64 `json:"speed" db:"speed"`
	Throttle float64 `json:"throttle" db:"throttle"`
	Brake    float64 `json:"brake" db:"brake"`
	Gear     int     `json:"gear" db:"gear"`
	RPM      int     `json:"rpm" db:"rpm"`
}
