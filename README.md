# GitHub Streaming Backup & Restore

A high-performance Go application for streaming backup and restore of GitHub repositories using Git's internal protocol. This tool efficiently backs up repositories without cloning them locally, making it ideal for large repositories and automated disaster recovery workflows.

## 🚀 Features

- ✅ **Streaming backup** — Downloads repository data directly as Git packfiles without local cloning
- ✅ **Memory efficient** — Handles repositories of any size without loading the entire repo into memory
- ✅ **GitHub App authentication** — Secure authentication using GitHub App installation tokens
- ✅ **Granular backup control** — All refs, specific branches, specific tags, specific commits, or discovery-only list mode
- ✅ **Git protocol v1 / v2** — Flag-switchable; defaults to v2 for optimal performance
- ✅ **Gzip compression** — Optional packfile compression (~20–40% space savings); transparent decompression on restore
- ✅ **Progress bar with download speed** — Real-time bytes and MB/s display during streaming
- ✅ **Packfile verification** — SHA-256 checksum validation (works on compressed and raw files)
- ✅ **Automatic cleanup** — Optional cleanup of temporary files after successful restore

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
4. Generate a private key and save it as `config/private-key.pem`
5. Install the app on your organization
6. Note down: App ID, Installation ID, and private key file path

### 2. Configure Environment Variables

Copy the example and edit with your values:

```bash
cp scripts/.env.example config/.env
```

Minimum required configuration:

```bash
# GitHub App
GITHUB_APP_ID=123456
GITHUB_INSTALLATION_ID=987654
GITHUB_PRIVATE_KEY_PATH=./config/private-key.pem

# Source repository (to back up)
SOURCE_OWNER=my-org
SOURCE_REPO=my-repo

# Target repository (restore destination)
TARGET_ORG=backup-org
TARGET_REPO=my-repo-backup
```

### 3. Install Dependencies

```bash
go mod download
```

## 🎯 Usage

### Run via helper scripts (recommended — auto-loads `config/.env`)

```bash
# Linux / Mac
./scripts/run.sh

# Windows
scripts\run.bat
```

### Run directly

```bash
# Linux / Mac
export $(grep -v '^#' config/.env | xargs)
go run .

# Windows (PowerShell)
Get-Content config\.env | Where-Object { $_ -notmatch '^#' -and $_ -ne '' } | ForEach-Object {
    if ($_ -match '^([^=]+)=(.*)$') {
        [Environment]::SetEnvironmentVariable($matches[1], $matches[2], 'Process')
    }
}
go run .
```

### Build

```bash
# Current platform
go build -o github-streaming-backup-restore.exe

# Cross-compile
GOOS=linux  GOARCH=amd64 go build -o github-streaming-backup-restore-linux
GOOS=darwin GOARCH=amd64 go build -o github-streaming-backup-restore-mac
```

### Docker

```dockerfile
FROM golang:1.22-alpine AS builder
RUN apk add --no-cache git
WORKDIR /app
COPY . .
RUN go mod download && go build -o github-streaming-backup-restore

FROM alpine:latest
RUN apk add --no-cache git ca-certificates
COPY --from=builder /app/github-streaming-backup-restore /usr/local/bin/
ENTRYPOINT ["github-streaming-backup-restore"]
```

```bash
docker build -t github-streaming-backup-restore .
docker run --env-file config/.env github-streaming-backup-restore
```

## 📊 Backup Modes

Control what gets backed up with `BACKUP_MODE`:

| Mode | Env var | Description |
|---|---|---|
| `all` | *(default)* | Every branch and every tag |
| `branches` | `BACKUP_BRANCHES=main,develop` | Only the listed branches; falls back to `main`/`master` if empty |
| `tags` | `BACKUP_TAGS=v1.0.0,v2.0.0` | Only the listed tags; all tags if empty |
| `commits` | `BACKUP_COMMITS=sha1,sha2` | Specific commit SHAs, stored as `refs/backup/<sha8>` |
| `list` | *(no backup)* | Discovery only — prints branches, tags, and recent commits then exits |

### Examples

```bash
# Back up only the main and develop branches
BACKUP_MODE=branches BACKUP_BRANCHES=main,develop go run .

# Back up only two specific releases
BACKUP_MODE=tags BACKUP_TAGS=v1.0.0,v2.0.0 go run .

# Back up a specific commit
BACKUP_MODE=commits BACKUP_COMMITS=56ecd25bf693472c8c9b3004bd092fcc85e9b3ae go run .

# Discover what's in the repo without backing up
BACKUP_MODE=list go run .
```

### List mode output example

