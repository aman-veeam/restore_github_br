# Configuration Directory

This directory contains sensitive configuration files that are not committed to git.

## Required Files

### 1. `.env`
Copy from `scripts/.env.example`:
```bash
cp scripts/.env.example config/.env
```

Then edit with your values:
```bash
GITHUB_APP_ID=your_app_id
GITHUB_INSTALLATION_ID=your_installation_id
GITHUB_PRIVATE_KEY_PATH=./config/private-key.pem
SOURCE_OWNER=your-org
SOURCE_REPO=source-repo
TARGET_ORG=your-org
TARGET_REPO=target-repo
```

### 2. `private-key.pem`
Place your GitHub App private key here:
```bash
# Download from GitHub App settings
mv ~/Downloads/your-app-name.private-key.pem config/private-key.pem
```

Set proper permissions:
```bash
chmod 600 config/private-key.pem
```

## Security

⚠️ **NEVER commit these files to git!**

The `.gitignore` file already excludes:
- `config/.env`
- `config/*.pem`

## Directory Structure

```
config/
├── .env              # Environment configuration (not in git)
├── private-key.pem   # GitHub App private key (not in git)
└── README.md         # This file (in git)
```
