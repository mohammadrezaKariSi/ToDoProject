# Sample API Requests

This file contains sample requests for testing the Todo API.

## Prerequisites

Make sure the service is running:
```bash
make run
```

## 1. Health Check

```bash
curl http://localhost:8080/health
```

Expected response: `OK`

## 2. Upload a File

### Upload a text file

```bash
curl -X POST http://localhost:8080/upload \
  -F "file=@/path/to/your/file.txt" \
  -H "Accept: application/json"
```

### Upload an image

```bash
curl -X POST http://localhost:8080/upload \
  -F "file=@/path/to/your/image.jpg" \
  -H "Accept: application/json"
```

Expected response:
```json
{
  "file_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

## 3. Create Todo Item

### With file attachment

```bash
curl -X POST http://localhost:8080/todo \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Complete project documentation",
    "due_date": "2024-12-31T23:59:59Z",
    "file_id": "550e8400-e29b-41d4-a716-446655440000"
  }'
```

### Without file attachment

```bash
curl -X POST http://localhost:8080/todo \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Review code changes",
    "due_date": "2024-12-31T23:59:59Z"
  }'
```

Expected response:
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "description": "Complete project documentation",
  "due_date": "2024-12-31T23:59:59Z",
  "file_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

## 4. Complete Workflow

```bash
# Step 1: Upload a file
FILE_ID=$(curl -s -X POST http://localhost:8080/upload \
  -F "file=@document.pdf" | jq -r '.file_id')

echo "Uploaded file ID: $FILE_ID"

# Step 2: Create a todo with the uploaded file
TODO_RESPONSE=$(curl -s -X POST http://localhost:8080/todo \
  -H "Content-Type: application/json" \
  -d "{
    \"description\": \"Review uploaded document\",
    \"due_date\": \"2024-12-31T23:59:59Z\",
    \"file_id\": \"$FILE_ID\"
  }")

echo "Todo created: $TODO_RESPONSE"
```

## 5. Error Cases

### Invalid file type

```bash
curl -X POST http://localhost:8080/upload \
  -F "file=@malicious.exe" \
  -H "Accept: application/json"
```

Expected response:
```json
{
  "error": "content type application/x-msdownload is not allowed"
}
```

### File too large

```bash
# Create a file larger than 10MB
dd if=/dev/zero of=/tmp/large_file.bin bs=1M count=11

curl -X POST http://localhost:8080/upload \
  -F "file=@/tmp/large_file.bin" \
  -H "Accept: application/json"
```

Expected response:
```json
{
  "error": "file size exceeds maximum allowed size of 10485760 bytes"
}
```

### Missing required fields

```bash
curl -X POST http://localhost:8080/todo \
  -H "Content-Type: application/json" \
  -d '{
    "description": ""
  }'
```

Expected response:
```json
{
  "error": "description cannot be empty"
}
```

### Invalid date format

```bash
curl -X POST http://localhost:8080/todo \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Test todo",
    "due_date": "invalid-date"
  }'
```

Expected response:
```json
{
  "error": "Invalid due_date format, expected ISO 8601"
}
```

## 6. Using jq for Pretty Output

If you have `jq` installed, you can format the JSON responses:

```bash
curl -s -X POST http://localhost:8080/upload \
  -F "file=@document.pdf" | jq '.'

curl -s -X POST http://localhost:8080/todo \
  -H "Content-Type: application/json" \
  -d '{
    "description": "Test todo",
    "due_date": "2024-12-31T23:59:59Z"
  }' | jq '.'
```

## 7. Testing with Postman

You can import these requests into Postman:

1. Create a new request
2. Set method to POST
3. Set URL to `http://localhost:8080/upload` or `http://localhost:8080/todo`
4. For file upload:
   - Go to Body → form-data
   - Add key "file" with type "File"
   - Select a file
5. For todo creation:
   - Go to Body → raw → JSON
   - Paste the JSON request body

## 8. Monitoring Redis Stream

To see the events published to Redis Stream:

```bash
# Connect to Redis container
docker exec -it todo_redis redis-cli

# Read from the stream
XREAD COUNT 10 STREAMS todo-events 0
```

## 9. Checking Database

To verify todos are stored in MySQL:

```bash
# Connect to MySQL container
docker exec -it todo_mysql mysql -uroot -ppassword tododb

# Query todos
SELECT * FROM todo_items;
```

## 10. Checking S3 Storage

To verify files are stored in LocalStack S3:

```bash
# Using AWS CLI with LocalStack
aws --endpoint-url=http://localhost:4566 s3 ls s3://todo-files/

# List all objects
aws --endpoint-url=http://localhost:4566 s3 ls s3://todo-files/ --recursive
```

