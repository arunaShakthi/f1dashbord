# F1 Dashboard Database Schema Design

## Overview
This document outlines the PostgreSQL database schema for the F1 Dashboard application, designed to store Formula 1 race data, driver information, constructor standings, lap times, and telemetry data.

## Entity Relationship Diagram

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│     RACES       │    │    DRIVERS      │    │  CONSTRUCTORS   │
├─────────────────┤    ├─────────────────┤    ├─────────────────┤
│ id (PK)         │    │ id (PK)         │    │ id (PK)         │
│ name            │    │ name            │    │ name            │
│ track           │    │ team_id (FK)    │◄───┤ logo            │
│ country         │    │ number          │    │ color           │
│ country_code    │    │ photo           │    │ points          │
│ date            │    │ nationality     │    │ position        │
│ session_type    │    │ points          │    │ created_at      │
│ weather         │    │ position        │    │ updated_at      │
│ created_at      │    │ created_at      │    └─────────────────┘
│ updated_at      │    │ updated_at      │
└─────────────────┘    └─────────────────┘
         │                       │
         │                       │
         ▼                       ▼
┌─────────────────┐    ┌─────────────────┐
│   LAP_TIMES     │    │   TELEMETRY     │
├─────────────────┤    ├─────────────────┤
│ race_id (FK)    │    │ race_id (FK)    │
│ driver_id (FK)  │    │ driver_id (FK)  │
│ lap_number      │    │ distance        │
│ time            │    │ speed           │
│ sector1         │    │ throttle        │
│ sector2         │    │ brake           │
│ sector3         │    │ gear            │
│ position        │    │ rpm             │
│ is_personal_best│    │ timestamp       │
│ created_at      │    │ created_at      │
└─────────────────┘    └─────────────────┘
```

## Table Specifications

### 1. RACES Table
Stores information about Formula 1 race events and sessions.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique race identifier |
| name | VARCHAR(255) | NOT NULL | Race name (e.g., "Monaco Grand Prix") |
| track | VARCHAR(255) | NOT NULL | Track name |
| country | VARCHAR(100) | NOT NULL | Country name |
| country_code | VARCHAR(3) | NOT NULL | ISO country code |
| date | TIMESTAMP | NOT NULL | Race/session date and time |
| session_type | VARCHAR(50) | NOT NULL | Type of session (Practice, Qualifying, Race) |
| weather | JSONB | NOT NULL | Weather conditions (temperature, humidity, wind, condition) |
| created_at | TIMESTAMP | NOT NULL DEFAULT NOW() | Record creation timestamp |
| updated_at | TIMESTAMP | NOT NULL DEFAULT NOW() | Record update timestamp |

**Indexes:**
- `idx_races_date` on `date`
- `idx_races_session_type` on `session_type`
- `idx_races_country` on `country`

### 2. CONSTRUCTORS Table
Stores information about Formula 1 teams/constructors.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique constructor identifier |
| name | VARCHAR(255) | NOT NULL UNIQUE | Constructor name |
| logo | VARCHAR(500) | | URL to constructor logo |
| color | VARCHAR(7) | | Hex color code for team |
| points | INTEGER | NOT NULL DEFAULT 0 | Current championship points |
| position | INTEGER | NOT NULL DEFAULT 0 | Current championship position |
| created_at | TIMESTAMP | NOT NULL DEFAULT NOW() | Record creation timestamp |
| updated_at | TIMESTAMP | NOT NULL DEFAULT NOW() | Record update timestamp |

**Indexes:**
- `idx_constructors_name` on `name`
- `idx_constructors_position` on `position`

### 3. DRIVERS Table
Stores information about Formula 1 drivers.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| id | SERIAL | PRIMARY KEY | Unique driver identifier |
| name | VARCHAR(255) | NOT NULL | Driver full name |
| team_id | INTEGER | NOT NULL | Foreign key to constructors table |
| number | INTEGER | NOT NULL | Driver number |
| photo | VARCHAR(500) | | URL to driver photo |
| nationality | VARCHAR(100) | NOT NULL | Driver nationality |
| points | INTEGER | NOT NULL DEFAULT 0 | Current championship points |
| position | INTEGER | NOT NULL DEFAULT 0 | Current championship position |
| created_at | TIMESTAMP | NOT NULL DEFAULT NOW() | Record creation timestamp |
| updated_at | TIMESTAMP | NOT NULL DEFAULT NOW() | Record update timestamp |

**Foreign Keys:**
- `team_id` → `constructors(id)`

**Indexes:**
- `idx_drivers_team_id` on `team_id`
- `idx_drivers_number` on `number`
- `idx_drivers_position` on `position`

### 4. LAP_TIMES Table
Stores lap time data for drivers in specific races.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| race_id | INTEGER | NOT NULL | Foreign key to races table |
| driver_id | INTEGER | NOT NULL | Foreign key to drivers table |
| lap_number | INTEGER | NOT NULL | Lap number in the race |
| time | DECIMAL(10,3) | NOT NULL | Lap time in seconds |
| sector1 | DECIMAL(10,3) | | Sector 1 time in seconds |
| sector2 | DECIMAL(10,3) | | Sector 2 time in seconds |
| sector3 | DECIMAL(10,3) | | Sector 3 time in seconds |
| position | INTEGER | NOT NULL | Driver position at end of lap |
| is_personal_best | BOOLEAN | NOT NULL DEFAULT FALSE | Whether this is driver's personal best |
| created_at | TIMESTAMP | NOT NULL DEFAULT NOW() | Record creation timestamp |

**Primary Key:** `(race_id, driver_id, lap_number)`

**Foreign Keys:**
- `race_id` → `races(id)`
- `driver_id` → `drivers(id)`

**Indexes:**
- `idx_lap_times_race_driver` on `(race_id, driver_id)`
- `idx_lap_times_time` on `time`
- `idx_lap_times_position` on `position`

### 5. TELEMETRY Table
Stores telemetry data for drivers during races.

| Column | Type | Constraints | Description |
|--------|------|-------------|-------------|
| race_id | INTEGER | NOT NULL | Foreign key to races table |
| driver_id | INTEGER | NOT NULL | Foreign key to drivers table |
| distance | DECIMAL(10,2) | NOT NULL | Distance along track in meters |
| speed | DECIMAL(8,2) | NOT NULL | Speed in km/h |
| throttle | DECIMAL(5,2) | NOT NULL | Throttle percentage (0-100) |
| brake | DECIMAL(5,2) | NOT NULL | Brake percentage (0-100) |
| gear | INTEGER | NOT NULL | Current gear (1-8) |
| rpm | INTEGER | NOT NULL | Engine RPM |
| timestamp | TIMESTAMP | NOT NULL | Telemetry data timestamp |
| created_at | TIMESTAMP | NOT NULL DEFAULT NOW() | Record creation timestamp |

**Primary Key:** `(race_id, driver_id, distance)`

**Foreign Keys:**
- `race_id` → `races(id)`
- `driver_id` → `drivers(id)`

**Indexes:**
- `idx_telemetry_race_driver` on `(race_id, driver_id)`
- `idx_telemetry_distance` on `distance`
- `idx_telemetry_timestamp` on `timestamp`

## Data Validation Rules

### RACES Table
- `session_type` must be one of: 'Practice', 'Qualifying', 'Race', 'Sprint'
- `weather.condition` must be one of: 'sunny', 'cloudy', 'rainy', 'night'
- `weather.temperature` must be between -50 and 60 degrees Celsius
- `weather.humidity` must be between 0 and 100 percent
- `weather.wind_speed` must be non-negative

### DRIVERS Table
- `number` must be between 1 and 99
- `points` must be non-negative
- `position` must be positive

### CONSTRUCTORS Table
- `points` must be non-negative
- `position` must be positive
- `color` must be valid hex color code format

### LAP_TIMES Table
- `time` must be positive
- `sector1`, `sector2`, `sector3` must be positive if provided
- `lap_number` must be positive
- `position` must be positive

### TELEMETRY Table
- `speed` must be non-negative
- `throttle`, `brake` must be between 0 and 100
- `gear` must be between 1 and 8
- `rpm` must be positive
- `distance` must be non-negative

## Performance Considerations

1. **Partitioning:** Consider partitioning the `telemetry` table by `race_id` for better query performance
2. **Archiving:** Implement data archiving strategy for old race data
3. **Compression:** Use PostgreSQL table compression for large telemetry data
4. **Connection Pooling:** Configure appropriate connection pool settings
5. **Query Optimization:** Regular ANALYZE and VACUUM operations

## Security Considerations

1. **Row Level Security:** Implement RLS for multi-tenant scenarios if needed
2. **Data Encryption:** Encrypt sensitive data at rest
3. **Access Control:** Implement proper database user roles and permissions
4. **Audit Logging:** Track all data modifications

## Migration Strategy

1. Create initial schema with all tables and constraints
2. Implement data validation triggers
3. Create indexes for performance optimization
4. Set up monitoring and alerting
5. Implement backup and recovery procedures
