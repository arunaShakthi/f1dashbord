-- Create races table
CREATE TABLE races (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    track VARCHAR(255) NOT NULL,
    country VARCHAR(100) NOT NULL,
    country_code VARCHAR(3) NOT NULL,
    date TIMESTAMP NOT NULL,
    session_type VARCHAR(50) NOT NULL,
    weather JSONB NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create indexes for races table
CREATE INDEX idx_races_date ON races(date);
CREATE INDEX idx_races_session_type ON races(session_type);
CREATE INDEX idx_races_country ON races(country);
CREATE INDEX idx_races_weather ON races USING GIN (weather);

-- Add check constraints
ALTER TABLE races ADD CONSTRAINT chk_races_session_type CHECK (session_type IN ('Practice', 'Qualifying', 'Race', 'Sprint'));
ALTER TABLE races ADD CONSTRAINT chk_races_weather_condition CHECK (
    weather->>'condition' IN ('sunny', 'cloudy', 'rainy', 'night')
);
ALTER TABLE races ADD CONSTRAINT chk_races_weather_temperature CHECK (
    (weather->>'temperature')::DECIMAL BETWEEN -50 AND 60
);
ALTER TABLE races ADD CONSTRAINT chk_races_weather_humidity CHECK (
    (weather->>'humidity')::DECIMAL BETWEEN 0 AND 100
);
ALTER TABLE races ADD CONSTRAINT chk_races_weather_wind_speed CHECK (
    (weather->>'wind_speed')::DECIMAL >= 0
);
