package main

import (
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// restoreRepo restores a packfile to the target GitHub repository.
// refMap is passed in from main (resolved once by getRefsWithSHAs) — no re-fetch needed.
func restoreRepo(ctx context.Context, config *Config, token string, refMap map[string]string) error {
	restoreDir := config.RestoreDir

	// Clean up any existing restore directory
	if _, err := os.Stat(restoreDir); err == nil {
		log.Printf("Removing existing restore directory: %s\n", restoreDir)
		if err := os.RemoveAll(restoreDir); err != nil {
			return fmt.Errorf("failed to remove existing restore directory: %w", err)
		}
	}

	log.Println("Initializing bare repository...")
	if err := os.Mkdir(restoreDir, 0755); err != nil {
		return fmt.Errorf("failed to create restore directory: %w", err)
	}

	cmd := exec.Command("git", "init", "--bare", restoreDir)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to init bare repository: %w", err)
	}

	packDir := filepath.Join(restoreDir, "objects", "pack")
	if err := os.MkdirAll(packDir, 0755); err != nil {
		return fmt.Errorf("failed to create pack directory: %w", err)
	}

	destPackFile := filepath.Join(packDir, "pack.pack")

	log.Println("Copying packfile to objects/pack...")
	srcFile, err := os.Open(config.PackFileName)
	if err != nil {
		return fmt.Errorf("failed to open source packfile: %w", err)
	}
	defer srcFile.Close()

	var srcReader io.Reader = srcFile
	if config.UseGzip {
		gz, err := gzip.NewReader(srcFile)
		if err != nil {
			return fmt.Errorf("failed to open gzip packfile for restore: %w", err)
		}
		defer gz.Close()
		srcReader = gz
		log.Println("Decompressing gzip packfile...")
	}

	dstFile, err := os.Create(destPackFile)
	if err != nil {
		return fmt.Errorf("failed to create destination packfile: %w", err)
	}
	defer dstFile.Close()

	if _, err := io.Copy(dstFile, srcReader); err != nil {
		return fmt.Errorf("failed to copy packfile: %w", err)
	}
	dstFile.Close()
	srcFile.Close()

	log.Println("Indexing packfile...")
	cmd = exec.Command("git", "-C", restoreDir, "index-pack", "-v", "--stdin")
	packFile, err := os.Open(destPackFile)
	if err != nil {
		return fmt.Errorf("failed to open packfile for indexing: %w", err)
	}
	defer packFile.Close()
	cmd.Stdin = packFile
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to index-pack: %w", err)
	}

	// Write refs directly from refMap — no re-fetch from GitHub API
	log.Printf("Writing %d refs into bare repository...\n", len(refMap))
	headRef := "refs/heads/main"
	for ref, sha := range refMap {
		refPath := filepath.Join(restoreDir, filepath.FromSlash(ref))
		if err := os.MkdirAll(filepath.Dir(refPath), 0755); err != nil {
			return fmt.Errorf("failed to create ref directory for %s: %w", ref, err)
		}
		if err := os.WriteFile(refPath, []byte(sha+"\n"), 0644); err != nil {
			return fmt.Errorf("failed to write ref %s: %w", ref, err)
		}
		log.Printf("  %s -> %s\n", ref, sha[:8])

		// Pick HEAD: prefer main, then master, then first branch found
		if ref == "refs/heads/main" {
			headRef = "refs/heads/main"
		} else if ref == "refs/heads/master" && !strings.Contains(headRef, "main") {
			headRef = "refs/heads/master"
		} else if strings.HasPrefix(ref, "refs/heads/") && headRef == "refs/heads/main" {
			// Only fall back to arbitrary branch if main hasn't been found yet
			if _, exists := refMap["refs/heads/main"]; !exists {
				headRef = ref
			}
		}
	}

	headPath := filepath.Join(restoreDir, "HEAD")
	if err := os.WriteFile(headPath, []byte("ref: "+headRef+"\n"), 0644); err != nil {
		return fmt.Errorf("failed to write HEAD: %w", err)
	}
	log.Printf("Set HEAD to %s\n", headRef)

	remoteURL := fmt.Sprintf(
		"https://x-access-token:%s@github.com/%s/%s.git",
		token, config.TargetOrg, config.TargetRepo,
	)

	log.Println("Adding remote...")
	cmd = exec.Command("git", "-C", restoreDir, "remote", "add", "origin", remoteURL)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to add remote: %w", err)
	}

	log.Println("Pushing to target repository...")
	cmd = exec.Command("git", "-C", restoreDir, "push", "--mirror", "origin")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to push: %w", err)
	}

	return nil
}
