# Troubleshooting GitHub Push

## Current Issue: 403 Permission Denied

The push is failing with a 403 error. Here are the steps to fix it:

### Step 1: Verify Token Permissions

1. Go to: https://github.com/settings/tokens
2. Find your token (or create a new one)
3. Make sure it has these scopes checked:
   - ✅ **repo** (Full control of private repositories)
     - This includes: repo:status, repo_deployment, public_repo, repo:invite, security_events

### Step 2: Verify Repository Access

1. Go to: https://github.com/FEBEN-G/School-Management-System
2. Make sure you have write access to the repository
3. If the repository doesn't exist, create it first on GitHub

### Step 3: Try Manual Push

Run the push script:
```bash
cd "/home/feben/Documents/School managemnt system/school-management-system"
./push-with-token.sh
```

### Step 4: Alternative - Use GitHub CLI

If token authentication continues to fail, use GitHub CLI:

```bash
# Install GitHub CLI if not installed
# Then authenticate:
gh auth login

# Push
git push -u origin main
git push origin v0.1.0-phase1
```

### Step 5: Create Repository if Missing

If the repository doesn't exist on GitHub:

1. Go to: https://github.com/new
2. Repository name: `School-Management-System`
3. Make it Public or Private
4. **Don't** initialize with README, .gitignore, or license
5. Click "Create repository"
6. Then try pushing again

### Step 6: Verify Token Format

Make sure your token:
- Starts with `github_pat_`
- Is the complete token (not truncated)
- Was copied correctly (no extra spaces)

### Manual Push Commands

If you prefer to push manually:

```bash
cd "/home/feben/Documents/School managemnt system/school-management-system"

# Set remote with token
git remote set-url origin https://FEBEN-G:YOUR_TOKEN@github.com/FEBEN-G/School-Management-System.git

# Push
git push -u origin main
git push origin v0.1.0-phase1

# Reset remote (remove token)
git remote set-url origin https://github.com/FEBEN-G/School-Management-System.git
```

## Still Having Issues?

1. **Check token expiration**: Tokens can expire. Create a new one if needed.
2. **Check repository visibility**: Make sure you have access to the repository.
3. **Try SSH instead**: Set up SSH keys and use SSH URL instead of HTTPS.



