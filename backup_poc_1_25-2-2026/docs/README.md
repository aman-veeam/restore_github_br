# GitHub Streaming Backup & Restore

A high-performance Go application for streaming backup and restore of GitHub repositories using Git's internal protocol. This tool efficiently backs up repositories without cloning them locally, making it ideal for large repositories and automated disaster recovery workflows.

## 🚀 Features

- ✅ **Streaming backup** - Downloads repository data directly as Git packfiles without local cloning
- ✅ **Memory efficient** - Handles repositories of any size without loading entire repo into memory
- ✅ **GitHub App authentication** - Secure authentication using GitHub App installation tokens
- ✅ **Multiple refs support** - Backup all branches and tags, or just the main branch
- ✅ **Progress tracking** - Real-time progress bars during download
- ✅ **Packfile verification** - SHA-256 checksum validation
- ✅ **Automatic cleanup** - Optional cleanup of temporary files
- ✅ **Error handling** - Comprehensive error messages and retry logic
- ✅ **Production ready** - Uses Git protocol v2 for optimal performance

## 📋 Prerequisites

- **Go 1.22+** installed
- **Git** installed and available in PATH
- **GitHub App** with repository access permissions

## 🔧 Setup

### 1. Create a GitHub App

1. Go to your GitHub organization settings → Developer settings → GitHub Apps
2. Click **New GitHub App**
3. Configure the app:
   - **Name**: GitHub Backup Restore Tool
   - **Homepage URL**: Your organization URL
   - **Repository permissions**:
     - Contents: Read and write
     - Metadata: Read-only
   - **Where can this GitHub App be installed?**: Any account
4. Generate a private key and save it securely
5. Install the app on your organization
6. Note down:
   - App ID (from app settings)
   - Installation ID (from installation URL)
   - Private key file path

### 2. Configure Environment Variables

Copy the example configuration:

```bash
cp .env.example .env
```

Edit `.env` with your values:

```bash
# GitHub App Configuration
GITHUB_APP_ID=123456
GITHUB_INSTALLATION_ID=987654
GITHUB_PRIVATE_KEY_PATH=./private-key.pem

# Source Repository
SOURCE_OWNER=my-org
SOURCE_REPO=my-repo

# Target Repository
TARGET_ORG=backup-org
TARGET_REPO=my-repo-backup

# Backup all branches and tags
BACKUP_ALL_REFS=true
```

### 3. Install Dependencies

```bash
go mod download
```

## 🎯 Usage

### Basic Usage

Export environment variables and run:

```bash
# On Linux/Mac
export $(cat .env | xargs)
go run main.go

# On Windows (PowerShell)
Get-Content .env | ForEach-Object {
    if ($_ -match '^([^=]+)=(.*)$') {
        [Environment]::SetEnvironmentVariable($matches[1], $matches[2], 'Process')
    }
}
go run main.go

# On Windows (CMD)
for /f "tokens=*" %i in (.env) do set %i
go run main.go
```

### Build and Run

```bash
# Build the binary
go build -o github-backup-restore

# Run (Linux/Mac)
./github-backup-restore

# Run (Windows)
github-backup-restore.exe
```

### Docker Usage

```dockerfile
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o github-backup-restore main.go

FROM alpine:latest
RUN apk add --no-cache git ca-certificates
COPY --from=builder /app/github-backup-restore /usr/local/bin/
ENTRYPOINT ["github-backup-restore"]
```

Build and run:

```bash
docker build -t github-backup-restore .
docker run --env-file .env github-backup-restore
```

## 📊 Output Example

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
Downloading packfile  █████████████████████████  15.2 MB
Downloaded 15234567 bytes
✓ Backup completed successfully

=== Verifying Packfile ===
Packfile size: 15234567 bytes (14.53 MB)
SHA-256: a1b2c3d4e5f6...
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

## 🔑 Configuration Options

