package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/google/go-github/v57/github"
	"github.com/schollz/progressbar/v3"
	"golang.org/x/oauth2"
)

// streamBackup streams a Git packfile for the given refMap to disk.
// refMap is resolved once by main.go via getRefsWithSHAs and shared with restoreRepo.
func streamBackup(ctx context.Context, config *Config, token string, refMap map[string]string) error {
	repoURL := fmt.Sprintf("https://github.com/%s/%s.git", config.SourceOwner, config.SourceRepo)
	uploadPackURL := repoURL + "/git-upload-pack"

	log.Printf("Streaming packfile for %d refs...\n", len(refMap))

	// Build request body based on protocol version
	var body bytes.Buffer
	if config.UseGitProtocolV2 {
		buildV2Body(&body, refMap)
		log.Printf("Protocol v2 request body: %d bytes\n", body.Len())
	} else {
		buildV1Body(&body, refMap)
		log.Printf("Protocol v1 request body: %d bytes\n", body.Len())
	}

	req, err := http.NewRequestWithContext(ctx, "POST", uploadPackURL, &body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-git-upload-pack-request")
	req.Header.Set("User-Agent", "git/github-backup-restore")
	req.SetBasicAuth("x-access-token", token)
	if config.UseGitProtocolV2 {
		req.Header.Set("Git-Protocol", "version=2")
	}

	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("server returned %s: %s", resp.Status, string(bodyBytes))
	}
	log.Printf("Server response: %s\n", resp.Status)

	output, err := os.Create(config.PackFileName)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer output.Close()

	var packWriter io.Writer = output
	if config.UseGzip {
		gz := gzip.NewWriter(output)
		defer gz.Close()
		packWriter = gz
		log.Println("Gzip compression enabled — streaming compressed packfile...")
	} else {
		log.Println("Streaming packfile...")
	}

	if config.UseGitProtocolV2 {
		return streamPackV2(resp.Body, packWriter)
	}
	return streamPackV1(resp.Body, packWriter)
}

// ── Ref resolution ────────────────────────────────────────────────────────────

// getRefsWithSHAs resolves the set of refs to backup based on config.BackupMode.
//
//	all      — every branch + every tag
//	branches — specific branches (BACKUP_BRANCHES), or default branch if empty
//	tags     — specific tags (BACKUP_TAGS), or all tags if empty
//	commits  — raw commit SHAs from BACKUP_COMMITS, stored as refs/backup/<sha8>
//	list     — handled in main.go before this is called; returns an error if reached
func getRefsWithSHAs(ctx context.Context, config *Config, token string) (map[string]string, error) {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	refMap := make(map[string]string)

	switch config.BackupMode {
	case "all":
		if err := fetchAllBranches(ctx, client, config, refMap); err != nil {
			return nil, err
		}
		if err := fetchAllTags(ctx, client, config, refMap); err != nil {
			return nil, err
		}

	case "branches":
		if len(config.BackupBranches) > 0 {
			for _, name := range config.BackupBranches {
				b, _, err := client.Repositories.GetBranch(ctx, config.SourceOwner, config.SourceRepo, name, 0)
				if err != nil {
					return nil, fmt.Errorf("branch %q not found: %w", name, err)
				}
				refMap["refs/heads/"+b.GetName()] = b.GetCommit().GetSHA()
			}
		} else {
			// No specific branches → fall back to main/master
			if err := fetchDefaultBranch(ctx, client, config, refMap); err != nil {
				return nil, err
			}
		}

	case "tags":
		if len(config.BackupTags) > 0 {
			// Filter ListTags by the requested names — avoids needing the Git ref API
			wanted := make(map[string]bool, len(config.BackupTags))
			for _, t := range config.BackupTags {
				wanted[t] = true
			}
			opts := &github.ListOptions{PerPage: 100}
			for {
				tags, resp, err := client.Repositories.ListTags(ctx, config.SourceOwner, config.SourceRepo, opts)
				if err != nil {
					return nil, fmt.Errorf("failed to list tags: %w", err)
				}
				for _, t := range tags {
					if wanted[t.GetName()] {
						refMap["refs/tags/"+t.GetName()] = t.GetCommit().GetSHA()
						delete(wanted, t.GetName())
					}
				}
				if resp.NextPage == 0 {
					break
				}
				opts.Page = resp.NextPage
			}
			for name := range wanted {
				return nil, fmt.Errorf("tag %q not found in repository", name)
			}
		} else {
			if err := fetchAllTags(ctx, client, config, refMap); err != nil {
				return nil, err
			}
		}

	case "commits":
		if len(config.BackupCommits) == 0 {
			return nil, fmt.Errorf("BACKUP_MODE=commits requires BACKUP_COMMITS to be set (comma-separated SHAs)")
		}
		for _, sha := range config.BackupCommits {
			if len(sha) < 8 {
				return nil, fmt.Errorf("commit SHA %q is too short (need at least 8 chars)", sha)
			}
			refMap["refs/backup/"+sha[:8]] = sha
		}

	case "list":
		return nil, fmt.Errorf("BACKUP_MODE=list is a discovery-only mode — no backup is performed")

	default:
		return nil, fmt.Errorf("unknown BACKUP_MODE %q; valid values: all, branches, tags, commits, list", config.BackupMode)
	}

	return refMap, nil
}