```
=== Repository: my-org/my-repo ===

BRANCHES (3):
  NAME                                 COMMIT     LATEST COMMIT MESSAGE
  ───────────────────────────────────  ─────────  ──────────────────────────────────────────────────
  main                                 56ecd25b   Release v2.1.0
  develop                              abc12345   Add OAuth2 support
  feature/payments                     def67890   WIP: Stripe integration

TAGS (2):
  NAME                                 COMMIT
  ───────────────────────────────────  ─────────
  v2.0.0                               abc12345
  v1.0.0                               ff00aa12

RECENT COMMITS on main (last 20):
  SHA        DATE          AUTHOR                  MESSAGE
  ─────────  ────────────  ──────────────────────  ──────────────────────────────────────────────────
  56ecd25b   2026-03-06    Jane Smith              Release v2.1.0
  abc12345   2026-03-05    John Doe                Fix session expiry bug
  def67890   2026-03-04    Jane Smith              Add rate limiting middleware
```

## 📊 Full Pipeline Output Example

```
Generating GitHub App installation token...
✓ Installation token generated successfully

=== Resolving Refs (mode: all) ===
Resolved 3 ref(s):
  refs/heads/main    -> 56ecd25b
  refs/heads/develop -> abc12345
  refs/tags/v1.0.0   -> ff00aa12

=== Phase 1: Streaming Backup ===
Protocol v2 request body: 121 bytes
Server response: 200 OK
Gzip compression enabled — streaming compressed packfile...
Entering packfile section (v2)
Found PACK header in v2 packfile section
|████████████████████░░░░░░░░░░░░░░░░░░░|  45.6 MB  15.2 MB/s
Downloaded 47842156 bytes
✓ Backup completed successfully

=== Verifying Packfile ===
Compressed packfile size: 31245678 bytes (29.80 MB)
SHA-256: a1b2c3d4e5f6...
✓ Packfile verified

=== Phase 2: Creating Target Repository ===
✓ Repository backup-org/my-repo-backup ready

=== Phase 3: Restoring to Target Repository ===
Initializing bare repository...
Copying packfile to objects/pack...
Decompressing gzip packfile...
Indexing packfile...
Writing 3 refs into bare repository...
  refs/heads/main    -> 56ecd25b
  refs/heads/develop -> abc12345
  refs/tags/v1.0.0   -> ff00aa12
Set HEAD to refs/heads/main
Adding remote...
Pushing to target repository...
✓ Restore completed successfully

=== Cleanup ===
Removed backup.pack.gz
Removed restore.git
✓ Cleanup completed

🎉 SUCCESS: Streaming backup and restore completed!
```

## 🔑 Configuration Reference

### Required

| Variable | Description |
|---|---|
| `GITHUB_APP_ID` | GitHub App ID |
| `GITHUB_INSTALLATION_ID` | Installation ID for the organization |
| `GITHUB_PRIVATE_KEY_PATH` | Path to RSA private key PEM file (e.g. `./config/private-key.pem`) |
| `SOURCE_OWNER` | Source repository owner or org |
| `SOURCE_REPO` | Source repository name |
| `TARGET_ORG` | Target organization name |
| `TARGET_REPO` | Target repository name |

### Optional

| Variable | Default | Description |
|---|---|---|
| `BACKUP_MODE` | `all` | Backup scope: `all`, `branches`, `tags`, `commits`, `list` |
| `BACKUP_BRANCHES` | *(empty)* | Comma-separated branch names (used with `BACKUP_MODE=branches`) |
| `BACKUP_TAGS` | *(empty)* | Comma-separated tag names (used with `BACKUP_MODE=tags`) |
| `BACKUP_COMMITS` | *(empty)* | Comma-separated full commit SHAs (used with `BACKUP_MODE=commits`) |
| `BACKUP_ALL_REFS` | `true` | Legacy flag — superseded by `BACKUP_MODE` |
| `GIT_PROTOCOL_V2` | `true` | Use Git Smart HTTP protocol v2; set `false` for v1 |
| `USE_GZIP` | `true` | Compress packfile with gzip; `.gz` suffix auto-appended to `PACK_FILE_NAME` |
| `PACK_FILE_NAME` | `backup.pack` | Packfile base name (becomes `backup.pack.gz` when `USE_GZIP=true`) |
| `RESTORE_DIR` | `restore.git` | Temporary bare repository directory used during restore |
| `CLEANUP_AFTER` | `true` | Delete `PACK_FILE_NAME` and `RESTORE_DIR` after successful restore |

## 🏗️ Architecture

### Pipeline

```
GitHub API  ──┐
              ├─→  getRefsWithSHAs()  ──→  refMap (shared)
              │                               │
              │                        ┌──────┴──────┐
              │                        ▼             ▼
              │                  streamBackup   restoreRepo
              │                        │             │
              └────────────────────────┘             │
              git-upload-pack (HTTP)                  │
              → packfile (gzip optional)              │
                                                      ▼
                                              git push --mirror
                                              → target GitHub repo
```

### Phase breakdown

