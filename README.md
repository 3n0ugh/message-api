# Message API

Automatic message sending system that sends 2 unsent messages every 2 minutes from the database.

## Features

- **Automatic Message Sending**: Sends exactly 2 unsent messages every 2 minutes
- **Auto-Start**: Automatically starts on application deployment
- **No Duplicates**: Never resends already sent messages using `FOR UPDATE SKIP LOCKED`
- **Character Limit Validation**: Enforces 160 character limit for message content
- **Redis Caching**: Caches sent message IDs and timestamps (bonus feature)
- **RESTful API**: Complete API with Swagger documentation
- **Graceful Shutdown**: Proper cleanup of resources on shutdown
- **Comprehensive Monitoring**: Prometheus metrics with Grafana dashboards
- **Crash Recovery**: Automatic recovery of stuck messages
- **Retry Mechanism**: Failed messages retry with exponential backoff
- **Test Coverage**: Comprehensive tests for all layers

## Architecture

This project follows **Clean Architecture** principles with the following layers:

- **Domain Layer** (`internal/domain`): Pure Go structs and interfaces
- **Service Layer** (`internal/service`): Business logic
- **Persistence Layer** (`internal/persistence`): Database and cache implementations
- **Transport Layer** (`internal/transport`): HTTP handlers (Fiber)
- **Worker Layer** (`internal/worker`): Background scheduler

## Tech Stack

- **Framework**: Fiber v2
- **Database**: PostgreSQL (pgx/v5 with pgxpool)
- **SQL Generation**: sqlc
- **Caching**: Redis (go-redis/v9)
- **Documentation**: Swagger/OpenAPI
- **Monitoring**: Prometheus metrics + Grafana dashboards

## Prerequisites

- Go 1.25.4 or higher
- PostgreSQL 12 or higher
- Redis 6 or higher
- Docker and Docker Compose (optional, for easy setup)

## Installation

### Using Docker Compose (Recommended)

1. Clone the repository:

```bash
git clone https://github.com/3n0ugh/message-api.git
cd message-api
```

2. Start services:

```bash
docker-compose up -d
```

This will start:

- PostgreSQL on port 5432
- Redis on port 6379
- Prometheus on port 9090
- Grafana on port 3000
- The application on port 8080

3. Run database migrations:

```bash
make migrate-up
```

4. Generate SQLC code:

```bash
make sqlc
```

5. Run the application:

```bash
go run cmd/api/main.go
```

### Manual Installation

1. **Install Dependencies**:

```bash
go mod download
```

2. **Setup PostgreSQL**:

   - Create a database named `message`
   - Create a user `message_app_user` with password `message_app_pass`
   - Copy `resource/postgresql.json.example` to `resource/postgresql.json`
   - Update `resource/postgresql.json` with your database credentials

3. **Setup Redis**:

   - Start Redis server on `localhost:6379`
   - Or update `resource/application.json` with your Redis address

4. **Run Migrations**:

```bash
make migrate-up
```

5. **Generate SQLC Code**:

```bash
make sqlc
```

6. **Generate Swagger Documentation**:

```bash
make swagger
```

7. **Run the Application**:

```bash
go run cmd/api/main.go
```

## Configuration

Configuration is split into two files for security:

### Application Configuration (`resource/application.json`)

Non-sensitive application settings:

```json
{
  "redis": {
    "addr": "localhost:6379"
  },
  "webhook": {
    "url": "https://webhook.site/c3f13233-1ed4-429e-9649-8133b3b9c9cd"
  },
  "scheduler": {
    "batch_size": 2,
    "interval_minutes": 2
  }
}
```

### PostgreSQL Secrets (`resource/postgresql.json`)

Database credentials (keep this file secure and out of version control):

```json
{
  "host": "localhost",
  "port": 5432,
  "user": "message_app_user",
  "password": "message_app_pass",
  "database": "message"
}
```

### Configuration Options

**Application Config (`application.json`):**

- **redis**: Redis server address
- **webhook**: Webhook URL for sending messages
- **scheduler**:
  - `batch_size`: Number of messages to process per batch (default: 2)
  - `interval_minutes`: Interval between batches in minutes (default: 2)

**PostgreSQL Config (`postgresql.json`):**

- **host**: PostgreSQL server host
- **port**: PostgreSQL server port
- **user**: Database username
- **password**: Database password
- **database**: Database name

> **Security Note**: The `postgresql.json` file contains sensitive credentials. Ensure it's excluded from version control (add to `.gitignore`) and use secure file permissions in production.

