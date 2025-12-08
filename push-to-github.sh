#!/bin/bash

# Script to push Phase 1 to GitHub
# Make sure you're authenticated before running this

echo "=== School Management System - Phase 1 Push ==="
echo ""
echo "Repository: https://github.com/FEBEN-G/School-Management-System.git"
echo ""

# Check if we're in the right directory
if [ ! -f "backend/go.mod" ]; then
    echo "Error: Please run this script from the school-management-system directory"
    exit 1
fi

# Show current status
echo "=== Current Status ==="
git status --short
echo ""

# Show commits to push
echo "=== Commits to Push ==="
git log --oneline origin/main..HEAD 2>/dev/null || git log --oneline -7
echo ""

# Confirm
read -p "Do you want to push to GitHub? (y/n) " -n 1 -r
echo ""
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "Push cancelled."
    exit 0
fi

# Push main branch
echo ""
echo "=== Pushing main branch ==="
git push -u origin main

if [ $? -eq 0 ]; then
    echo ""
    echo "✅ Successfully pushed main branch!"
    
    # Push tag
    echo ""
    echo "=== Pushing release tag ==="
    git push origin v0.1.0-phase1
    
    if [ $? -eq 0 ]; then
        echo ""
        echo "✅ Successfully pushed tag v0.1.0-phase1!"
        echo ""
        echo "🎉 Phase 1 is now on GitHub!"
        echo "Visit: https://github.com/FEBEN-G/School-Management-System"
    else
        echo "⚠️  Tag push failed, but main branch was pushed successfully"
    fi
else
    echo ""
    echo "❌ Push failed. You may need to:"
    echo "   1. Authenticate with GitHub (Personal Access Token)"
    echo "   2. Or use SSH: git remote set-url origin git@github.com:FEBEN-G/School-Management-System.git"
    echo ""
    echo "For Personal Access Token:"
    echo "   Visit: https://github.com/settings/tokens"
    echo "   Create token with 'repo' scope"
fi



