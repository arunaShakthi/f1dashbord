-- Create constructors table
CREATE TABLE constructors (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    logo VARCHAR(500),
    color VARCHAR(7),
    points INTEGER NOT NULL DEFAULT 0,
    position INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create indexes for constructors table
CREATE INDEX idx_constructors_name ON constructors(name);
CREATE INDEX idx_constructors_position ON constructors(position);

-- Add check constraints
ALTER TABLE constructors ADD CONSTRAINT chk_constructors_points CHECK (points >= 0);
ALTER TABLE constructors ADD CONSTRAINT chk_constructors_position CHECK (position > 0);
ALTER TABLE constructors ADD CONSTRAINT chk_constructors_color CHECK (color IS NULL OR color ~ '^#[0-9A-Fa-f]{6}$');
