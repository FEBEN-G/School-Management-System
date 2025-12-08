#!/bin/bash

# Automated Database Authentication Fix Script

echo "=========================================="
echo "PostgreSQL Authentication Fix"
echo "=========================================="
echo ""

# Check if running as root or with sudo
if [ "$EUID" -ne 0 ]; then 
    echo "This script needs sudo privileges. Running with sudo..."
    exec sudo bash "$0" "$@"
fi

echo "Step 1: Setting postgres user password to 'postgres'..."
sudo -u postgres psql -c "ALTER USER postgres WITH PASSWORD 'postgres';" 2>/dev/null
if [ $? -eq 0 ]; then
    echo "✅ Password set successfully"
else
    echo "⚠️  Could not set password (might already be set)"
fi
echo ""

echo "Step 2: Finding pg_hba.conf file..."
PG_HBA=$(find /etc/postgresql -name pg_hba.conf 2>/dev/null | head -1)
if [ -z "$PG_HBA" ]; then
    echo "❌ Could not find pg_hba.conf"
    echo "   Please locate it manually and update authentication method"
    exit 1
fi

echo "✅ Found: $PG_HBA"
echo ""

echo "Step 3: Backing up pg_hba.conf..."
cp "$PG_HBA" "${PG_HBA}.backup.$(date +%Y%m%d_%H%M%S)"
echo "✅ Backup created"
echo ""

echo "Step 4: Updating authentication method to md5..."
# Update local connections
sed -i 's/^local\s\+all\s\+all\s\+peer$/local   all             all                                     md5/' "$PG_HBA"
sed -i 's/^local\s\+all\s\+all\s\+ident$/local   all             all                                     md5/' "$PG_HBA"

# Update host connections for IPv4
sed -i 's/^host\s\+all\s\+all\s\+127\.0\.0\.1\/32\s\+ident$/host    all             all             127.0.0.1\/32            md5/' "$PG_HBA"
sed -i 's/^host\s\+all\s\+all\s\+127\.0\.0\.1\/32\s\+peer$/host    all             all             127.0.0.1\/32            md5/' "$PG_HBA"

echo "✅ Authentication method updated"
echo ""

echo "Step 5: Restarting PostgreSQL..."
systemctl restart postgresql
if [ $? -eq 0 ]; then
    echo "✅ PostgreSQL restarted"
else
    echo "⚠️  Could not restart PostgreSQL. Try manually: sudo systemctl restart postgresql"
fi
echo ""

echo "Step 6: Testing connection..."
sleep 2
export PGPASSWORD='postgres'
if psql -h localhost -U postgres -d school_management -c "SELECT 1;" &> /dev/null; then
    echo "✅ Connection test successful!"
    unset PGPASSWORD
    echo ""
    echo "=========================================="
    echo "Creating .env file..."
    echo "=========================================="
    
    cd "/home/feben/Documents/School managemnt system/school-management-system/backend"
    
    # Generate JWT secret
    JWT_SECRET=$(openssl rand -hex 32 2>/dev/null || echo "change-me-to-a-random-32-char-secret-key")
    
    cat > .env << EOF
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=school_management
DB_SSLMODE=disable

# JWT Configuration
JWT_SECRET=$JWT_SECRET
JWT_EXPIRY=3600
REFRESH_TOKEN_EXPIRY=604800

# Server Configuration
PORT=8080
GIN_MODE=debug
EOF
    
    echo "✅ .env file created with:"
    echo "   DB_USER=postgres"
    echo "   DB_PASSWORD=postgres"
    echo "   JWT_SECRET=(randomly generated)"
    echo ""
    echo "=========================================="
    echo "✅ Setup Complete!"
    echo "=========================================="
    echo ""
    echo "Next steps:"
    echo "  1. Start server: go run cmd/server/main.go"
    echo "  2. Create admin: go run scripts/seed_admin.go"
    echo "  3. Test API: ./test_api.sh"
else
    echo "❌ Connection test failed"
    echo ""
    echo "Manual steps:"
    echo "  1. Check pg_hba.conf: $PG_HBA"
    echo "  2. Ensure it has 'md5' for local/host connections"
    echo "  3. Restart PostgreSQL: sudo systemctl restart postgresql"
    echo "  4. Test: psql -h localhost -U postgres -d school_management"
fi

unset PGPASSWORD


