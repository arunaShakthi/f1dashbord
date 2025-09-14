-- Create lap_times table
CREATE TABLE lap_times (
    race_id INTEGER NOT NULL,
    driver_id INTEGER NOT NULL,
    lap_number INTEGER NOT NULL,
    time DECIMAL(10,3) NOT NULL,
    sector1 DECIMAL(10,3),
    sector2 DECIMAL(10,3),
    sector3 DECIMAL(10,3),
    position INTEGER NOT NULL,
    is_personal_best BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    
    -- Primary key
    PRIMARY KEY (race_id, driver_id, lap_number),
    
    -- Foreign key constraints
    CONSTRAINT fk_lap_times_race_id FOREIGN KEY (race_id) REFERENCES races(id) ON DELETE CASCADE,
    CONSTRAINT fk_lap_times_driver_id FOREIGN KEY (driver_id) REFERENCES drivers(id) ON DELETE CASCADE
);

-- Create indexes for lap_times table
CREATE INDEX idx_lap_times_race_driver ON lap_times(race_id, driver_id);
CREATE INDEX idx_lap_times_time ON lap_times(time);
CREATE INDEX idx_lap_times_position ON lap_times(position);
CREATE INDEX idx_lap_times_lap_number ON lap_times(lap_number);

-- Add check constraints
ALTER TABLE lap_times ADD CONSTRAINT chk_lap_times_time CHECK (time > 0);
ALTER TABLE lap_times ADD CONSTRAINT chk_lap_times_sector1 CHECK (sector1 IS NULL OR sector1 > 0);
ALTER TABLE lap_times ADD CONSTRAINT chk_lap_times_sector2 CHECK (sector2 IS NULL OR sector2 > 0);
ALTER TABLE lap_times ADD CONSTRAINT chk_lap_times_sector3 CHECK (sector3 IS NULL OR sector3 > 0);
ALTER TABLE lap_times ADD CONSTRAINT chk_lap_times_lap_number CHECK (lap_number > 0);
ALTER TABLE lap_times ADD CONSTRAINT chk_lap_times_position CHECK (position > 0);
