# Phase 2 API Testing Guide

This guide shows how to test the authentication and user management endpoints.

## Prerequisites

1. **Start the server:**
```bash
cd "/home/feben/Documents/School managemnt system/school-management-system/backend"
go run cmd/server/main.go
```

2. **Set environment variables** (create `.env` file in backend directory):
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=school_management
JWT_SECRET=your-secret-key-change-in-production
JWT_EXPIRY=3600
REFRESH_TOKEN_EXPIRY=604800
PORT=8080
```

3. **Ensure PostgreSQL is running** and the database exists:
```bash
createdb school_management  # if needed
```

## Testing Endpoints

### 1. Health Check
```bash
curl http://localhost:8080/health
```

Expected response:
```json
{
  "status": "ok",
  "service": "School Management System API",
  "version": "0.2.0"
}
```

### 2. Create First Admin User (via direct DB or script)

Since user creation requires admin auth, you'll need to create the first admin user. Options:

**Option A: Use a database seeder script** (recommended)
```bash
# Create a simple seeder
go run scripts/seed_admin.go
```

**Option B: Create user directly in database:**
```sql
-- Connect to PostgreSQL
psql -d school_management

-- Insert admin user (password: admin123)
-- Hash this password using: echo -n "admin123" | bcrypt (or use Go code)
INSERT INTO users (id, email, password_hash, full_name, role, is_active, created_at, updated_at)
VALUES (
  gen_random_uuid(),
  'admin@school.com',
  '$2a$10$YourHashedPasswordHere',  -- Replace with actual bcrypt hash
  'System Admin',
  'super_admin',
  true,
  now(),
  now()
);
```

**Option C: Temporarily remove auth middleware** to create first user, then re-enable it.

### 3. Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@school.com",
    "password": "admin123"
  }'
```

Expected response:
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "bearer"
}
```

**Save the access_token** for subsequent requests:
```bash
export TOKEN="your-access-token-here"
```

### 4. Create User (Admin Only)

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "email": "teacher@school.com",
    "phone": "+251911234567",
    "full_name": "John Teacher",
    "role": "teacher",
    "password": "password123"
  }'
```

Expected response:
```json
{
  "id": "uuid-here",
  "email": "teacher@school.com",
  "phone": "+251911234567",
  "full_name": "John Teacher",
  "role": "teacher",
  "is_active": true,
  "twofa_method": "",
  "created_at": "2025-12-04T...",
  "updated_at": "2025-12-04T..."
}
```

### 5. List Users (Admin Only)

```bash
curl -X GET http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer $TOKEN"
```

Expected response:
```json
[
  {
    "id": "...",
    "email": "admin@school.com",
    ...
  },
  {
    "id": "...",
    "email": "teacher@school.com",
    ...
  }
]
```

### 6. Refresh Token

```bash
curl -X POST http://localhost:8080/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "your-refresh-token-here"
  }'
```

Expected response:
```json
{
  "access_token": "new-access-token",
  "refresh_token": "same-refresh-token",
  "token_type": "bearer"
}
```

### 7. Logout

```bash
curl -X POST http://localhost:8080/api/v1/auth/logout \
  -H "Authorization: Bearer $TOKEN"
```

Expected response:
```json
{
  "message": "logged out"
}
```

## Test Scenarios

### Scenario 1: Invalid Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "wrong@email.com",
    "password": "wrongpass"
  }'
```

Expected: `401 Unauthorized` with `{"error": "invalid credentials"}`

### Scenario 2: Access Protected Route Without Token
```bash
curl -X GET http://localhost:8080/api/v1/users
```

Expected: `401 Unauthorized` with `{"error": "missing or invalid Authorization header"}`

### Scenario 3: Access Admin Route with Non-Admin Token
```bash
# Login as teacher
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"teacher@school.com","password":"password123"}' \
  | jq -r '.access_token')

# Try to access admin route
curl -X GET http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer $TOKEN"
```

Expected: `403 Forbidden` with `{"error": "insufficient permissions"}`

## Automated Test Script

Create `test_api.sh`:

```bash
#!/bin/bash

BASE_URL="http://localhost:8080/api/v1"

echo "=== Testing Health Check ==="
curl -s $BASE_URL/../health | jq

echo -e "\n=== Testing Login ==="
LOGIN_RESPONSE=$(curl -s -X POST $BASE_URL/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"admin@school.com","password":"admin123"}')

echo $LOGIN_RESPONSE | jq
TOKEN=$(echo $LOGIN_RESPONSE | jq -r '.access_token')

if [ "$TOKEN" == "null" ] || [ -z "$TOKEN" ]; then
  echo "Login failed!"
  exit 1
fi

echo -e "\n=== Testing List Users ==="
curl -s -X GET $BASE_URL/users \
  -H "Authorization: Bearer $TOKEN" | jq

echo -e "\n=== Testing Create User ==="
curl -s -X POST $BASE_URL/users \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "email": "test@school.com",
    "full_name": "Test User",
    "role": "student",
    "password": "test123"
  }' | jq

echo -e "\n=== All tests completed ==="
```

Make it executable and run:
```bash
chmod +x test_api.sh
./test_api.sh
```

## Using Postman or Insomnia

1. **Import Collection:**
   - Create a new collection "School Management API"
   - Base URL: `http://localhost:8080/api/v1`

2. **Endpoints to add:**
   - `POST /auth/login`
   - `POST /auth/refresh`
   - `POST /auth/logout`
   - `GET /users` (with auth header)
   - `POST /users` (with auth header)

3. **Set Environment Variables:**
   - `base_url`: `http://localhost:8080/api/v1`
   - `token`: (set after login)

4. **Use Collection Variables:**
   - After login, save `access_token` to `token` variable
   - Use `{{token}}` in Authorization header: `Bearer {{token}}`

## Troubleshooting

### Database Connection Error
- Check PostgreSQL is running: `pg_isready`
- Verify database exists: `psql -l | grep school_management`
- Check environment variables match your DB config

### JWT Secret Error
- Ensure `JWT_SECRET` is set in `.env`
- Secret should be at least 32 characters for security

### 401 Unauthorized on Login
- Verify user exists in database
- Check password hash matches (use `utils.HashPassword` to generate correct hash)
- Ensure `is_active = true` in database

### 403 Forbidden on Admin Routes
- Verify user role is `super_admin` or `school_admin`
- Check token contains correct role claim