func fetchAllBranches(ctx context.Context, client *github.Client, config *Config, refMap map[string]string) error {
	opts := &github.BranchListOptions{ListOptions: github.ListOptions{PerPage: 100}}
	for {
		branches, resp, err := client.Repositories.ListBranches(ctx, config.SourceOwner, config.SourceRepo, opts)
		if err != nil {
			return fmt.Errorf("failed to list branches: %w", err)
		}
		for _, b := range branches {
			refMap["refs/heads/"+b.GetName()] = b.GetCommit().GetSHA()
		}
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}
	return nil
}

func fetchAllTags(ctx context.Context, client *github.Client, config *Config, refMap map[string]string) error {
	opts := &github.ListOptions{PerPage: 100}
	for {
		tags, resp, err := client.Repositories.ListTags(ctx, config.SourceOwner, config.SourceRepo, opts)
		if err != nil {
			return fmt.Errorf("failed to list tags: %w", err)
		}
		for _, t := range tags {
			refMap["refs/tags/"+t.GetName()] = t.GetCommit().GetSHA()
		}
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}
	return nil
}

func fetchDefaultBranch(ctx context.Context, client *github.Client, config *Config, refMap map[string]string) error {
	b, _, err := client.Repositories.GetBranch(ctx, config.SourceOwner, config.SourceRepo, "main", 0)
	if err == nil {
		refMap["refs/heads/main"] = b.GetCommit().GetSHA()
		return nil
	}
	b, _, err = client.Repositories.GetBranch(ctx, config.SourceOwner, config.SourceRepo, "master", 0)
	if err == nil {
		refMap["refs/heads/master"] = b.GetCommit().GetSHA()
		return nil
	}
	return fmt.Errorf("neither 'main' nor 'master' branch found")
}

// ── Protocol body builders ────────────────────────────────────────────────────

// buildV1Body: capabilities appended to the first "want" line.
func buildV1Body(body *bytes.Buffer, refMap map[string]string) {
	first := true
	for _, sha := range refMap {
		if first {
			writePkt(body, fmt.Sprintf("want %s side-band-64k agent=git/github-backup-restore\n", sha))
			first = false
		} else {
			writePkt(body, fmt.Sprintf("want %s\n", sha))
		}
	}
	writeFlush(body)
	writePkt(body, "done\n")
}

// buildV2Body: command + capabilities, then 0001 delimiter, then want/done args.
func buildV2Body(body *bytes.Buffer, refMap map[string]string) {
	writePkt(body, "command=fetch\n")
	writePkt(body, "agent=git/github-backup-restore\n")
	writeDelim(body)
	for _, sha := range refMap {
		writePkt(body, fmt.Sprintf("want %s\n", sha))
	}
	writePkt(body, "done\n")
	writeFlush(body)
}

// ── Response stream parsers ───────────────────────────────────────────────────