1. **Authentication** — JWT signed with GitHub App private key → installation access token (1-hour expiry)
2. **Ref resolution** — `getRefsWithSHAs()` queries the GitHub REST API for the selected branches/tags/commits. The resulting `refMap` is resolved **once** and shared with both backup and restore phases.
3. **Backup** — POSTs to `https://github.com/{owner}/{repo}.git/git-upload-pack` using Git Smart HTTP. Protocol v2 (default) sends `command=fetch` + `0001` delimiter + `want` lines. Protocol v1 appends capabilities to the first `want` line. The server response is sideband-multiplexed; pack data (channel 1) is streamed directly to disk, optionally through a `gzip.Writer`.
4. **Verification** — Reads the packfile (decompressing if gzip) in a single pass via `io.TeeReader`: validates the `PACK` magic header and computes SHA-256.
5. **Repository creation** — Creates the target repo via GitHub API; skips silently if it already exists.
6. **Restore** — Initializes a bare git repo, decompresses the packfile if needed, runs `git index-pack --stdin`, writes ref files directly from `refMap` (no re-fetch), then runs `git push --mirror origin`.
7. **Cleanup** — Removes the packfile and bare repo directory.

### Git Protocol v2 request format

```
PKT-LINE(command=fetch\n)
PKT-LINE(agent=git/github-backup-restore\n)
0001                              ← delimiter: separates capabilities from arguments
PKT-LINE(want <sha1>\n)
PKT-LINE(want <sha2>\n)
PKT-LINE(done\n)
0000                              ← flush
```

The server response contains named sections. The tool scans for the `packfile` section header, then demultiplexes the sideband stream (channel 1 = pack data, channel 2 = progress, channel 3 = errors).

## 🔒 Security Best Practices

1. **Never commit `config/.env` or private keys** to version control
2. **Use GitHub App tokens** instead of personal access tokens
3. **Rotate private keys** regularly
4. **Limit app permissions** to minimum required (Contents: Read/Write, Metadata: Read)
5. **Use secrets management** in production (e.g., AWS Secrets Manager, Azure Key Vault)
6. **Enable audit logging** for backup operations
7. **Encrypt backups at rest** — with `USE_GZIP=true` the packfile is compressed; add envelope encryption for sensitive repos

## 🐛 Troubleshooting

### `404 Not Found` when listing branches
- Verify `SOURCE_OWNER` and `SOURCE_REPO` are correct
- Ensure the GitHub App is installed on the source organization
- Check that the App has **Metadata: Read** permission

### `Neither 'main' nor 'master' branch found`
- The repo has a non-standard default branch; use `BACKUP_MODE=branches BACKUP_BRANCHES=<your-branch>`
- Or use `BACKUP_MODE=list` first to see what branches exist

### `Branch "x" not found` / `Tag "x" not found`
- The name in `BACKUP_BRANCHES` / `BACKUP_TAGS` doesn't match exactly — use `BACKUP_MODE=list` to see the correct names

### `BACKUP_MODE=commits requires BACKUP_COMMITS`
- Set `BACKUP_COMMITS` to one or more full commit SHAs (at least 8 characters each)

### `Failed to get installation token`
- Verify `GITHUB_APP_ID` and `GITHUB_INSTALLATION_ID` are correct
- Ensure the private key file exists at `GITHUB_PRIVATE_KEY_PATH` and is readable
- Check the GitHub App is installed on the source organization

### `Failed to push`
- Verify the GitHub App has **Contents: Write** permission on the target org
- Ensure the installation token hasn't expired (tokens last 1 hour; re-run the tool)
- Check network connectivity to `github.com`

### `Invalid packfile: missing PACK signature`
- The source repository may be empty (no commits)
- A network interruption may have corrupted the download — re-run the tool

### Progress bar not visible
- The bar renders live to `stderr` during streaming; it won't appear in captured/redirected output
- Run the binary directly in a terminal: `.\github-streaming-backup-restore.exe`
- On small repos the download completes before the bar renders

## 📈 Performance

- **Memory usage**: O(1) — constant memory regardless of repository size (streaming pipeline)
- **Disk savings**: `USE_GZIP=true` typically reduces packfile size by 20–40%
- **Speed**: Network-limited; the progress bar shows live MB/s throughput
- **API efficiency**: Refs are resolved once and reused across backup and restore phases

## 🔄 Use Cases

| Use Case | Recommended Config |
|---|---|
| Full disaster recovery backup | `BACKUP_MODE=all` |
| Back up only production branch | `BACKUP_MODE=branches BACKUP_BRANCHES=main` |
| Archive a specific release | `BACKUP_MODE=tags BACKUP_TAGS=v2.0.0` |
| Point-in-time commit snapshot | `BACKUP_MODE=commits BACKUP_COMMITS=<sha>` |
| Repository migration | `BACKUP_MODE=all TARGET_ORG=new-org` |
| Inspect repo before backup | `BACKUP_MODE=list` |
| Space-constrained environments | `USE_GZIP=true` *(default)* |
| CI/CD snapshot | `BACKUP_MODE=branches BACKUP_BRANCHES=main CLEANUP_AFTER=false` |

## 🔗 References

- [Git Protocol v2 Documentation](https://git-scm.com/docs/protocol-v2)
- [Git Smart HTTP Protocol](https://git-scm.com/docs/http-protocol)
- [Git Packfile Format](https://git-scm.com/docs/pack-format)
- [GitHub Apps Authentication](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app)
- [GitHub API Documentation](https://docs.github.com/en/rest)