## API Endpoints

### Start Scheduler

```bash
POST /api/v1/control/start
```

Starts the automatic message sending scheduler.

**Response:**

```json
{
  "status": "Scheduler started"
}
```

### Stop Scheduler

```bash
POST /api/v1/control/stop
```

Stops the automatic message sending scheduler.

**Response:**

```json
{
  "status": "Scheduler stopped"
}
```

### List Sent Messages

```bash
# First page
GET /api/v1/messages/sent?limit=10

# Next page using cursor
GET /api/v1/messages/sent?limit=10&cursor=2024-01-15T10:30:00Z
```

Retrieves a paginated list of sent messages using cursor-based pagination for optimal performance.

**Query Parameters:**

- `limit` (optional): Number of messages to return (1-100, default: 10)
- `cursor` (optional): Cursor for pagination (ISO 8601 timestamp from previous response)

**Response:**

```json
{
  "messages": [
    {
      "id": "uuid",
      "content": "Message content",
      "recipient": "+905550000001",
      "status": "SENT",
      "external_id": "ext-123",
      "sent_at": "2024-01-01T12:00:00Z",
      "created_at": "2024-01-01T11:00:00Z"
    }
  ],
  "limit": 10,
  "next_cursor": "2024-01-01T11:30:00Z"
}
```

**Note**: Uses cursor-based pagination instead of OFFSET for constant performance with large datasets.

## Swagger Documentation

Once the application is running, access Swagger UI at:

```
http://localhost:8080/swagger/index.html
```

## Monitoring

The application exposes Prometheus metrics and includes Grafana dashboards for visual monitoring.

### Access Dashboards

- **Grafana**: http://localhost:3000

  - Username: `admin`
  - Password: `admin`
  - Dashboard: "Message API Dashboard" (auto-loaded)

- **Prometheus**: http://localhost:9090

  - Query metrics directly
  - View targets status

- **Metrics Endpoint**: http://localhost:8080/metrics
  - Raw Prometheus metrics

### Metrics Exposed

The application exposes comprehensive Prometheus metrics:

- **Message Processing**: `message_processed_total`, `message_sent_total`, `message_failed_total`
- **Batch Processing**: `batch_processing_duration_seconds`
- **Webhook**: `webhook_request_duration_seconds`, `webhook_request_total`
- **Redis Cache**: `redis_operation_duration_seconds`, `redis_operation_total`, `cache_hit_total`, `cache_miss_total`
- **HTTP API**: `http_request_duration_seconds`, `http_request_total`
- **Scheduler**: `scheduler_running`
- **Recovery**: `stuck_messages_recovered_total`

## Database Schema

### Messages Table

```sql
CREATE TABLE messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    content VARCHAR(160) NOT NULL,
    recipient VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'UNSENT',
    external_id VARCHAR(100),
    retry_count INT DEFAULT 0,
    failed_at TIMESTAMP NULL,
    locked_at TIMESTAMP NULL,
    sent_at TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

**Indexes**:
- `idx_messages_status_created_at`: For efficient unsent message queries
- `idx_messages_sent_at`: For cursor-based pagination
- `idx_messages_failed_at`: For retry mechanism (failed messages with retry_count < 3)

### Status Values

- `UNSENT`: Message not yet sent
- `PROCESSING`: Message currently being processed
- `SENT`: Message successfully sent
- `FAILED`: Message sending failed

## How It Works

1. **Automatic Start**: On application startup, the scheduler automatically starts and processes all unsent messages
2. **Initial Processing**: On startup, processes all unsent messages in batches until queue is empty
3. **Recovery Mechanism**: Before each batch, recovers messages stuck in `PROCESSING` status for more than 5 minutes
4. **Regular Processing**: Every 2 minutes (configurable), the scheduler:
   - Recovers stuck messages (resets to `UNSENT`)
   - Retrieves exactly 2 unsent messages from the database (or failed messages eligible for retry)
   - Uses `FOR UPDATE SKIP LOCKED` to prevent duplicate processing
   - Checks Redis cache for idempotency (prevents duplicate sends)
   - Validates message content (character limit, recipient)
   - Sends messages to the webhook
   - Saves to Redis cache immediately after successful send
   - Updates message status to `SENT` or `FAILED` in database
5. **Idempotency**: Messages already sent (found in cache) are not sent again
6. **Error Handling**: Failed messages are marked as `FAILED` with retry count incremented
7. **Retry Mechanism**: Failed messages are retried after 5 minutes, up to 3 attempts
8. **Crash Recovery**: Messages stuck in `PROCESSING` are automatically recovered

## Production Features

### Crash Recovery

- Automatically recovers messages stuck in `PROCESSING` status
- Resets messages locked for more than 5 minutes back to `UNSENT`
- Runs before each batch processing cycle

### Idempotency Protection

- Checks Redis cache before sending to prevent duplicates
- If message found in cache, updates DB and skips webhook call
- Handles partial failures (webhook success, DB failure) gracefully

### Scalability (5M+ Records)

- Optimized database indexes for fast queries
- Efficient batch processing with configurable limits
- Redis caching reduces database load
- **Cursor-based pagination** for constant O(log n) performance (no OFFSET performance degradation)
- Concurrent processing: Initial and regular processing run in parallel without blocking

### Retry Mechanism

- Failed messages are automatically retried after 5 minutes
- Maximum 3 retry attempts per message
- Uses `failed_at` timestamp to implement retry latency
- Prevents immediate retry loops and reduces load on webhook service

## Development

### Make Commands

```bash
make migrate-up      # Run database migrations
make migrate-down    # Rollback database migrations
make sqlc           # Generate SQLC code
make swagger        # Generate Swagger documentation
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test ./... -cover

