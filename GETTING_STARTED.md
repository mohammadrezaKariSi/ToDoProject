# Getting Started

Quick start guide to run the Todo Project in 5 minutes.

## Prerequisites Check

Ensure you have these installed:

```bash
# Check Docker
docker --version
# Expected: Docker version 20.10+

# Check Docker Compose
docker-compose --version
# Expected: Docker Compose version 2.0+

# Check Make
make --version
# Expected: GNU Make 4.0+

# Check Go (optional, for local development)
go version
# Expected: go version go1.23+
```

## Quick Start (3 Steps)

### Step 1: Start the Project

```bash
cd TodoProject
make run
```

This command will:
- Start MySQL database
- Start Redis server
- Start LocalStack (S3 mock)
- Run database migrations
- Start the Todo API

Wait about 10-15 seconds for all services to start.

### Step 2: Verify It's Running

```bash
curl http://localhost:8080/health
```

Expected response: `OK`

### Step 3: Test the API

```bash
./examples/test_api.sh
```

This script will:
- Upload a test file
- Create todos with and without files
- Test validation
- Show all results

## Manual Testing

### Upload a File

```bash
# Create a test file
echo "This is my todo attachment" > /tmp/document.txt

# Upload it
curl -X POST http://localhost:8080/upload \
  -F "file=@/tmp/document.txt"
```

Response:
```json
{
  "file_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

### Create a Todo

```bash
# Use the file_id from above
curl -X POST http://localhost:8080/todo \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Review the uploaded document",
    "due_date": "2024-12-31T23:59:59Z",
    "file_id": "550e8400-e29b-41d4-a716-446655440000"
  }'
```

Response:
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "description": "Review the uploaded document",
  "due_date": "2024-12-31T23:59:59Z",
  "file_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

## Running Tests

```bash
# Run all unit tests
make test

# Run benchmarks
make benchmark
```

## Viewing Data

### Check MySQL Database

```bash
docker exec -it todo_mysql mysql -uroot -ppassword tododb -e "SELECT * FROM todo_items;"
```

### Check Redis Stream

```bash
docker exec -it todo_redis redis-cli XREAD COUNT 10 STREAMS todo-events 0
```

### Check S3 Storage

```bash
# Install AWS CLI if not already installed
pip install awscli

# List files in S3
aws --endpoint-url=http://localhost:4566 s3 ls s3://todo-files/
```

## Viewing Logs

```bash
# All services
docker-compose logs

# Application only
make logs

# Specific service
docker-compose logs mysql
docker-compose logs redis
docker-compose logs localstack
```

## Stopping the Project

```bash
# Stop containers (keeps data)
make stop

# Stop and remove everything (clean slate)
make clean
```

## Troubleshooting

### Port Already in Use

If you see "port is already allocated":

```bash
# Check what's using the ports
sudo lsof -i :8080
sudo lsof -i :3306
sudo lsof -i :6379
sudo lsof -i :4566

# Stop other services or change ports in docker-compose.yml
```

### Services Not Starting

```bash
# Clean everything and restart
make clean
make run
```

### Database Connection Errors

```bash
# Wait a bit longer for MySQL to start
sleep 10

# Check MySQL is running
docker-compose ps mysql

# Check MySQL logs
docker-compose logs mysql
```

### Can't Upload Files

Make sure the file is:
- Less than 10 MB
- One of: JPEG, PNG, GIF, PDF, or Plain Text

```bash
# Check file size
ls -lh /path/to/file

# Check file type
file /path/to/file
```

## Next Steps

1. **Read the Documentation**
   - [README.md](README.md) - Main documentation
   - [ARCHITECTURE.md](ARCHITECTURE.md) - Architecture details
   - [TESTING.md](TESTING.md) - Testing guide
   - [examples/sample_requests.md](examples/sample_requests.md) - More API examples

2. **Explore the Code**
   - Start with `cmd/main.go`
   - Look at `internal/domain/entity/todo_item.go`
   - Check out `internal/usecase/` for business logic
   - See `internal/infrastructure/` for implementations

3. **Run Tests**
   - Unit tests: `make test`
   - Benchmarks: `make benchmark`
   - Check coverage: `go tool cover -html=coverage.out`

4. **Customize**
   - Change environment variables in `docker-compose.yml`
   - Add new endpoints in `internal/interface/http/handler/`
   - Add new use cases in `internal/usecase/`

## Common Tasks

### Add a New Migration

```bash
# Create new migration file
cat > migrations/002_add_new_field.sql << 'EOF'
ALTER TABLE todo_items ADD COLUMN status VARCHAR(50);
EOF

# Restart to apply
make clean
make run
```

### Change Database Password

Edit `docker-compose.yml`:
```yaml
environment:
  MYSQL_ROOT_PASSWORD: new_password
```

Then:
```bash
make clean
make run
```

### Run in Development Mode

```bash
# Start only the dependencies
docker-compose up -d mysql redis localstack

# Run the app locally
export DB_HOST=localhost
export REDIS_HOST=localhost
export S3_ENDPOINT=http://localhost:4566
go run cmd/main.go
```

## API Reference

### Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | /health | Health check |
| POST | /upload | Upload a file |
| POST | /todo | Create a todo item |

### File Upload

**Request:**
- Method: POST
- Path: /upload
- Content-Type: multipart/form-data
- Body: file (form field)

**Response:**
```json
{
  "file_id": "uuid"
}
```

### Create Todo

**Request:**
- Method: POST
- Path: /todo
- Content-Type: application/json
- Body:
```json
{
  "description": "string (required)",
  "due_date": "ISO 8601 datetime (required)",
  "file_id": "string (optional)"
}
```

**Response:**
```json
{
  "id": "uuid",
  "description": "string",
  "due_date": "ISO 8601 datetime",
  "file_id": "string"
}
```

## Environment Variables

All configurable via environment variables:

```bash
# Database
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=password
DB_NAME=tododb

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379

# S3
S3_ENDPOINT=http://localhost:4566
S3_REGION=us-east-1
S3_BUCKET=todo-files

# Application
PORT=8080
```

## Support

For issues or questions:
1. Check [README.md](README.md) for detailed documentation
2. Check [TROUBLESHOOTING.md](README.md#troubleshooting) section
3. Review the logs: `make logs`
4. Check the tests: `make test`

## Summary

You should now have:
- ✅ Project running on localhost:8080
- ✅ MySQL database with migrations
- ✅ Redis stream for events
- ✅ S3 (LocalStack) for file storage
- ✅ Working API endpoints
- ✅ Tests passing

Enjoy using the Todo Project! 🚀

