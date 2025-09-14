# FastF1 Data Extraction Service

A Python service for extracting Formula 1 race data using the FastF1 library. This service provides comprehensive data extraction capabilities with rate limiting, caching, and error handling.

## Features

- **Comprehensive Data Extraction**: Race results, driver information, constructor standings, lap times, and telemetry data
- **Rate Limiting**: Prevents API overload with configurable rate limits
- **Redis Caching**: Intelligent caching to reduce API calls and improve performance
- **Historical Data**: Extract data for multiple seasons
- **Error Handling**: Robust error handling and retry mechanisms
- **RESTful API**: Clean API endpoints for data access
- **Unit Tests**: Comprehensive test suite for all extraction functions

## Installation

1. **Create virtual environment**:
```bash
python -m venv venv
source venv/bin/activate  # On Windows: venv\Scripts\activate
```

2. **Install dependencies**:
```bash
pip install -r requirements.txt
```

3. **Set up environment variables**:
```bash
cp .env.example .env
# Edit .env with your configuration
```

## Configuration

The service can be configured using environment variables:

### FastF1 Settings
- `FASTF1_CACHE_DIR`: Directory for FastF1 cache (default: `./cache`)
- `FASTF1_CACHE_DISABLED`: Disable FastF1 cache (default: `false`)

### Redis Settings
- `REDIS_URL`: Redis connection URL (default: `redis://localhost:6379`)
- `REDIS_HOST`: Redis host (default: `localhost`)
- `REDIS_PORT`: Redis port (default: `6379`)
- `REDIS_PASSWORD`: Redis password (optional)
- `REDIS_DB`: Redis database number (default: `0`)

### Rate Limiting
- `RATE_LIMIT_MAX_REQUESTS`: Maximum requests per time window (default: `10`)
- `RATE_LIMIT_TIME_WINDOW`: Time window in seconds (default: `60`)

### Cache TTL (Time To Live)
- `CACHE_TTL_RACES`: Race data cache TTL (default: `3600` seconds)
- `CACHE_TTL_RACE_DATA`: Individual race data cache TTL (default: `1800` seconds)
- `CACHE_TTL_DRIVERS`: Driver data cache TTL (default: `900` seconds)
- `CACHE_TTL_CONSTRUCTORS`: Constructor data cache TTL (default: `900` seconds)
- `CACHE_TTL_LAP_TIMES`: Lap times cache TTL (default: `600` seconds)
- `CACHE_TTL_TELEMETRY`: Telemetry data cache TTL (default: `300` seconds)

## Usage

### Running the Service

```bash
# Development mode
python app.py

# Production mode with Gunicorn
gunicorn -w 4 -b 0.0.0.0:5000 app:app
```

### API Endpoints

#### Health Check
```http
GET /health
```

#### Get Races
```http
GET /races?year=2024
```

#### Get Race Overview
```http
GET /race/{race_id}/overview?year=2024&session=R
```

#### Get Drivers
```http
GET /race/{race_id}/drivers?year=2024&session=R
```

#### Get Constructors
```http
GET /race/{race_id}/constructors?year=2024&session=R
```

#### Get Lap Times
```http
GET /race/{race_id}/laptimes?year=2024&session=R&drivers=VER,HAM
```

#### Get Telemetry
```http
GET /race/{race_id}/telemetry?year=2024&session=R&driver=VER&lap=1
```

#### Get Historical Data
```http
GET /historical?start_year=2020&end_year=2024
```

#### Extract Complete Race Data
```http
GET /extract/race/{race_id}?year=2024&session=R
```

### Using the Data Extractor Directly

```python
from data_extractor import FastF1DataExtractor
import redis

# Initialize Redis client
redis_client = redis.from_url('redis://localhost:6379')

# Initialize extractor
extractor = FastF1DataExtractor(cache_dir='./cache', redis_client=redis_client)

# Get season schedule
races = extractor.get_season_schedule(2024)

# Get race data
race_data = extractor.get_race_data(2024, 1, 'R')

# Get drivers
drivers = extractor.get_drivers_data(2024, 1, 'R')

# Get lap times
lap_times = extractor.get_lap_times_data(2024, 1, 'R')

# Get telemetry
telemetry = extractor.get_telemetry_data(2024, 1, 'R', 'VER', 1)
```

## Data Models

The service uses structured data models that align with the database schema:

- **RaceData**: Race event information with weather data
- **DriverData**: Driver information and standings
- **ConstructorData**: Team/constructor information
- **LapTimeData**: Lap time data with sector breakdowns
- **TelemetryData**: Real-time telemetry data
- **WeatherData**: Weather conditions for races

## Testing

Run the test suite:

```bash
# Run all tests
python test_data_extractor.py

# Run specific test class
python -m unittest test_data_extractor.TestFastF1DataExtractor

# Run with verbose output
python -m unittest test_data_extractor -v
```

## Rate Limiting

The service implements rate limiting to prevent API overload:

- **Default**: 10 requests per 60 seconds
- **Configurable**: Set via environment variables
- **Automatic**: Waits when rate limit is reached

## Caching

The service uses Redis for intelligent caching:

- **Race Data**: Cached for 1 hour
- **Driver/Constructor Data**: Cached for 15 minutes
- **Lap Times**: Cached for 10 minutes
- **Telemetry**: Cached for 5 minutes
- **Configurable**: All TTL values can be set via environment variables

## Error Handling

The service includes comprehensive error handling:

- **API Failures**: Automatic retry with exponential backoff
- **Data Validation**: Validates data before processing
- **Graceful Degradation**: Returns partial data when possible
- **Logging**: Detailed logging for debugging

## Performance Considerations

- **Batch Processing**: Processes data in batches for efficiency
- **Connection Pooling**: Reuses database connections
- **Memory Management**: Efficient memory usage for large datasets
- **Concurrent Requests**: Configurable concurrent request limits

## Docker Support

The service includes Docker support:

```bash
# Build image
docker build -t f1-data-extractor .

# Run container
docker run -p 5000:5000 f1-data-extractor

# Run with environment variables
docker run -p 5000:5000 -e REDIS_URL=redis://host.docker.internal:6379 f1-data-extractor
```

## Monitoring

The service provides monitoring endpoints:

- **Health Check**: `/health` - Service status and dependencies
- **Metrics**: Built-in logging for performance monitoring
- **Error Tracking**: Comprehensive error logging

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests for new functionality
5. Run the test suite
6. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Troubleshooting

### Common Issues

1. **FastF1 Cache Issues**: Clear the cache directory and restart
2. **Redis Connection**: Check Redis is running and accessible
3. **Rate Limiting**: Adjust rate limit settings if needed
4. **Memory Issues**: Reduce batch size or concurrent requests

### Debug Mode

Enable debug mode for detailed logging:

```bash
export FLASK_ENV=development
export LOG_LEVEL=DEBUG
python app.py
```

### Cache Management

Clear Redis cache:

```bash
redis-cli FLUSHDB
```

Clear FastF1 cache:

```bash
rm -rf ./cache/*
```
