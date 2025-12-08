# Quick Fix - Database Authentication

## Run This Command

```bash
cd "/home/feben/Documents/School managemnt system/school-management-system/backend"
sudo ./scripts/fix_db_auth.sh
```

This script will:
1. ✅ Set postgres password to 'postgres'
2. ✅ Update PostgreSQL config to use password authentication
3. ✅ Restart PostgreSQL
4. ✅ Test the connection
5. ✅ Create .env file automatically

## Manual Steps (if script doesn't work)

### Step 1: Set PostgreSQL Password
```bash
sudo -u postgres psql
```
Then in psql:
```sql
ALTER USER postgres WITH PASSWORD 'postgres';
\q
```

### Step 2: Update Authentication Config
```bash
sudo nano /etc/postgresql/*/main/pg_hba.conf
```

Find these lines and change `peer` or `ident` to `md5`:
```
local   all             all                                     md5
host    all             all             127.0.0.1/32            md5
```

### Step 3: Restart PostgreSQL
```bash
sudo systemctl restart postgresql
```

### Step 4: Create .env File
```bash
cd "/home/feben/Documents/School managemnt system/school-management-system/backend"
cat > .env << 'EOF'
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=school_management
DB_SSLMODE=disable

JWT_SECRET=$(openssl rand -hex 32)
JWT_EXPIRY=3600
REFRESH_TOKEN_EXPIRY=604800

PORT=8080
GIN_MODE=debug
EOF
```

### Step 5: Test Connection
```bash
psql -h localhost -U postgres -d school_management -c "SELECT 1;"
# Password: postgres
```

### Step 6: Run Your Application
```bash
go run cmd/server/main.go
```


