# Database Implementation Guide

## Overview
This document describes the database implementation for the F1 Dashboard backend, including schema design, migrations, and repository patterns.

## Database Schema

The database uses PostgreSQL with the following main tables:
- `races` - Formula 1 race events and sessions
- `constructors` - F1 teams/constructors
- `drivers` - F1 drivers
- `lap_times` - Lap time data for drivers in races
- `telemetry` - Telemetry data (speed, throttle, brake, etc.)

## Migration System

The application uses golang-migrate for database migrations. Migrations are stored in the `migrations/` directory.

### Running Migrations

```bash
# Run all pending migrations
make migrate-up

# Rollback the last migration
make migrate-down

# Check migration status
make migrate-status

# Or use the migrate CLI directly
go run cmd/migrate/main.go -action=up
```

### Migration Files

Migration files follow the naming convention:
- `000001_create_constructors_table.up.sql` - Up migration
- `000001_create_constructors_table.down.sql` - Down migration

## Repository Pattern

The application uses the Repository pattern to abstract database operations:

### Interfaces
- `RaceRepository` - Race data operations
- `DriverRepository` - Driver data operations
- `ConstructorRepository` - Constructor data operations
- `LapTimeRepository` - Lap time data operations
- `TelemetryRepository` - Telemetry data operations

### Implementation
- `postgres.RaceRepository` - PostgreSQL implementation
- `postgres.DriverRepository` - PostgreSQL implementation
- (Other implementations to be added)

## Database Connection

The database connection is initialized in `pkg/database/database.go`:

```go
db, err := database.InitDB()
if err != nil {
    log.Fatal("Failed to connect to database:", err)
}
defer db.Close()
```

## Environment Variables

Required environment variables:
- `DB_HOST` - Database host (default: localhost)
- `DB_PORT` - Database port (default: 5432)
- `DB_USER` - Database user (default: f1_user)
- `DB_PASSWORD` - Database password (default: f1_password)
- `DB_NAME` - Database name (default: f1_dashboard)

## Testing

Database tests are located in `internal/repository/postgres/*_test.go`. To run tests:

```bash
go test ./internal/repository/postgres/...
```

## Performance Considerations

1. **Indexes**: All tables have appropriate indexes for common query patterns
2. **Constraints**: Data validation constraints ensure data integrity
3. **JSONB**: Weather data is stored as JSONB for flexible querying
4. **Foreign Keys**: Proper relationships between tables with cascade deletes

## Security

1. **SQL Injection**: All queries use parameterized statements
2. **Data Validation**: Database-level constraints validate data
3. **Connection Security**: Use SSL in production environments

## Monitoring

The application includes database health checks in the `/health` endpoint:

```json
{
  "status": "ok",
  "service": "f1-dashboard-backend",
  "database_connected": true,
  "redis_connected": true
}
```

## Troubleshooting

### Common Issues

1. **Migration Errors**: Check database permissions and connection
2. **Constraint Violations**: Verify data meets validation requirements
3. **Connection Issues**: Check environment variables and network connectivity

### Debug Commands

```bash
# Check migration status
make migrate-status

# View database logs
docker logs f1-dashboard-db

# Connect to database
psql -h localhost -U f1_user -d f1_dashboard
```

## Future Enhancements

1. **Connection Pooling**: Implement advanced connection pooling
2. **Read Replicas**: Add read replicas for better performance
3. **Partitioning**: Partition large tables (telemetry) by race_id
4. **Archiving**: Implement data archiving for old races
5. **Monitoring**: Add detailed database performance monitoring
