#!/bin/bash

# API Testing Script for Phase 2
# Make sure the server is running before executing this script

BASE_URL="http://localhost:8080/api/v1"

echo "=========================================="
echo "School Management System - API Tests"
echo "=========================================="
echo ""

# Check if jq is installed
if ! command -v jq &> /dev/null; then
    echo "⚠️  jq is not installed. Install it for better output: sudo apt install jq"
    USE_JQ=false
else
    USE_JQ=true
fi

# Test 1: Health Check
echo "1️⃣  Testing Health Check..."
HEALTH=$(curl -s http://localhost:8080/health)
if [ $USE_JQ = true ]; then
    echo "$HEALTH" | jq
else
    echo "$HEALTH"
fi
echo ""

# Test 2: Login
echo "2️⃣  Testing Login..."
LOGIN_RESPONSE=$(curl -s -X POST $BASE_URL/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@school.com","password":"admin123"}')

if [ $USE_JQ = true ]; then
    echo "$LOGIN_RESPONSE" | jq
    TOKEN=$(echo "$LOGIN_RESPONSE" | jq -r '.access_token')
else
    echo "$LOGIN_RESPONSE"
    # Extract token manually if jq not available
    TOKEN=$(echo "$LOGIN_RESPONSE" | grep -o '"access_token":"[^"]*' | cut -d'"' -f4)
fi

if [ -z "$TOKEN" ] || [ "$TOKEN" == "null" ]; then
    echo "❌ Login failed! Make sure:"
    echo "   - Server is running"
    echo "   - Admin user exists (run: go run scripts/seed_admin.go)"
    echo "   - Database is configured correctly"
    exit 1
fi

echo "✅ Login successful! Token saved."
echo ""

# Test 3: List Users (Protected Route)
echo "3️⃣  Testing List Users (Admin Only)..."
USERS_RESPONSE=$(curl -s -X GET $BASE_URL/users \
  -H "Authorization: Bearer $TOKEN")

if [ $USE_JQ = true ]; then
    echo "$USERS_RESPONSE" | jq
else
    echo "$USERS_RESPONSE"
fi
echo ""

# Test 4: Create User
echo "4️⃣  Testing Create User..."
CREATE_RESPONSE=$(curl -s -X POST $BASE_URL/users \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "email": "test@school.com",
    "phone": "+251911234567",
    "full_name": "Test User",
    "role": "teacher",
    "password": "test123"
  }')

if [ $USE_JQ = true ]; then
    echo "$CREATE_RESPONSE" | jq
else
    echo "$CREATE_RESPONSE"
fi
echo ""

# Test 5: Refresh Token
echo "5️⃣  Testing Refresh Token..."
REFRESH_TOKEN=$(echo "$LOGIN_RESPONSE" | jq -r '.refresh_token' 2>/dev/null || echo "")
if [ -z "$REFRESH_TOKEN" ] || [ "$REFRESH_TOKEN" == "null" ]; then
    REFRESH_TOKEN=$(echo "$LOGIN_RESPONSE" | grep -o '"refresh_token":"[^"]*' | cut -d'"' -f4)
fi

if [ -n "$REFRESH_TOKEN" ] && [ "$REFRESH_TOKEN" != "null" ]; then
    REFRESH_RESPONSE=$(curl -s -X POST $BASE_URL/auth/refresh \
      -H "Content-Type: application/json" \
      -d "{\"refresh_token\":\"$REFRESH_TOKEN\"}")
    
    if [ $USE_JQ = true ]; then
        echo "$REFRESH_RESPONSE" | jq
    else
        echo "$REFRESH_RESPONSE"
    fi
else
    echo "⚠️  Could not extract refresh token"
fi
echo ""

# Test 6: Test Invalid Credentials
echo "6️⃣  Testing Invalid Login (should fail)..."
INVALID_LOGIN=$(curl -s -X POST $BASE_URL/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"wrong@email.com","password":"wrong"}')

if [ $USE_JQ = true ]; then
    echo "$INVALID_LOGIN" | jq
else
    echo "$INVALID_LOGIN"
fi
echo ""

# Test 7: Test Unauthorized Access
echo "7️⃣  Testing Unauthorized Access (should fail)..."
UNAUTHORIZED=$(curl -s -X GET $BASE_URL/users)

if [ $USE_JQ = true ]; then
    echo "$UNAUTHORIZED" | jq
else
    echo "$UNAUTHORIZED"
fi
echo ""

echo "=========================================="
echo "✅ All tests completed!"
echo "=========================================="


