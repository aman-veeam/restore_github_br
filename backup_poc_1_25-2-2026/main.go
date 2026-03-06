package main

import (
	"context"
	"log"
)

func main() {
	ctx := context.Background()

	config, err := loadConfig()
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	log.Println("Generating GitHub App installation token...")
	token, err := generateInstallationToken(ctx, config)
	if err != nil {
		log.Fatalf("Failed to generate installation token: %v", err)
	}
	log.Println("✓ Installation token generated successfully")

	// List mode: print repository inventory and exit — no backup performed
	if config.BackupMode == "list" {
		if err := listRepoInfo(ctx, config, token); err != nil {
			log.Fatalf("List failed: %v", err)
		}
		return
	}

	// Resolve refs once — shared by both streamBackup and restoreRepo
	log.Printf("\n=== Resolving Refs (mode: %s) ===\n", config.BackupMode)
	refMap, err := getRefsWithSHAs(ctx, config, token)
	if err != nil {
		log.Fatalf("Failed to resolve refs: %v", err)
	}
	if len(refMap) == 0 {
		log.Fatalf("No refs found to backup")
	}
	log.Printf("Resolved %d ref(s):\n", len(refMap))
	for ref, sha := range refMap {
		log.Printf("  %s -> %s\n", ref, sha[:8])
	}

	// Phase 1: Backup
	log.Println("\n=== Phase 1: Streaming Backup ===")
	if err := streamBackup(ctx, config, token, refMap); err != nil {
		log.Fatalf("Backup failed: %v", err)
	}
	log.Println("✓ Backup completed successfully")

	// Verify packfile
	log.Println("\n=== Verifying Packfile ===")
	if err := verifyPackfile(config); err != nil {
		log.Fatalf("Packfile verification failed: %v", err)
	}
	log.Println("✓ Packfile verified")

	// Phase 2: Create target repository
	log.Println("\n=== Phase 2: Creating Target Repository ===")
	if err := createRepo(ctx, config, token); err != nil {
		log.Fatalf("Repository creation failed: %v", err)
	}
	log.Printf("✓ Repository %s/%s ready\n", config.TargetOrg, config.TargetRepo)

	// Phase 3: Restore
	log.Println("\n=== Phase 3: Restoring to Target Repository ===")
	if err := restoreRepo(ctx, config, token, refMap); err != nil {
		log.Fatalf("Restore failed: %v", err)
	}
	log.Println("✓ Restore completed successfully")

	// Cleanup
	if config.CleanupAfter {
		log.Println("\n=== Cleanup ===")
		cleanup(config)
		log.Println("✓ Cleanup completed")
	}

	log.Println("\n🎉 SUCCESS: Streaming backup and restore completed!")
}
