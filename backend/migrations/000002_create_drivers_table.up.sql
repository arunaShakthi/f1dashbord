-- Create drivers table
CREATE TABLE drivers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    team_id INTEGER NOT NULL,
    number INTEGER NOT NULL,
    photo VARCHAR(500),
    nationality VARCHAR(100) NOT NULL,
    points INTEGER NOT NULL DEFAULT 0,
    position INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    
    -- Foreign key constraint
    CONSTRAINT fk_drivers_team_id FOREIGN KEY (team_id) REFERENCES constructors(id) ON DELETE CASCADE
);

-- Create indexes for drivers table
CREATE INDEX idx_drivers_team_id ON drivers(team_id);
CREATE INDEX idx_drivers_number ON drivers(number);
CREATE INDEX idx_drivers_position ON drivers(position);

-- Add check constraints
ALTER TABLE drivers ADD CONSTRAINT chk_drivers_number CHECK (number >= 1 AND number <= 99);
ALTER TABLE drivers ADD CONSTRAINT chk_drivers_points CHECK (points >= 0);
ALTER TABLE drivers ADD CONSTRAINT chk_drivers_position CHECK (position > 0);
