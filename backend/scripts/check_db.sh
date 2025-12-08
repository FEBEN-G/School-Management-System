#!/bin/bash

# Database Connection Checker and Setup Helper

echo "=========================================="
echo "Database Setup Helper"
echo "=========================================="
echo ""

# Check if PostgreSQL is running
echo "1️⃣  Checking PostgreSQL status..."
if command -v pg_isready &> /dev/null; then
    if pg_isready -h localhost -p 5432 &> /dev/null; then
        echo "✅ PostgreSQL is running"
    else
        echo "❌ PostgreSQL is not running"
        echo "   Start it with: sudo systemctl start postgresql"
        exit 1
    fi
else
    echo "⚠️  pg_isready not found, skipping check"
fi
echo ""

# Check if database exists
echo "2️⃣  Checking if database exists..."
if sudo -u postgres psql -lqt | cut -d \| -f 1 | grep -qw school_management; then
    echo "✅ Database 'school_management' exists"
else
    echo "❌ Database 'school_management' does not exist"
    read -p "   Create it now? (y/n) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        sudo -u postgres createdb school_management
        echo "✅ Database created"
    else
        echo "   Run: sudo -u postgres createdb school_management"
        exit 1
    fi
fi
echo ""

# Test connection
echo "3️⃣  Testing connection..."
read -p "   Enter PostgreSQL password for user 'postgres': " -s PASSWORD
echo ""

export PGPASSWORD="$PASSWORD"
if psql -h localhost -U postgres -d school_management -c "SELECT 1;" &> /dev/null; then
    echo "✅ Connection successful!"
    echo ""
    echo "=========================================="
    echo "Create .env file with these settings:"
    echo "=========================================="
    echo "DB_HOST=localhost"
    echo "DB_PORT=5432"
    echo "DB_USER=postgres"
    echo "DB_PASSWORD=$PASSWORD"
    echo "DB_NAME=school_management"
    echo "DB_SSLMODE=disable"
    echo ""
    echo "JWT_SECRET=$(openssl rand -hex 32)"
    echo "JWT_EXPIRY=3600"
    echo "REFRESH_TOKEN_EXPIRY=604800"
    echo ""
    echo "PORT=8080"
    echo "GIN_MODE=debug"
    echo ""
else
    echo "❌ Connection failed!"
    echo ""
    echo "Possible issues:"
    echo "  1. Wrong password"
    echo "  2. PostgreSQL not configured for password auth"
    echo "  3. Check pg_hba.conf settings"
    echo ""
    echo "Try resetting password:"
    echo "  sudo -u postgres psql"
    echo "  ALTER USER postgres PASSWORD 'new_password';"
fi

unset PGPASSWORD


