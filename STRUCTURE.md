# Project Organization

The project has been organized into a clean directory structure with separate folders for documentation, scripts, configuration, and source code.

## 📁 Directory Structure

```
github-streaming-backup-restore/
├── config/                      # Configuration files (not in git)
│   ├── .env                     # Environment variables (copy from scripts/.env.example)
│   ├── private-key.pem          # GitHub App private key
│   └── README.md                # Configuration guide
│
├── docs/                        # Documentation
│   ├── README.md                # Complete documentation
│   ├── SETUP_GUIDE.md          # Setup instructions
│   ├── QUICK_REFERENCE.md      # Quick command reference
│   ├── ARCHITECTURE.md         # Code architecture details
│   ├── TEST_REPORT.md          # Test results and verification
│   ├── CHANGELOG.md            # Version history
│   ├── IMPROVEMENTS.md         # Future enhancements
│   └── SUMMARY.md              # Project summary
│
├── scripts/                     # Helper scripts
│   ├── run.sh                  # Linux/Mac runner
│   ├── run.bat                 # Windows runner
│   └── .env.example            # Environment configuration template
│
├── *.go                         # Go source files
│   ├── main.go                 # Application entry point
│   ├── config.go               # Configuration management
│   ├── auth.go                 # GitHub App authentication
│   ├── backup.go               # Streaming backup logic
│   ├── restore.go              # Repository restore
│   ├── repository.go           # GitHub API operations
│   ├── protocol.go             # Git protocol utilities
│   ├── verify.go               # Packfile verification
│   └── cleanup.go              # Cleanup utilities
│
├── go.mod                       # Go module definition
├── go.sum                       # Dependency checksums
├── .gitignore                   # Git ignore rules
└── README.md                    # This file
```

## 🚀 Quick Start

###  1. Setup Configuration

```bash
# Create config directory (if needed)
mkdir -p config

# Copy environment template
cp scripts/.env.example config/.env

# Edit configuration
nano config/.env
```

### 2. Add Private Key

```bash
# Download from GitHub App settings, then:
mv ~/Downloads/your-app-name.private-key.pem config/private-key.pem

# Set proper permissions (Linux/Mac)
chmod 600 config/private-key.pem
```

### 3. Update Configuration

Edit `config/.env`:
```bash
GITHUB_APP_ID=your_app_id
GITHUB_INSTALLATION_ID=your_installation_id
GITHUB_PRIVATE_KEY_PATH=./config/private-key.pem
SOURCE_OWNER=your-org
SOURCE_REPO=source-repo
TARGET_ORG=your-org
TARGET_REPO=target-repo
```

### 4. Run the Tool

```bash
# Linux/Mac
./scripts/run.sh

# Windows
scripts\run.bat

# Or build and run directly
go build
./github-streaming-backup-restore
```

## 📂 Directory Details

### `config/` - Configuration Files
**Purpose**: Stores sensitive configuration files  
**Git Status**: **NOT committed** (protected by .gitignore)

Files:
- `.env` - Environment variables
- `private-key.pem` - GitHub App private key  
- `README.md` - Configuration setup guide

**Security**: These files contain sensitive data and are excluded from version control.

### `docs/` - Documentation
**Purpose**: All project documentation  
**Git Status**: Committed

Contains:
- Complete setup guides
- API documentation
- Architecture details
- Test reports
- Changelog and improvements

### `scripts/` - Helper Scripts
**Purpose**: Automation and helper scripts  
**Git Status**: Committed

Files:
- `run.sh` - Loads config/.env and runs application (Linux/Mac)
- `run.bat` - Loads config/.env and runs application (Windows)
- `.env.example` - Template for creating config/.env

### Root Directory - Source Code
**Purpose**: Go source code and build files  
**Git Status**: Source files committed, binaries ignored

Files:
- `*.go` - Modular Go source files
- `go.mod`, `go.sum` - Go module management
- `.gitignore` - Git ignore rules
- `README.md` - Project overview

## 🔒 Security

### Protected Files (in .gitignore)

```
config/.env              # Contains API credentials
config/*.pem             # Private keys
*.pack                   # Backup files
restore.git/             # Temporary restore directory
*.exe, *.dll, *.so       # Compiled binaries
```

### File Permissions

Recommend setting restrictive permissions:

```bash
# Linux/Mac
chmod 600 config/.env
chmod 600 config/private-key.pem
chmod 700 config/
```

## 🛠️ Development Workflow

### Running from Source

```bash
# From project root
./scripts/run.sh

# Or manually
export $(cat config/.env | grep -v '^#' | xargs)
go run .
```

### Building Binary

```bash
# Build
go build

# Run
./github-streaming-backup-restore
```

### Testing

```bash
# Run with test repository
./scripts/run.sh

# Verify results
git ls-remote https://github.com/your-org/target-repo.git
```

## 📖 Documentation

Full documentation is available in the `docs/` directory:

- **[Complete README](docs/README.md)** - Full feature documentation
- **[Setup Guide](docs/SETUP_GUIDE.md)** - Detailed setup instructions
- **[Architecture](docs/ARCHITECTURE.md)** - Code structure and design
- **[Quick Reference](docs/QUICK_REFERENCE.md)** - Command cheat sheet
- **[Test Report](docs/TEST_REPORT.md)** - Test results and verification

## 🎯 Key Benefits of This Structure

### ✅ Clean Separation
- **Source code** in root (easy to browse)
- **Documentation** in `docs/` (organized)
- **Configuration** in `config/` (secure)
- **Scripts** in `scripts/` (convenient)

### ✅ Security
- Sensitive files in dedicated `config/` directory
- All sensitive paths in `.gitignore`
- Clear separation of committed vs. ignored files

### ✅ Maintainability
- Easy to find any file
- Logical grouping by purpose
- Clear documentation structure

### ✅ Developer Experience
- Simple setup process
- Scripts handle path resolution
- No need to modify source code for configuration

## 🔄 Migration from Old Structure

If you have files in the old locations:

```bash
# Move .env
mv .env config/.env

# Move private key
mv private-key.pem config/private-key.pem

# Update .env to point to new key location
sed -i 's|./private-key.pem|./config/private-key.pem|' config/.env

# Scripts already updated to use config/.env
./scripts/run.sh
```

## ✨ Summary

This organized structure provides:
- 🔒 **Better Security** - Sensitive files isolated in `config/`
- 📚 **Better Documentation** - All docs in `docs/`
- 🎯 **Better Organization** - Clear purpose for each directory
- 🚀 **Better DX** - Easy setup and maintenance

**Everything just works!** The scripts automatically find configuration files in the new locations.
