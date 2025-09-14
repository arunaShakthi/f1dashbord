# F1 Dashboard Scheduler System

## Overview
The F1 Dashboard Scheduler System provides automated data updates and manual job triggering capabilities for the F1 Dashboard backend. It integrates with the Python data service to fetch and process Formula 1 data on a scheduled basis.

## Features

### Automated Scheduling
- **Cron-based scheduling** for all data types
- **Configurable intervals** for different data types
- **Automatic retry** with exponential backoff
- **Job status tracking** and monitoring

### Manual Job Triggering
- **REST API endpoints** for manual job execution
- **Priority-based queue** system
- **Real-time status updates**
- **Comprehensive error handling**

### Data Types Supported
1. **Race Data** - Race schedules, results, and metadata
2. **Driver Data** - Driver information and standings
3. **Constructor Data** - Team information and standings
4. **Lap Times** - Detailed lap time data
5. **Telemetry** - Real-time telemetry data
6. **Historical Data** - Historical race data
7. **Season Data** - Complete season processing

## Quick Start

### 1. Environment Setup
```bash
# Set Python service URL
export PYTHON_SERVICE_URL=http://localhost:5000

# Set server port
export PORT=8080
```

### 2. Configuration
The scheduler uses a JSON configuration file at `config/scheduler.json`. Key settings:

```json
{
  "python_service_url": "http://localhost:5000",
  "workers": 3,
  "job_configs": {
    "race_data": {
      "schedule": "0 */6 * * *",
      "enabled": true,
      "timeout": "10m",
      "retry_count": 3
    }
  }
}
```

### 3. Start the Service
```bash
# Start the backend server
go run cmd/server/main.go
```

The scheduler will automatically start and begin processing jobs according to the configured schedules.

## API Usage

### Job Management

#### List All Jobs
```bash
curl http://localhost:8080/api/v1/scheduler/jobs
```

#### Get Job by ID
```bash
curl http://localhost:8080/api/v1/scheduler/jobs/{job_id}
```

#### Get Jobs by Status
```bash
curl http://localhost:8080/api/v1/scheduler/jobs/status/running
```

#### Get Jobs by Type
```bash
curl http://localhost:8080/api/v1/scheduler/jobs/type/race_data
```

### Manual Job Triggering

#### Trigger Race Data Job
```bash
curl -X POST "http://localhost:8080/api/v1/scheduler/trigger/race-data?year=2024"
```

#### Trigger Driver Data Job
```bash
curl -X POST "http://localhost:8080/api/v1/scheduler/trigger/driver-data?year=2024"
```

#### Trigger Lap Times Job
```bash
curl -X POST "http://localhost:8080/api/v1/scheduler/trigger/lap-times?year=2024&race_id=1"
```

#### Trigger Telemetry Job
```bash
curl -X POST "http://localhost:8080/api/v1/scheduler/trigger/telemetry?year=2024&race_id=1&driver=VER&lap=1"
```

#### Trigger Historical Data Job
```bash
curl -X POST "http://localhost:8080/api/v1/scheduler/trigger/historical?start_year=2020&end_year=2024"
```

#### Trigger Season Data Job
```bash
curl -X POST "http://localhost:8080/api/v1/scheduler/trigger/season-data?year=2024&include_telemetry=false"
```

### Statistics and Monitoring

#### Get Job Statistics
```bash
curl http://localhost:8080/api/v1/scheduler/jobs/stats
```

#### Get Available Job Types
```bash
curl http://localhost:8080/api/v1/scheduler/job-types
```

## Configuration Reference

### Job Configuration
Each job type can be configured with the following parameters:

- **`type`**: Job type identifier
- **`schedule`**: Cron expression for scheduling
- **`enabled`**: Whether the job is enabled
- **`timeout`**: Maximum execution time
- **`retry_count`**: Number of retry attempts
- **`priority`**: Queue priority (higher = more important)
- **`parameters`**: Default parameters for the job

### Queue Configuration
- **`workers`**: Number of concurrent workers
- **`max_queue_size`**: Maximum queue size
- **`process_timeout`**: Timeout for processing items
- **`retry_delay`**: Delay between retries
- **`cleanup_interval`**: Interval for cleanup operations

### Retention Configuration
- **`job_results_retention`**: How long to keep job results
- **`queue_items_retention`**: How long to keep queue items
- **`cleanup_interval`**: Interval for cleanup operations

## Cron Schedule Examples

```bash
# Every 6 hours
"0 */6 * * *"

# Every 4 hours
"0 */4 * * *"

# Every 2 hours
"0 */2 * * *"

# Every hour
"0 */1 * * *"

# Every day at midnight
"0 0 * * *"

# Every Sunday at midnight
"0 0 * * 0"

# Monthly on the 1st at midnight
"0 0 1 * *"
```

## Error Handling

The scheduler includes comprehensive error handling:

- **Job Failures**: Automatic retry with exponential backoff
- **Service Unavailable**: Graceful degradation when Python service is down
- **Configuration Errors**: Validation with clear error messages
- **Queue Overflow**: Configurable max queue size with overflow handling

## Monitoring

### Health Check
```bash
curl http://localhost:8080/health
```

### Job Status
Jobs can have the following statuses:
- **`pending`**: Waiting to be processed
- **`running`**: Currently being processed
- **`completed`**: Successfully completed
- **`failed`**: Failed after all retries
- **`cancelled`**: Manually cancelled

### Queue Statistics
The queue provides real-time statistics:
- Pending items count
- Processing rates
- Error counts
- Worker utilization

## Troubleshooting

### Common Issues

1. **Python Service Not Available**
   - Check if Python service is running on the configured URL
   - Verify network connectivity
   - Check Python service logs

2. **Jobs Not Running**
   - Verify job is enabled in configuration
   - Check cron schedule syntax
   - Review scheduler logs

3. **Queue Backlog**
   - Increase worker count
   - Check for stuck jobs
   - Review job timeouts

4. **Configuration Errors**
   - Validate JSON syntax
   - Check required fields
   - Verify cron expressions

### Logs
The scheduler logs all operations with structured logging:
- Job creation and execution
- Queue operations
- Error conditions
- Performance metrics

## Development

### Running Tests
```bash
go test ./internal/services/...
```

### Building
```bash
go build -o f1-dashboard-backend cmd/server/main.go
```

### Dependencies
- `github.com/robfig/cron/v3` - Cron job scheduling
- `github.com/gin-gonic/gin` - HTTP framework
- Standard Go libraries

## Production Considerations

### Scaling
- Increase worker count for higher throughput
- Use load balancer for multiple instances
- Consider distributed queue system for large scale

### Monitoring
- Set up monitoring for job success rates
- Monitor queue depth and processing times
- Alert on job failures

### Security
- Validate all input parameters
- Implement rate limiting
- Use HTTPS in production
- Secure configuration files

## Support

For issues or questions:
1. Check the logs for error messages
2. Verify configuration settings
3. Test Python service connectivity
4. Review API documentation
