package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all configuration for the backup and restore operations
type Config struct {
	// GitHub App credentials
	GitHubAppID          string
	GitHubInstallationID string
	GitHubPrivateKeyPath string

	// Source repository
	SourceOwner string
	SourceRepo  string

	// Target repository
	TargetOrg  string
	TargetRepo string

	// Output settings
	PackFileName string
	RestoreDir   string

	// Behavior flags
	BackupAllRefs    bool // Kept for backward compat; superseded by BackupMode
	CleanupAfter     bool // Cleanup temporary files after completion
	UseGitProtocolV2 bool // Use Git Smart HTTP protocol v2 (default true); false = v1
	UseGzip          bool // Compress packfile with gzip (default true)

	// Granular backup control
	// BackupMode values: "all", "branches", "tags", "commits", "list"
	BackupMode    string   // BACKUP_MODE env var (default derived from BACKUP_ALL_REFS)
	BackupBranches []string // BACKUP_BRANCHES=main,develop  (used when BackupMode=branches)
	BackupTags     []string // BACKUP_TAGS=v1.0,v2.0         (used when BackupMode=tags)
	BackupCommits  []string // BACKUP_COMMITS=sha1,sha2       (used when BackupMode=commits)
}

// loadConfig loads configuration from environment variables
func loadConfig() (*Config, error) {
	useGzip := getEnvBool("USE_GZIP", true)
	packFileName := getEnvOrDefault("PACK_FILE_NAME", "backup.pack")
	if useGzip && !strings.HasSuffix(packFileName, ".gz") {
		packFileName += ".gz"
	}

	// Derive BackupMode: explicit BACKUP_MODE wins; fall back to BACKUP_ALL_REFS
	backupMode := strings.ToLower(getEnvOrDefault("BACKUP_MODE", ""))
	if backupMode == "" {
		if getEnvBool("BACKUP_ALL_REFS", true) {
			backupMode = "all"
		} else {
			backupMode = "branches" // empty BackupBranches → default branch (main/master)
		}
	}

	config := &Config{
		GitHubAppID:          os.Getenv("GITHUB_APP_ID"),
		GitHubInstallationID: os.Getenv("GITHUB_INSTALLATION_ID"),
		GitHubPrivateKeyPath: os.Getenv("GITHUB_PRIVATE_KEY_PATH"),
		SourceOwner:          os.Getenv("SOURCE_OWNER"),
		SourceRepo:           os.Getenv("SOURCE_REPO"),
		TargetOrg:            os.Getenv("TARGET_ORG"),
		TargetRepo:           os.Getenv("TARGET_REPO"),
		PackFileName:         packFileName,
		RestoreDir:           getEnvOrDefault("RESTORE_DIR", "restore.git"),
		BackupAllRefs:        getEnvBool("BACKUP_ALL_REFS", true),
		CleanupAfter:         getEnvBool("CLEANUP_AFTER", true),
		UseGitProtocolV2:     getEnvBool("GIT_PROTOCOL_V2", true),
		UseGzip:              useGzip,
		BackupMode:           backupMode,
		BackupBranches:       parseCSV(os.Getenv("BACKUP_BRANCHES")),
		BackupTags:           parseCSV(os.Getenv("BACKUP_TAGS")),
		BackupCommits:        parseCSV(os.Getenv("BACKUP_COMMITS")),
	}

	// Validate required fields
	if config.GitHubAppID == "" {
		return nil, fmt.Errorf("GITHUB_APP_ID is required")
	}
	if config.GitHubInstallationID == "" {
		return nil, fmt.Errorf("GITHUB_INSTALLATION_ID is required")
	}
	if config.GitHubPrivateKeyPath == "" {
		return nil, fmt.Errorf("GITHUB_PRIVATE_KEY_PATH is required")
	}
	if config.SourceOwner == "" {
		return nil, fmt.Errorf("SOURCE_OWNER is required")
	}
	if config.SourceRepo == "" {
		return nil, fmt.Errorf("SOURCE_REPO is required")
	}
	if config.TargetOrg == "" {
		return nil, fmt.Errorf("TARGET_ORG is required")
	}
	if config.TargetRepo == "" {
		return nil, fmt.Errorf("TARGET_REPO is required")
	}

	return config, nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	result, err := strconv.ParseBool(value)
	if err != nil {
		return defaultValue
	}
	return result
}

// parseCSV splits a comma-separated env var value into a trimmed string slice.
func parseCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			result = append(result, t)
		}
	}
	return result
}
