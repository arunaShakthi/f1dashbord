-- Create telemetry table
CREATE TABLE telemetry (
    race_id INTEGER NOT NULL,
    driver_id INTEGER NOT NULL,
    distance DECIMAL(10,2) NOT NULL,
    speed DECIMAL(8,2) NOT NULL,
    throttle DECIMAL(5,2) NOT NULL,
    brake DECIMAL(5,2) NOT NULL,
    gear INTEGER NOT NULL,
    rpm INTEGER NOT NULL,
    timestamp TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    
    -- Primary key
    PRIMARY KEY (race_id, driver_id, distance),
    
    -- Foreign key constraints
    CONSTRAINT fk_telemetry_race_id FOREIGN KEY (race_id) REFERENCES races(id) ON DELETE CASCADE,
    CONSTRAINT fk_telemetry_driver_id FOREIGN KEY (driver_id) REFERENCES drivers(id) ON DELETE CASCADE
);

-- Create indexes for telemetry table
CREATE INDEX idx_telemetry_race_driver ON telemetry(race_id, driver_id);
CREATE INDEX idx_telemetry_distance ON telemetry(distance);
CREATE INDEX idx_telemetry_timestamp ON telemetry(timestamp);
CREATE INDEX idx_telemetry_speed ON telemetry(speed);

-- Add check constraints
ALTER TABLE telemetry ADD CONSTRAINT chk_telemetry_speed CHECK (speed >= 0);
ALTER TABLE telemetry ADD CONSTRAINT chk_telemetry_throttle CHECK (throttle >= 0 AND throttle <= 100);
ALTER TABLE telemetry ADD CONSTRAINT chk_telemetry_brake CHECK (brake >= 0 AND brake <= 100);
ALTER TABLE telemetry ADD CONSTRAINT chk_telemetry_gear CHECK (gear >= 1 AND gear <= 8);
ALTER TABLE telemetry ADD CONSTRAINT chk_telemetry_rpm CHECK (rpm > 0);
ALTER TABLE telemetry ADD CONSTRAINT chk_telemetry_distance CHECK (distance >= 0);