// streamPackV1 demultiplexes a Git protocol v1 side-band-64k response.
func streamPackV1(r io.Reader, output io.Writer) error {
	reader := bufio.NewReader(r)
	bar := newProgressBar()
	totalBytes := 0
	foundPack := false
	packetCount := 0

	for {
		pkt, err := readPktLine(reader)
		if err != nil {
			if err.Error() == "RAW_PACK_DATA" {
				log.Println("Found PACK header, switching to raw data mode")
				foundPack = true
				n, writeErr := output.Write([]byte("PACK"))
				if writeErr != nil {
					return fmt.Errorf("failed to write PACK header: %w", writeErr)
				}
				bar.Add(4)
				totalBytes += n
				n64, copyErr := io.Copy(io.MultiWriter(output, bar), reader)
				if copyErr != nil {
					return fmt.Errorf("failed to copy pack data: %w", copyErr)
				}
				totalBytes += int(n64)
				break
			}
			if err == io.EOF {
				if !foundPack {
					return fmt.Errorf("EOF before receiving pack data (%d packets received)", packetCount)
				}
				break
			}
			return fmt.Errorf("failed to read pkt-line: %w", err)
		}

		packetCount++
		if pkt == nil {
			if foundPack {
				break
			}
			continue
		}

		if len(pkt) == 0 {
			continue
		}

		channel := pkt[0]
		data := pkt[1:]

		switch channel {
		case 1:
			if !foundPack && len(data) >= 4 && string(data[:4]) == "PACK" {
				log.Printf("Found PACK header at packet #%d\n", packetCount)
				foundPack = true
			}
			if foundPack {
				n, writeErr := output.Write(data)
				if writeErr != nil {
					return fmt.Errorf("failed to write pack data: %w", writeErr)
				}
				bar.Add(n)
				totalBytes += n
			}
		case 2: // progress — ignore
		case 3:
			log.Printf("Server error: %s\n", string(data))
		default:
			msg := string(pkt)
			if strings.HasPrefix(msg, "NAK") {
				log.Println("Received NAK — waiting for pack data")
			} else {
				log.Printf("Protocol packet #%d: %q\n", packetCount, msg[:min(len(msg), 60)])
			}
		}
	}

	log.Printf("Downloaded %d bytes\n", totalBytes)
	if !foundPack {
		return fmt.Errorf("no pack data received")
	}
	return nil
}

// streamPackV2 demultiplexes a Git protocol v2 fetch response.
// Scans for the "packfile" section header, then reads sideband data identically to v1.
func streamPackV2(r io.Reader, output io.Writer) error {
	reader := bufio.NewReader(r)
	bar := newProgressBar()
	totalBytes := 0
	inPackfileSection := false
	foundPack := false

	for {
		pkt, err := readPktLine(reader)
		if err != nil {
			if err == io.EOF {
				break
			}
			return fmt.Errorf("failed to read pkt-line: %w", err)
		}

		if pkt == nil {
			if inPackfileSection {
				break
			}
			continue
		}

		line := strings.TrimSuffix(string(pkt), "\n")

		if !inPackfileSection {
			if line == "packfile" {
				inPackfileSection = true
				log.Println("Entering packfile section (v2)")
			}
			continue
		}

		if len(pkt) == 0 {
			continue
		}

		channel := pkt[0]
		data := pkt[1:]

		switch channel {
		case 1:
			if !foundPack && len(data) >= 4 && string(data[:4]) == "PACK" {
				log.Println("Found PACK header in v2 packfile section")
				foundPack = true
			}
			if foundPack {
				n, writeErr := output.Write(data)
				if writeErr != nil {
					return fmt.Errorf("failed to write pack data: %w", writeErr)
				}
				bar.Add(n)
				totalBytes += n
			}
		case 2: // progress — ignore
		case 3:
			return fmt.Errorf("server error: %s", strings.TrimSpace(string(data)))
		}
	}

	log.Printf("Downloaded %d bytes\n", totalBytes)
	if !foundPack {
		return fmt.Errorf("no pack data received in v2 response")
	}
	return nil
}

// newProgressBar creates a spinner-style bar for streaming of unknown total size.
// OptionShowIts() + OptionShowBytes(true) renders the live rate as "KB/s" / "MB/s".
func newProgressBar() *progressbar.ProgressBar {
	return progressbar.NewOptions(-1,
		progressbar.OptionSetDescription("Downloading packfile"),
		progressbar.OptionSetWriter(os.Stderr),
		progressbar.OptionShowBytes(true),
		progressbar.OptionShowIts(),
		progressbar.OptionSetWidth(40),
		progressbar.OptionThrottle(100*time.Millisecond),
		progressbar.OptionShowCount(),
		progressbar.OptionSetTheme(progressbar.Theme{
			Saucer:        "█",
			SaucerHead:    "█",
			SaucerPadding: "░",
			BarStart:      "|",
			BarEnd:        "|",
		}),
		progressbar.OptionOnCompletion(func() {
			fmt.Fprint(os.Stderr, "\n")
		}),
		progressbar.OptionSpinnerType(14),
		progressbar.OptionFullWidth(),
	)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
