# Quick Reference - GitHub Streaming Backup & Restore

## Quick Start

```bash
# 1. Setup
cp .env.example .env
# Edit .env with your values

# 2. Run (Windows)
run.bat

# 2. Run (Linux/Mac)
chmod +x run.sh
./run.sh
```

## Environment Variables (Required)

```bash
GITHUB_APP_ID=123456                          # Your GitHub App ID
GITHUB_INSTALLATION_ID=987654                  # Installation ID
GITHUB_PRIVATE_KEY_PATH=./private-key.pem     # Path to private key
SOURCE_OWNER=source-org                        # Source repo owner
SOURCE_REPO=repo-name                          # Source repo name
TARGET_ORG=target-org                          # Target organization
TARGET_REPO=backup-repo                        # Target repo name
```

## Common Commands

```bash
# Install dependencies
go mod download

# Run with auto-loaded env
./run.sh                 # Linux/Mac
run.bat                  # Windows

# Build binary
go build -o github-backup-restore main.go

# Run binary (after setting env vars)
./github-backup-restore

# Test configuration
go run main.go
```

## Configuration Options

| Variable | Default | Description |
|----------|---------|-------------|
| `BACKUP_ALL_REFS` | `true` | Backup all branches/tags |
| `PACK_FILE_NAME` | `backup.pack` | Packfile output name |
| `RESTORE_DIR` | `restore.git` | Temp restore directory |
| `CLEANUP_AFTER` | `true` | Remove temp files after |

## Manual Environment Setup

### Windows (PowerShell)
```powershell
Get-Content .env | ForEach-Object {
    if ($_ -match '^([^=]+)=(.*)$') {
        [Environment]::SetEnvironmentVariable($matches[1], $matches[2], 'Process')
    }
}
go run main.go
```

### Windows (CMD)
```cmd
for /f "tokens=*" %i in (.env) do set %i
go run main.go
```

### Linux/Mac (Bash)
```bash
export $(cat .env | xargs)
go run main.go
```

## Troubleshooting Quick Fixes

```bash
# Error: "command not found: go"
# Install Go from https://go.dev/dl/

# Error: "command not found: git"
# Install Git from https://git-scm.com/

# Error: "GITHUB_APP_ID is required"
# Use run.sh/run.bat or manually export variables

# Error: "failed to read private key"
# Check path: ls -la ./private-key.pem
# Fix permissions: chmod 600 private-key.pem

# Error: "failed to get installation token"
# Verify GITHUB_APP_ID and GITHUB_INSTALLATION_ID
# Check private key matches the GitHub App

# Error: "Neither main nor master branch found"
# Set BACKUP_ALL_REFS=true in .env

# Error: "repository already exists"
# Change TARGET_REPO name or delete existing repo
```

## Expected Output

```
Generating GitHub App installation token...
✓ Installation token generated successfully

=== Phase 1: Streaming Backup ===
Fetching repository: org/repo
Found X refs to backup
Streaming packfile...
Downloaded XXXXX bytes
✓ Backup completed successfully

=== Verifying Packfile ===
✓ Packfile verified

=== Phase 2: Creating Target Repository ===
✓ Repository created successfully

=== Phase 3: Restoring to Target Repository ===
✓ Restore completed successfully

=== Cleanup ===
✓ Cleanup completed

🎉 SUCCESS!
```

## File Structure

```
github-streaming-backup-restore/
├── main.go                 # Main application
├── go.mod                  # Go dependencies
├── go.sum                  # Dependency checksums
├── .env                    # Your configuration (don't commit!)
├── .env.example            # Example configuration
├── .gitignore              # Git ignore rules
├── private-key.pem         # GitHub App private key (don't commit!)
├── README.md               # Full documentation
├── SETUP_GUIDE.md          # Detailed setup instructions
├── QUICK_REFERENCE.md      # This file
├── run.sh                  # Linux/Mac runner script
└── run.bat                 # Windows runner script
```

## Build for Different Platforms

```bash
# Current OS
go build -o github-backup-restore main.go

# Windows 64-bit
GOOS=windows GOARCH=amd64 go build -o github-backup-restore.exe

# Linux 64-bit
GOOS=linux GOARCH=amd64 go build -o github-backup-restore

# macOS Intel
GOOS=darwin GOARCH=amd64 go build -o github-backup-restore

# macOS Apple Silicon
GOOS=darwin GOARCH=arm64 go build -o github-backup-restore
```

## Docker Quick Commands

```bash
# Build
docker build -t github-backup-restore .

# Run with .env file
docker run --env-file .env github-backup-restore

# Run with volume for private key
docker run --env-file .env \
  -v $(pwd)/private-key.pem:/app/private-key.pem:ro \
  github-backup-restore
```

## Security Checklist

- [ ] Never commit `.env` to version control
- [ ] Never commit `private-key.pem` to version control
- [ ] Keep `backup.pack` files secure
- [ ] Use `.gitignore` (provided)
- [ ] Set proper file permissions on private key
- [ ] Rotate GitHub App private keys regularly
- [ ] Use minimal GitHub App permissions
- [ ] Store backups in secure location

## Getting Help

1. Check [SETUP_GUIDE.md](SETUP_GUIDE.md) for detailed instructions
2. Check [README.md](README.md) for full documentation
3. Enable debug mode: Add `log.SetFlags(log.LstdFlags | log.Lshortfile)` in main()
4. Verify GitHub App: https://github.com/organizations/YOUR_ORG/settings/installations
5. Test credentials with a simple run first

## Important Notes

- ⏱️ Installation tokens expire after 1 hour (automatically regenerated each run)
- 📦 Packfile contains entire repository history
- 🔄 `--mirror` push includes all refs (branches, tags)
- 🧹 Cleanup removes temporary files (configurable)
- 📊 Progress bar shows real-time download speed
- ✅ SHA-256 checksum verifies packfile integrity

## Quick Tips

💡 **First time setup**: Follow [SETUP_GUIDE.md](SETUP_GUIDE.md) step-by-step

💡 **Testing**: Use a small repository first to verify setup

💡 **Automation**: Use cron (Linux/Mac) or Task Scheduler (Windows)

💡 **Large repos**: Be patient, progress bar shows download speed

💡 **Token errors**: Usually means GitHub App config is wrong

💡 **Keep packfiles**: Set `CLEANUP_AFTER=false` to preserve backups

---

For complete documentation, see [README.md](README.md)
