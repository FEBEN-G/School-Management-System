# Database Setup Guide

## Issue: Database Connection Failed

The error `password authentication failed for user "postgres"` means PostgreSQL credentials are incorrect or the database doesn't exist.

## Quick Fix Steps

### Step 1: Check PostgreSQL is Running
```bash
sudo systemctl status postgresql
# or
pg_isready
```

If not running, start it:
```bash
sudo systemctl start postgresql
```

### Step 2: Find Your PostgreSQL Password

**Option A: Try default password**
- Many installations use no password for local connections
- Try leaving password empty or use your system password

**Option B: Reset PostgreSQL password**
```bash
sudo -u postgres psql
```

Then in psql:
```sql
ALTER USER postgres PASSWORD 'your_new_password';
\q
```

**Option C: Check existing password**
- Check if you have a `.pgpass` file: `cat ~/.pgpass`
- Check PostgreSQL config: `sudo cat /etc/postgresql/*/main/pg_hba.conf`

### Step 3: Create the Database

```bash
# Connect to PostgreSQL
sudo -u postgres psql

# Create database
CREATE DATABASE school_management;

# Exit
\q
```

### Step 4: Create .env File

Copy the example and update with your credentials:
```bash
cd "/home/feben/Documents/School managemnt system/school-management-system/backend"
cp .env.example .env
```

Edit `.env` with your actual PostgreSQL password:
```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_actual_password_here
DB_NAME=school_management
DB_SSLMODE=disable

JWT_SECRET=your-secret-key-change-in-production-min-32-chars
JWT_EXPIRY=3600
REFRESH_TOKEN_EXPIRY=604800

PORT=8080
GIN_MODE=debug
```

### Step 5: Test Connection

```bash
# Test PostgreSQL connection
psql -h localhost -U postgres -d school_management

# If it works, you'll see a psql prompt
# Type \q to exit
```

### Step 6: Run the Application

```bash
cd "/home/feben/Documents/School managemnt system/school-management-system/backend"
go run cmd/server/main.go
```

If successful, you should see:
```
Server starting on port 8080
```

### Alternative: Use Docker PostgreSQL

If you prefer not to install PostgreSQL locally:

```bash
# Run PostgreSQL in Docker
docker run --name school-postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=school_management \
  -p 5432:5432 \
  -d postgres:14

# Then use these .env settings:
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=school_management
```

## Troubleshooting

### "database does not exist"
```bash
createdb -U postgres school_management
```

### "role does not exist"
```bash
sudo -u postgres createuser -s your_username
```

### "connection refused"
- Check PostgreSQL is running: `sudo systemctl status postgresql`
- Check port: `sudo netstat -tlnp | grep 5432`

### "permission denied"
- Check `pg_hba.conf` allows local connections
- Try using `sudo -u postgres` to run commands


