# Changelog

All notable changes to the GitHub Streaming Backup & Restore project.

## [2.0.0] - 2026-02-24

### 🎉 Major Release - Production Ready

This release transforms the tool from a simple proof-of-concept into a production-ready backup solution.

### ✨ Added

#### Authentication & Security
- **GitHub App Authentication**: Automatic installation token generation using JWT
  - RSA private key parsing (PKCS1 and PKCS8 support)
  - JWT signing with `golang-jwt/jwt/v5`
  - Automatic token exchange with GitHub API
  - 1-hour token validity with auto-regeneration
- **Environment-based configuration**: All secrets now loaded from `.env` file
- **.gitignore**: Prevents committing sensitive files
- **Security documentation**: Best practices and guidelines

#### Features
- **Backup all branches and tags**: Configurable via `BACKUP_ALL_REFS`
  - Automatic ref discovery via GitHub API
  - Pagination support for repositories with many refs
  - Fallback to main/master for single branch backup
- **Progress bar**: Real-time download progress with speed indicator
  - Uses `schollz/progressbar/v3`
  - Shows bytes downloaded and download speed
  - Smooth visual feedback
- **Packfile verification**: SHA-256 checksum validation
  - PACK signature verification
  - File size reporting
  - Integrity checks
- **Automatic cleanup**: Optional cleanup of temporary files
  - Configurable via `CLEANUP_AFTER`
  - Removes packfile and restore directory
  - Helpful for automated workflows

#### Error Handling
- **Comprehensive error messages**: Detailed context for all errors
- **Graceful handling of existing repositories**: Warns but continues
- **Validation**: Configuration validation on startup
- **Better error reporting**: Clear failure points and actionable messages

#### Documentation
- **README.md**: Complete documentation with examples
- **SETUP_GUIDE.md**: Step-by-step setup instructions
- **QUICK_REFERENCE.md**: Quick command reference
- **IMPROVEMENTS.md**: Detailed improvement summary
- **.env.example**: Configuration template

#### Helper Scripts
- **run.sh**: Linux/Mac helper script with auto env loading
- **run.bat**: Windows helper script with auto env loading
- Both include error handling and status reporting

#### Logging
- **Phased execution logging**: Clear progress through backup phases
- **Success indicators**: Visual checkmarks (✓) for completed steps
- **Detailed output**: Shows refs being backed up, sizes, checksums
- **Git command output**: Verbose output from git operations

### 🔧 Changed

#### Code Structure
- Replaced hardcoded constants with `Config` struct
- Separated concerns into focused functions
- Added configuration loading from environment
- Improved function signatures with proper parameters
- Better separation of phases

#### Git Protocol
- Improved pkt-line parsing with better validation
- Enhanced error messages for protocol issues
- Better handling of delimiter and flush packets
- Validates packet length ranges

#### Repository Operations
- Enhanced repository creation with conflict handling
- Improved restore process with verbose output
- Better cleanup of existing restore directories
- Added `-v` flag to `git index-pack` for visibility

### 🐛 Fixed
- Error handling in pkt-line reading
- Repository already exists scenario
- Git command error propagation
- Path handling for packfiles and restore directories

### 📦 Dependencies

#### Added
- `github.com/golang-jwt/jwt/v5 v5.2.1` - JWT generation
- `github.com/schollz/progressbar/v3 v3.14.2` - Progress bars

#### Updated
- Go module dependencies with `go mod tidy`

### 🔒 Security

- Removed hardcoded credentials
- Environment-based secret management
- Added .gitignore for sensitive files
- Private key security documentation
- GitHub App permission guidance
- Token expiration handling

### 📊 Performance

- Maintained O(1) memory usage for streaming
- Optimized API calls with pagination
- Efficient token generation and caching
- No performance regression on large repositories

### 🎯 Use Cases Now Supported

1. **Automated Backups**: Cron/Task Scheduler ready
2. **CI/CD Integration**: Docker and environment variable support
3. **Multiple Repositories**: Easy configuration switching
4. **Compliance**: Checksums and audit trails
5. **Large Repositories**: Progress tracking and verification

---

## [1.0.0] - 2024 (Original Version)

### Initial Release

#### Features
- Basic streaming backup using Git protocol v2
- Hardcoded configuration constants
- Manual installation token
- Single branch backup (main only)
- Basic restore functionality
- Minimal error handling
- Simple packfile download
- Mirror push to target repository

#### Known Limitations
- Required code changes for different repositories
- Manual token management
- Only backed up main branch
- No progress indication
- No verification
- No cleanup
- Limited error context
- No documentation

---

## Migration Guide (v1 to v2)

### Breaking Changes

1. **Configuration**: Constants removed, now use environment variables
2. **Authentication**: Manual token replaced with GitHub App authentication
3. **Dependencies**: New dependencies required (`jwt`, `progressbar`)

### Migration Steps

1. **Update dependencies**:
   ```bash
   go mod tidy
   ```

2. **Set up GitHub App**:
   - Create GitHub App in organization settings
   - Generate and save private key
   - Install app on organization
   - Note App ID and Installation ID

3. **Create configuration**:
   ```bash
   cp .env.example .env
   # Edit .env with your values
   ```

4. **Update any automation**:
   - Replace manual token with GitHub App credentials
   - Use new helper scripts (run.sh/run.bat)
   - Update any scripts that referenced old constants

5. **Test**:
   - Run with small repository first
   - Verify all phases complete
   - Check restored repository

### Backward Compatibility

⚠️ **Not backward compatible** - Configuration method has changed completely.

However, the core functionality remains the same:
- Still uses Git protocol v2
- Same streaming approach
- Same restore process
- Same packfile format

---

## Roadmap

### Planned Features

#### v2.1.0 (Short-term)
- [ ] Incremental backups
- [ ] Backup rotation
- [ ] Cloud storage support (S3, Azure Blob)
- [ ] Configuration file support (YAML/JSON)

#### v2.2.0 (Medium-term)
- [ ] Built-in scheduler
- [ ] Webhook integration
- [ ] Email notifications
- [ ] Backup encryption

#### v3.0.0 (Long-term)
- [ ] Web UI for management
- [ ] Restore verification automation
- [ ] Prometheus metrics export
- [ ] Multi-repository batch operations
- [ ] Backup comparison and diff

---

## Contributing

We welcome contributions! Please:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Guidelines

- Follow Go best practices and idioms
- Add tests for new functionality
- Update documentation for changes
- Maintain backward compatibility when possible
- Add entries to CHANGELOG.md

---

## Support

For issues, questions, or suggestions:

- 📖 Check [SETUP_GUIDE.md](SETUP_GUIDE.md) for detailed instructions
- 🚀 Check [QUICK_REFERENCE.md](QUICK_REFERENCE.md) for quick help
- 🐛 Open an issue on GitHub
- 📧 Contact the maintainers

---

## License

MIT License - See LICENSE file for details

---

## Acknowledgments

- GitHub for the comprehensive API and documentation
- Go community for excellent libraries
- Git project for the protocol specification
- All contributors and users of this tool

---

**Note**: Semantic versioning is used. Version format: MAJOR.MINOR.PATCH
- MAJOR: Breaking changes
- MINOR: New features (backward compatible)
- PATCH: Bug fixes (backward compatible)
