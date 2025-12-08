#!/bin/bash

# Phase 2 Commit and Push Script

cd "/home/feben/Documents/School managemnt system/school-management-system"

echo "=========================================="
echo "Phase 2: Authentication & User Management"
echo "=========================================="
echo ""

# Check if we're in the right directory
if [ ! -f "backend/go.mod" ]; then
    echo "Error: Please run this script from the school-management-system directory"
    exit 1
fi

# Show what will be committed
echo "Files to be committed:"
git status --short | head -20
echo ""

# Confirm
read -p "Do you want to commit and push Phase 2? (y/n) " -n 1 -r
echo ""
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "Commit cancelled."
    exit 0
fi

# Stage all changes
echo "Staging all changes..."
git add -A

# Commit
echo "Creating commit..."
git commit -m "Phase 2: Authentication & User Management

✅ Authentication Module
- Implemented JWT-based login (POST /api/v1/auth/login)
- Token refresh endpoint (POST /api/v1/auth/refresh)
- Logout endpoint (POST /api/v1/auth/logout)
- RBAC middleware with role-based access control

✅ User Management Module
- List users endpoint (GET /api/v1/users) - admin only
- Create user endpoint (POST /api/v1/users) - admin only
- Password hashing with bcrypt
- User model with GORM

✅ Database Integration
- PostgreSQL connection with GORM
- Auto-migration for users table
- Database utilities and helpers

✅ Security Features
- JWT token generation and validation
- Password hashing and verification
- Role-based access control middleware
- Configurable token TTL

✅ Testing & Documentation
- Unit tests for auth utilities
- API testing scripts
- Database setup guides
- Admin seeder script
- Comprehensive testing documentation

✅ Configuration
- Environment-based configuration
- Database connection setup
- JWT secret management

Dependencies added:
- gorm.io/gorm
- gorm.io/driver/postgres
- github.com/golang-jwt/jwt/v5
- golang.org/x/crypto

Phase 2 Status: COMPLETE ✅"

if [ $? -ne 0 ]; then
    echo "❌ Commit failed!"
    exit 1
fi

echo "✅ Commit created successfully!"
echo ""

# Create tag
echo "Creating release tag..."
git tag -a v0.2.0-phase2 -m "Phase 2: Authentication & User Management - Complete"
echo "✅ Tag v0.2.0-phase2 created"
echo ""

# Push
echo "Pushing to GitHub..."
read -p "Push to GitHub now? (y/n) " -n 1 -r
echo ""
if [[ $REPLY =~ ^[Yy]$ ]]; then
    git push -u origin main
    if [ $? -eq 0 ]; then
        echo "✅ Code pushed successfully!"
        git push origin v0.2.0-phase2
        if [ $? -eq 0 ]; then
            echo "✅ Tag pushed successfully!"
        fi
    else
        echo "❌ Push failed. You may need to authenticate."
        echo "   Use: git push -u origin main"
        echo "   Then: git push origin v0.2.0-phase2"
    fi
else
    echo "Skipping push. Run manually:"
    echo "  git push -u origin main"
    echo "  git push origin v0.2.0-phase2"
fi

echo ""
echo "=========================================="
echo "Phase 2 Complete! 🎉"
echo "=========================================="