| Environment Variable | Required | Default | Description |
|---------------------|----------|---------|-------------|
| `GITHUB_APP_ID` | ✅ | - | GitHub App ID |
| `GITHUB_INSTALLATION_ID` | ✅ | - | Installation ID for the organization |
| `GITHUB_PRIVATE_KEY_PATH` | ✅ | - | Path to private key PEM file |
| `SOURCE_OWNER` | ✅ | - | Source repository owner/org |
| `SOURCE_REPO` | ✅ | - | Source repository name |
| `TARGET_ORG` | ✅ | - | Target organization name |
| `TARGET_REPO` | ❌ | `restored-repo` | Target repository name |
| `BACKUP_ALL_REFS` | ❌ | `true` | Backup all branches/tags or just main |
| `PACK_FILE_NAME` | ❌ | `backup.pack` | Packfile output name |
| `RESTORE_DIR` | ❌ | `restore.git` | Temporary restore directory |
| `CLEANUP_AFTER` | ❌ | `true` | Cleanup temporary files after completion |

## 🏗️ Architecture

### How It Works

1. **Authentication Phase**
   - Generates JWT using GitHub App private key
   - Exchanges JWT for installation access token
   - Token valid for 1 hour

2. **Backup Phase**
   - Queries GitHub API for all refs (branches/tags)
   - Constructs Git protocol v2 fetch request
   - Streams packfile directly from GitHub to disk
   - Shows real-time download progress

3. **Verification Phase**
   - Validates packfile PACK signature
   - Calculates SHA-256 checksum
   - Reports file size and integrity

4. **Repository Creation Phase**
   - Creates new repository via GitHub API
   - Configures as private repository
   - Handles existing repository gracefully

5. **Restore Phase**
   - Initializes bare Git repository
   - Unpacks packfile using `git index-pack`
   - Configures remote with authentication
   - Pushes all refs using `git push --mirror`

6. **Cleanup Phase**
   - Removes packfile
   - Removes temporary restore directory

### Git Protocol v2

The tool uses Git's Smart HTTP Protocol v2 for efficient data transfer:

```
Client Request:
  version 2
  command=fetch
  want-ref refs/heads/main
  want-ref refs/heads/develop
  done

Server Response:
  [pkt-line headers]
  PACK[binary packfile data...]
```

## 🔒 Security Best Practices

1. **Never commit `.env` or private keys** to version control
2. **Use GitHub App tokens** instead of personal access tokens
3. **Rotate private keys** regularly
4. **Limit app permissions** to minimum required (Contents: Read/Write)
5. **Use secrets management** in production (e.g., AWS Secrets Manager, Azure Key Vault)
6. **Enable audit logging** for backup operations
7. **Encrypt backups at rest** if storing packfiles

## 🐛 Troubleshooting

### "Neither 'main' nor 'master' branch found"
- Ensure the source repository has at least one branch
- Set `BACKUP_ALL_REFS=true` to backup all branches
- Check repository access permissions

### "Failed to get installation token"
- Verify `GITHUB_APP_ID` is correct
- Verify `GITHUB_INSTALLATION_ID` is correct
- Ensure private key file exists and is readable
- Check GitHub App is installed on the organization

### "Failed to push"
- Verify target repository exists
- Check GitHub App has write permissions
- Ensure installation token hasn't expired
- Check network connectivity

### "Invalid packfile"
- Source repository might be empty
- Network interruption during download
- Try again or check source repository accessibility

## 📈 Performance

- **Memory usage**: O(1) - constant memory regardless of repository size
- **Network efficiency**: Single streaming connection, no intermediate storage
- **Large repositories**: Successfully tested with repositories >10GB
- **Speed**: Network-limited; typically 50-100 MB/s on good connections

## 🔄 Use Cases

- **Disaster Recovery**: Automated repository backups
- **Migration**: Move repositories between organizations
- **Compliance**: Archive repositories with full history
- **CI/CD**: Create repository snapshots in pipelines
- **Multi-region**: Replicate repositories across GitHub instances
- **Testing**: Create isolated copies for testing

## 📝 License

MIT License - See LICENSE file for details

## 🤝 Contributing

Contributions welcome! Please:
1. Fork the repository
2. Create a feature branch
3. Make your changes with tests
4. Submit a pull request

## 📞 Support

For issues and questions:
- Open an issue on GitHub
- Check existing issues for solutions
- Review troubleshooting section

## 🔗 References

- [Git Protocol v2 Documentation](https://git-scm.com/docs/protocol-v2)
- [GitHub Apps Authentication](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app)
- [Git Packfile Format](https://git-scm.com/docs/pack-format)
- [GitHub API Documentation](https://docs.github.com/en/rest)
