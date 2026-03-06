# Setup Guide - GitHub Streaming Backup & Restore

This guide will walk you through setting up and using the GitHub Streaming Backup & Restore tool.

## Table of Contents

1. [GitHub App Setup](#github-app-setup)
2. [Installation](#installation)
3. [Configuration](#configuration)
4. [First Run](#first-run)
5. [Advanced Usage](#advanced-usage)
6. [Troubleshooting](#troubleshooting)

---

## GitHub App Setup

### Step 1: Create a GitHub App

1. **Navigate to GitHub App Settings**
   - For Organization: `https://github.com/organizations/YOUR_ORG/settings/apps`
   - For Personal: `https://github.com/settings/apps`

2. **Click "New GitHub App"**

3. **Configure Basic Information**
   - **GitHub App name**: `GitHub-Backup-Restore-Tool` (or your preferred name)
   - **Homepage URL**: `https://github.com/YOUR_ORG` (your organization URL)
   - **Webhook**: Uncheck "Active" (not needed for this app)

4. **Set Repository Permissions**
   
   Navigate to "Permissions" section and set:
   
   | Permission | Access Level | Purpose |
   |------------|--------------|---------|
   | Contents | Read and write | Read source repo, write to target repo |
   | Metadata | Read-only | Access repo metadata |

5. **Where can this GitHub App be installed?**
   - Select "Any account" if you want to use across organizations
   - Select "Only on this account" for single organization use

6. **Create the App**
   - Click "Create GitHub App"

### Step 2: Generate Private Key

1. After creating the app, scroll down to "Private keys"
2. Click "Generate a private key"
3. A `.pem` file will download automatically
4. **IMPORTANT**: Save this file securely - you cannot download it again
5. Move the file to your project directory (e.g., `private-key.pem`)

### Step 3: Note Your App ID

1. On the app settings page, find "App ID" near the top
2. Copy this number (e.g., `123456`)
3. You'll need this for configuration

### Step 4: Install the App

1. Click "Install App" in the left sidebar
2. Select the organization where you want to install it
3. Choose:
   - **All repositories** (if you want to backup any repo), or
   - **Only select repositories** (choose specific repos)
4. Click "Install"

### Step 5: Get Installation ID

After installation, you'll be redirected to a URL like:
```
https://github.com/settings/installations/12345678
```

The number at the end (`12345678`) is your **Installation ID**.

Alternatively, you can get it via API:
```bash
curl -H "Authorization: Bearer YOUR_JWT_TOKEN" \
     https://api.github.com/app/installations
```

---

## Installation

### Prerequisites

1. **Install Go 1.22+**
   - Download from: https://go.dev/dl/
   - Verify: `go version`

2. **Install Git**
   - Windows: https://git-scm.com/download/win
   - Mac: `brew install git`
   - Linux: `sudo apt-get install git` or `sudo yum install git`
   - Verify: `git --version`

### Clone or Download the Project

```bash
git clone <repository-url>
cd github-streaming-backup-restore
```

### Install Dependencies

```bash
go mod download
```

---

## Configuration

### Step 1: Create .env File

Copy the example configuration:

```bash
# On Windows
copy .env.example .env

# On Linux/Mac
cp .env.example .env
```

### Step 2: Edit Configuration

Open `.env` in your text editor and fill in your values:

```bash
# ===========================================
# REQUIRED: GitHub App Configuration
# ===========================================

# Your GitHub App ID (found on app settings page)
GITHUB_APP_ID=123456

# Installation ID (from the installation URL)
GITHUB_INSTALLATION_ID=987654

# Path to your private key file
GITHUB_PRIVATE_KEY_PATH=./private-key.pem

# ===========================================
# REQUIRED: Source Repository (to backup)
# ===========================================

# Owner (organization or user)
SOURCE_OWNER=my-org

# Repository name
SOURCE_REPO=my-repo

# ===========================================
# REQUIRED: Target Repository (destination)
# ===========================================

# Target organization (where backup will be created)
TARGET_ORG=backup-org

# Name for the restored repository
TARGET_REPO=my-repo-backup

# ===========================================
# OPTIONAL: Backup Configuration
# ===========================================

# Backup all branches and tags (true) or just main/master (false)
BACKUP_ALL_REFS=true

# ===========================================
# OPTIONAL: File Configuration
# ===========================================

# Name of the packfile to create
PACK_FILE_NAME=backup.pack

# Directory for temporary restore files
RESTORE_DIR=restore.git

# ===========================================
# OPTIONAL: Behavior Configuration
# ===========================================

# Cleanup temporary files after completion (true/false)
CLEANUP_AFTER=true
```

### Step 3: Secure Your Private Key

Ensure your private key has proper permissions:

```bash
# On Linux/Mac
chmod 600 private-key.pem

# On Windows (PowerShell)
icacls private-key.pem /inheritance:r /grant:r "$($env:USERNAME):(R)"
```

---

## First Run

### Option 1: Use Helper Scripts (Recommended)

#### On Windows:
```cmd
run.bat
```

#### On Linux/Mac:
```bash
chmod +x run.sh
./run.sh
```

### Option 2: Manual Environment Setup

#### On Windows (PowerShell):
```powershell
Get-Content .env | ForEach-Object {
    if ($_ -match '^([^=]+)=(.*)$') {
        [Environment]::SetEnvironmentVariable($matches[1], $matches[2], 'Process')
    }
}
go run main.go
```

#### On Linux/Mac:
```bash
export $(cat .env | xargs)
go run main.go
```

### Expected Output

If everything is configured correctly, you should see:

```
Generating GitHub App installation token...
✓ Installation token generated successfully

=== Phase 1: Streaming Backup ===
Fetching repository: my-org/my-repo
Found 3 refs to backup
  - refs/heads/main
  - refs/heads/develop
  - refs/tags/v1.0.0
Streaming packfile...
Downloading packfile  █████████████████  5.2 MB
Downloaded 5234567 bytes
✓ Backup completed successfully

=== Verifying Packfile ===
Packfile size: 5234567 bytes (4.99 MB)
SHA-256: abc123...
✓ Packfile verified

=== Phase 2: Creating Target Repository ===
✓ Repository backup-org/my-repo-backup created successfully

=== Phase 3: Restoring to Target Repository ===
Initializing bare repository...
Unpacking packfile...
Adding remote...
Pushing to target repository...
✓ Restore completed successfully

=== Cleanup ===
Removed backup.pack
Removed restore.git
✓ Cleanup completed

🎉 SUCCESS: Streaming backup and restore completed!
```

---

## Advanced Usage

### Build Standalone Binary

```bash
# Build for current OS
go build -o github-backup-restore main.go

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o github-backup-restore.exe main.go

# Build for Linux
GOOS=linux GOARCH=amd64 go build -o github-backup-restore main.go

# Build for Mac (Intel)
GOOS=darwin GOARCH=amd64 go build -o github-backup-restore main.go

# Build for Mac (Apple Silicon)
GOOS=darwin GOARCH=arm64 go build -o github-backup-restore main.go
```

### Backup Only (Keep Packfile)

Set `CLEANUP_AFTER=false` in `.env`:

```bash
CLEANUP_AFTER=false
```

This will keep `backup.pack` and `restore.git` after completion.

### Backup Single Branch

Set `BACKUP_ALL_REFS=false` in `.env`:

```bash
BACKUP_ALL_REFS=false
```

This will only backup the main or master branch.

### Automated Backups with Cron

#### Linux Cron Example:

```bash
# Edit crontab
crontab -e

# Add daily backup at 2 AM
0 2 * * * cd /path/to/github-streaming-backup-restore && /bin/bash run.sh >> backup.log 2>&1
```

#### Windows Task Scheduler:

1. Open Task Scheduler
2. Create Basic Task
3. Set trigger (e.g., daily at 2 AM)
4. Action: Start a program
   - Program: `C:\path\to\run.bat`
   - Start in: `C:\path\to\github-streaming-backup-restore`

### Docker Deployment

Create `Dockerfile`:

```dockerfile
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o github-backup-restore main.go

FROM alpine:latest
RUN apk add --no-cache git ca-certificates

WORKDIR /app
COPY --from=builder /app/github-backup-restore .

ENTRYPOINT ["./github-backup-restore"]
```

Build and run:

```bash
# Build image
docker build -t github-backup-restore .

# Run with environment file
docker run --env-file .env github-backup-restore

# Run with individual env vars
docker run \
  -e GITHUB_APP_ID=123456 \
  -e GITHUB_INSTALLATION_ID=987654 \
  -e GITHUB_PRIVATE_KEY_PATH=/keys/private-key.pem \
  -e SOURCE_OWNER=my-org \
  -e SOURCE_REPO=my-repo \
  -e TARGET_ORG=backup-org \
  -e TARGET_REPO=my-repo-backup \
  -v $(pwd)/private-key.pem:/keys/private-key.pem:ro \
  github-backup-restore
```

---

## Troubleshooting

### Error: "GITHUB_APP_ID is required"

**Cause**: Environment variables not loaded.

**Solution**:
1. Ensure `.env` file exists
2. Use the provided scripts (`run.bat` or `run.sh`)
3. Or manually export variables before running

### Error: "failed to read private key"

**Cause**: Private key file not found or inaccessible.

**Solutions**:
1. Check `GITHUB_PRIVATE_KEY_PATH` in `.env`
2. Ensure the file exists: `ls -la private-key.pem`
3. Check file permissions
4. Use absolute path if relative path doesn't work

### Error: "failed to parse private key"

**Cause**: Invalid or corrupted private key file.

**Solutions**:
1. Re-download private key from GitHub App settings
2. Ensure file is not corrupted (should start with `-----BEGIN RSA PRIVATE KEY-----`)
3. Check for extra whitespace or characters

### Error: "failed to get installation token: 401"

**Cause**: Invalid GitHub App credentials.

**Solutions**:
1. Verify `GITHUB_APP_ID` is correct
2. Ensure private key matches the GitHub App
3. Check that JWT generation is working
4. Verify app is not suspended

### Error: "Neither 'main' nor 'master' branch found"

**Cause**: Repository uses different default branch name.

**Solutions**:
1. Set `BACKUP_ALL_REFS=true` in `.env`
2. This will backup all branches regardless of name

### Error: "failed to create repository: name already exists"

**Cause**: Target repository already exists.

**Solutions**:
1. Choose a different `TARGET_REPO` name
2. Delete the existing repository first
3. The tool will attempt to push to existing repo (warning shown)

### Error: "failed to push: authentication failed"

**Cause**: Token expired or insufficient permissions.

**Solutions**:
1. Tokens expire after 1 hour - run the tool again
2. Check GitHub App has write permissions
3. Verify app is installed on target organization
4. Check if repo is archived (can't push to archived repos)

### Performance Issues / Slow Downloads

**Solutions**:
1. Check network connection
2. Large repositories take time (this is normal)
3. Progress bar shows download speed
4. Consider running on server with better network

### "PACK" Signature Not Found

**Cause**: Repository might be empty or network interruption.

**Solutions**:
1. Verify source repository has commits
2. Check network stability
3. Try again - might be temporary GitHub API issue

---

## Getting Help

### Enable Debug Logging

To see more detailed output, modify `main.go` temporarily:

```go
// Add at the start of main()
log.SetFlags(log.LstdFlags | log.Lshortfile)
```

### Verify GitHub App Configuration

Test your GitHub App credentials:

```bash
# Generate JWT and test installation token
go run main.go
# Check the first few lines of output
```

### Check GitHub App Installation

Visit: `https://github.com/organizations/YOUR_ORG/settings/installations`

Ensure your app is installed and has access to the repositories.

### Common Checklist

- [ ] Go 1.22+ installed (`go version`)
- [ ] Git installed (`git --version`)
- [ ] `.env` file exists and configured
- [ ] Private key file exists and readable
- [ ] GitHub App created with correct permissions
- [ ] GitHub App installed on organization
- [ ] Source repository exists and accessible
- [ ] Target organization exists and accessible

---

## Next Steps

Once you have the basic setup working:

1. **Automate backups** using cron or Task Scheduler
2. **Store packfiles** in secure location (S3, Azure Blob, etc.)
3. **Set up monitoring** to alert on failures
4. **Test restoration** to verify backup integrity
5. **Document** your backup procedures
6. **Rotate** GitHub App private keys regularly

---

## Security Reminders

⚠️ **NEVER commit to version control:**
- `.env` file
- `private-key.pem` or any `.pem` files
- `backup.pack` files

✅ **Always:**
- Keep private keys secure
- Use `.gitignore` to exclude sensitive files
- Rotate credentials regularly
- Use secrets management in production
- Limit GitHub App permissions to minimum required

---

For more information, see the main [README.md](README.md).
