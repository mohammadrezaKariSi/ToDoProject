#!/bin/bash

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

API_URL="http://localhost:8080"

echo -e "${BLUE}Testing Todo API${NC}\n"

# Test health endpoint
echo -e "${BLUE}1. Testing health endpoint...${NC}"
HEALTH_RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" $API_URL/health)
if [ "$HEALTH_RESPONSE" -eq 200 ]; then
    echo -e "${GREEN}✓ Health check passed${NC}\n"
else
    echo -e "${RED}✗ Health check failed (HTTP $HEALTH_RESPONSE)${NC}\n"
    exit 1
fi

# Create a test file
echo -e "${BLUE}2. Creating test file...${NC}"
echo "This is a test file for the Todo API" > /tmp/test_file.txt

# Upload file
echo -e "${BLUE}3. Uploading file...${NC}"
UPLOAD_RESPONSE=$(curl -s -X POST $API_URL/upload -F "file=@/tmp/test_file.txt")
FILE_ID=$(echo $UPLOAD_RESPONSE | grep -o '"file_id":"[^"]*"' | sed 's/"file_id":"//;s/"//')

if [ -z "$FILE_ID" ]; then
    echo -e "${RED}✗ File upload failed${NC}"
    echo "Response: $UPLOAD_RESPONSE"
    exit 1
fi

echo -e "${GREEN}✓ File uploaded successfully${NC}"
echo -e "  File ID: $FILE_ID\n"

# Create todo with file
echo -e "${BLUE}4. Creating todo with file...${NC}"
DUE_DATE=$(date -u -d "+7 days" +"%Y-%m-%dT%H:%M:%SZ" 2>/dev/null || date -u -v+7d +"%Y-%m-%dT%H:%M:%SZ")
TODO_RESPONSE=$(curl -s -X POST $API_URL/todo \
    -H "Content-Type: application/json" \
    -d "{
        \"description\": \"Test todo with uploaded file\",
        \"due_date\": \"$DUE_DATE\",
        \"file_id\": \"$FILE_ID\"
    }")

TODO_ID=$(echo $TODO_RESPONSE | grep -o '"id":"[^"]*"' | sed 's/"id":"//;s/"//')

if [ -z "$TODO_ID" ]; then
    echo -e "${RED}✗ Todo creation failed${NC}"
    echo "Response: $TODO_RESPONSE"
    exit 1
fi

echo -e "${GREEN}✓ Todo created successfully${NC}"
echo -e "  Todo ID: $TODO_ID"
echo -e "  Full response: $TODO_RESPONSE\n"

# Create todo without file
echo -e "${BLUE}5. Creating todo without file...${NC}"
TODO_RESPONSE2=$(curl -s -X POST $API_URL/todo \
    -H "Content-Type: application/json" \
    -d "{
        \"description\": \"Test todo without file\",
        \"due_date\": \"$DUE_DATE\"
    }")

TODO_ID2=$(echo $TODO_RESPONSE2 | grep -o '"id":"[^"]*"' | sed 's/"id":"//;s/"//')

if [ -z "$TODO_ID2" ]; then
    echo -e "${RED}✗ Todo creation failed${NC}"
    echo "Response: $TODO_RESPONSE2"
    exit 1
fi

echo -e "${GREEN}✓ Todo created successfully${NC}"
echo -e "  Todo ID: $TODO_ID2"
echo -e "  Full response: $TODO_RESPONSE2\n"

# Test validation - invalid content type
echo -e "${BLUE}6. Testing file upload validation (invalid content type)...${NC}"
echo "test" > /tmp/test.exe
INVALID_RESPONSE=$(curl -s -X POST $API_URL/upload -F "file=@/tmp/test.exe" | grep -o '"error":"[^"]*"')
if [[ $INVALID_RESPONSE == *"error"* ]]; then
    echo -e "${GREEN}✓ Validation working correctly${NC}\n"
else
    echo -e "${RED}✗ Validation failed${NC}\n"
fi

# Test validation - empty description
echo -e "${BLUE}7. Testing todo validation (empty description)...${NC}"
INVALID_TODO=$(curl -s -X POST $API_URL/todo \
    -H "Content-Type: application/json" \
    -d "{
        \"description\": \"\",
        \"due_date\": \"$DUE_DATE\"
    }" | grep -o '"error":"[^"]*"')

if [[ $INVALID_TODO == *"error"* ]]; then
    echo -e "${GREEN}✓ Validation working correctly${NC}\n"
else
    echo -e "${RED}✗ Validation failed${NC}\n"
fi

# Cleanup
rm -f /tmp/test_file.txt /tmp/test.exe

echo -e "${GREEN}All tests completed successfully!${NC}"

