# Fix Database Authentication - Step by Step

## Problem
PostgreSQL connection is failing with password authentication. This is common on Linux where PostgreSQL uses "peer" authentication for local connections.

## Solution Options

### Option 1: Use Peer Authentication (Easiest - No Password)

This works if you're running the app as the same user that owns PostgreSQL.

**Step 1: Check your PostgreSQL authentication method**
```bash
sudo cat /etc/postgresql/*/main/pg_hba.conf | grep -v "^#" | grep -v "^$"
```

Look for lines like:
```
local   all             all                                     peer
host    all             all             127.0.0.1/32            md5
```

**Step 2: Connect without password to set it up**
```bash
sudo -u postgres psql
```

**Step 3: In psql, set a password for postgres user (or use no password)**
```sql
ALTER USER postgres PASSWORD 'postgres';
\q
```

**Step 4: Update pg_hba.conf to allow password auth**
```bash
sudo nano /etc/postgresql/*/main/pg_hba.conf
```

Find the line:
```
local   all             all                                     peer
```

Change it to:
```
local   all             all                                     md5
```

Or for host connections:
```
host    all             all             127.0.0.1/32            md5
```

**Step 5: Restart PostgreSQL**
```bash
sudo systemctl restart postgresql
```

**Step 6: Test connection**
```bash
psql -h localhost -U postgres -d school_management
# Enter password: postgres
```

### Option 2: Use Your System User (Recommended for Development)

**Step 1: Create a PostgreSQL user matching your system username**
```bash
sudo -u postgres psql
```

In psql:
```sql
CREATE USER feben WITH PASSWORD 'your_password';
ALTER USER feben CREATEDB;
GRANT ALL PRIVILEGES ON DATABASE school_management TO feben;
\q
```

**Step 2: Update .env file**
```env
DB_USER=feben
DB_PASSWORD=your_password
```

### Option 3: Quick Fix - Use Default Password

**Step 1: Reset postgres password**
```bash
sudo -u postgres psql
```

In psql:
```sql
ALTER USER postgres WITH PASSWORD 'postgres';
\q
```

**Step 2: Update pg_hba.conf**
```bash
sudo sed -i 's/local   all             all                                     peer/local   all             all                                     md5/' /etc/postgresql/*/main/pg_hba.conf
sudo sed -i 's/host    all             all             127.0.0.1\/32            ident/host    all             all             127.0.0.1\/32            md5/' /etc/postgresql/*/main/pg_hba.conf
```

**Step 3: Restart PostgreSQL**
```bash
sudo systemctl restart postgresql
```

**Step 4: Create .env file**
```bash
cd "/home/feben/Documents/School managemnt system/school-management-system/backend"
cat > .env << EOF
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

**Step 5: Test**
```bash
psql -h localhost -U postgres -d school_management -c "SELECT 1;"
```

## Quick Automated Fix Script

Run this script to automatically fix the authentication:

```bash
cd "/home/feben/Documents/School managemnt system/school-management-system/backend"
./scripts/fix_db_auth.sh
```