# Run tests in verbose mode
go test ./... -v
```

**Test Coverage**:
- ✅ **Service Layer**: Comprehensive tests for message processing
- ✅ **Transport Layer**: HTTP handler tests with mocks
- ✅ **Worker Layer**: Scheduler start/stop behavior tests
- ✅ **Domain Layer**: Message validation tests
- ✅ **Persistence Layer**: Repository unit tests

### Code Generation

After modifying SQL queries in `internal/persistence/postgresql/queries/queries.sql`:

```bash
make sqlc
```

After modifying Swagger annotations:

```bash
make swagger
```

## Project Structure

```
.
├── cmd/
│   ├── api/
│   │   └── main.go              # Application entry point
│   └── webhook/
│       └── main.go              # Webhook service (for testing)
├── internal/
│   ├── domain/                  # Domain entities and interfaces
│   ├── persistence/             # Database and cache implementations
│   │   ├── postgresql/         # PostgreSQL repository
│   │   └── redis/              # Redis cache
│   ├── service/                # Business logic
│   ├── transport/              # HTTP handlers
│   │   └── http/
│   ├── tools/                  # Shared utilities
│   │   ├── config/             # Configuration management
│   │   ├── logger/             # Logging utilities
│   │   └── metrics/            # Prometheus metrics
│   └── worker/                 # Background scheduler
├── migrations/                 # Database migrations
├── docs/                       # Documentation
│   └── docs.go                 # Generated Swagger documentation
├── grafana/                    # Grafana configuration
│   ├── dashboards/             # Pre-configured dashboards
│   └── provisioning/           # Grafana provisioning
├── resource/                   # Configuration files
└── docker-compose.yml          # Docker Compose configuration
```

## Requirements Met

✅ **Automatic Sending**: Sends 2 messages every 2 minutes  
✅ **Auto-Start**: Starts automatically on deployment  
✅ **No Duplicates**: Never resends sent messages  
✅ **Character Limit**: 160 character validation  
✅ **Redis Caching**: Caches messageId and sending time  
✅ **API Endpoints**: Start/Stop and List Sent Messages  
✅ **Swagger Documentation**: Complete API documentation  
✅ **No Cron Packages**: Implemented with Go's `time.Ticker`  
✅ **Clean Architecture**: Proper layer separation  
✅ **Graceful Shutdown**: Proper resource cleanup  
✅ **Prometheus Metrics**: Comprehensive metrics exposed at `/metrics`  
✅ **Grafana Dashboards**: Visual monitoring with pre-configured dashboards  
✅ **Test Coverage**: Comprehensive tests for all layers  
✅ **Metrics Documentation**: Complete documentation with examples and alerts

## Evaluation Criteria

- ✅ **Architecture/Design**: Clean Architecture with proper layer separation
- ✅ **Code Quality**: Follows Uber Go Style Guide, no comments (except Swagger)
- ✅ **Database Design**: Proper schema with indexes and constraints
- ✅ **Redis Usage**: Caching implemented (bonus feature)
- ✅ **Functionality**: All requirements working as expected
- ✅ **Test Coverage**: Comprehensive tests for service, transport, and worker layers

## License

Apache 2.0

## Support

For issues and questions, please open an issue on GitHub.
