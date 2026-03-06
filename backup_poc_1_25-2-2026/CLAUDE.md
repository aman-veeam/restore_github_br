# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

```bash
# Install dependencies
go mod download

# Run via helper scripts (recommended — auto-loads config/.env)
./scripts/run.sh          # Linux/Mac
scripts\run.bat           # Windows

# Run directly (requires env vars already set)
go run .

# Build binary
go build -o github-streaming-backup-restore

# Cross-compile
GOOS=linux GOARCH=amd64 go build -o github-streaming-backup-restore-linux
GOOS=windows GOARCH=amd64 go build -o github-streaming-backup-restore.exe
GOOS=darwin GOARCH=amd64 go build -o github-streaming-backup-restore-mac
```

There are no automated tests in this codebase.

## Environment Configuration

Configuration lives in `config/.env` (loaded automatically by `scripts/run.sh`). Use `scripts/.env.example` as a template.

Required variables:

| Variable | Description |
|---|---|
| `GITHUB_APP_ID` | GitHub App ID |
| `GITHUB_INSTALLATION_ID` | Installation ID for the org |
| `GITHUB_PRIVATE_KEY_PATH` | Path to RSA private key PEM file (e.g. `./config/private-key.pem`) |
| `SOURCE_OWNER` | Source repo owner/org |
| `SOURCE_REPO` | Source repo name |
| `TARGET_ORG` | Target org name |
| `TARGET_REPO` | Target repo name |

Optional: `BACKUP_ALL_REFS` (default `true`), `PACK_FILE_NAME` (default `backup.pack`), `RESTORE_DIR` (default `restore.git`), `CLEANUP_AFTER` (default `true`), `GIT_PROTOCOL_V2` (default `true` — use Git Smart HTTP v2; set `false` for v1), `USE_GZIP` (default `true` — compress packfile; when enabled, `.gz` is auto-appended to `PACK_FILE_NAME`).

To load manually on Windows (PowerShell):
```powershell
Get-Content config\.env | ForEach-Object {
    if ($_ -match '^([^=]+)=(.*)$') {
        [Environment]::SetEnvironmentVariable($matches[1], $matches[2], 'Process')
    }
}
go run .
```

## Architecture

The tool is a single `main` package with no sub-packages. Each file owns one concern:

- **`main.go`** — Orchestrates the pipeline: auth → backup → verify → create repo → restore → cleanup.
- **`config.go`** — Loads and validates the `Config` struct from environment variables.
- **`auth.go`** — GitHub App authentication: reads RSA private key PEM (PKCS1 or PKCS8), mints a JWT (10-min expiry), POSTs to GitHub API to exchange it for an installation access token (1-hour expiry).
- **`backup.go`** — Streams a Git packfile from the source repo. Protocol is selected by `config.UseGitProtocolV2`: v2 (default) sends `command=fetch` + `0001` delimiter + `want` lines; v1 appends capabilities to the first `want` line. Both use `side-band-64k` for response demultiplexing. `streamPackV2` handles the v2 section-based response format (scans for `packfile` section header). Output is optionally gzip-compressed via `config.UseGzip`.
- **`protocol.go`** — Low-level Git pkt-line encode/decode utilities used by `backup.go` to parse the server's multiplexed response stream.
- **`repository.go`** — Creates the target GitHub repository via API, skipping creation if it already exists.
- **`restore.go`** — Restores the packfile to the target repo by: initializing a bare git repo, decompressing via `gzip.NewReader` if `config.UseGzip`, copying to `objects/pack/pack.pack`, running `git index-pack --stdin`, writing ref files directly to the filesystem, then running `git push --mirror origin`. Requires `git` in PATH.
- **`verify.go`** — Validates the downloaded packfile has the `PACK` magic header and computes its SHA-256 checksum.
- **`cleanup.go`** — Removes the local packfile and restore directory.

## Key Design Details

**Authentication flow**: JWT (signed with GitHub App private key) -> installation access token. The token is passed as HTTP Basic Auth (`x-access-token:<token>`) for Git protocol operations and as an OAuth2 bearer token for GitHub API calls.

**Backup uses Git protocol v1** (not v2, despite what the README says). The request body uses pkt-line format with `side-band-64k` capability. The server response multiplexes pack data (channel 1), progress (channel 2), and errors (channel 3). After side-band packets, raw `PACK` data may appear — `protocol.go` detects the `PACK` magic bytes and signals a switch to raw streaming mode.

**Restore uses local git subprocess**: The packfile is copied into a temporary bare repo's `objects/pack/` directory, indexed with `git index-pack --stdin`, refs are written directly as files under `refs/heads/` and `refs/tags/`, then all refs are pushed with `git push --mirror`. This requires `git` to be installed and in PATH.

**Packfile contains objects but not refs** — branches and tags are fetched separately via the GitHub API and written as plain files into the bare repo before the push.

**No retry logic exists** — failed operations surface errors immediately.
