package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/go-github/v57/github"
	"golang.org/x/oauth2"
)

// listRepoInfo prints a full inventory of the source repository:
// all branches (with latest commit message), all tags, and the 20 most recent
// commits on the default branch. Used when BACKUP_MODE=list.
func listRepoInfo(ctx context.Context, config *Config, token string) error {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	fmt.Printf("\n=== Repository: %s/%s ===\n", config.SourceOwner, config.SourceRepo)

	// ── Branches ──────────────────────────────────────────────────────────────
	var branches []*github.Branch
	branchOpts := &github.BranchListOptions{ListOptions: github.ListOptions{PerPage: 100}}
	for {
		page, resp, err := client.Repositories.ListBranches(ctx, config.SourceOwner, config.SourceRepo, branchOpts)
		if err != nil {
			return fmt.Errorf("failed to list branches: %w", err)
		}
		branches = append(branches, page...)
		if resp.NextPage == 0 {
			break
		}
		branchOpts.Page = resp.NextPage
	}

	fmt.Printf("\nBRANCHES (%d):\n", len(branches))
	fmt.Printf("  %-35s  %-9s  %s\n", "NAME", "COMMIT", "LATEST COMMIT MESSAGE")
	fmt.Printf("  %-35s  %-9s  %s\n", strings.Repeat("─", 35), strings.Repeat("─", 9), strings.Repeat("─", 50))

	defaultBranch := "main"
	for _, b := range branches {
		msg := ""
		commit, _, err := client.Repositories.GetCommit(
			ctx, config.SourceOwner, config.SourceRepo, b.GetCommit().GetSHA(), nil,
		)
		if err == nil {
			msg = firstLine(commit.GetCommit().GetMessage(), 50)
		}
		fmt.Printf("  %-35s  %-9s  %s\n", b.GetName(), b.GetCommit().GetSHA()[:8], msg)

		if b.GetName() == "main" {
			defaultBranch = "main"
		} else if b.GetName() == "master" && defaultBranch != "main" {
			defaultBranch = "master"
		}
	}

	// ── Tags ──────────────────────────────────────────────────────────────────
	var tags []*github.RepositoryTag
	tagOpts := &github.ListOptions{PerPage: 100}
	for {
		page, resp, err := client.Repositories.ListTags(ctx, config.SourceOwner, config.SourceRepo, tagOpts)
		if err != nil {
			return fmt.Errorf("failed to list tags: %w", err)
		}
		tags = append(tags, page...)
		if resp.NextPage == 0 {
			break
		}
		tagOpts.Page = resp.NextPage
	}

	fmt.Printf("\nTAGS (%d):\n", len(tags))
	if len(tags) == 0 {
		fmt.Println("  (none)")
	} else {
		fmt.Printf("  %-35s  %-9s\n", "NAME", "COMMIT")
		fmt.Printf("  %-35s  %-9s\n", strings.Repeat("─", 35), strings.Repeat("─", 9))
		for _, t := range tags {
			fmt.Printf("  %-35s  %-9s\n", t.GetName(), t.GetCommit().GetSHA()[:8])
		}
	}

	// ── Recent commits on default branch ──────────────────────────────────────
	commits, _, err := client.Repositories.ListCommits(ctx, config.SourceOwner, config.SourceRepo,
		&github.CommitsListOptions{
			SHA:         defaultBranch,
			ListOptions: github.ListOptions{PerPage: 20},
		},
	)
	if err != nil {
		fmt.Printf("\nRECENT COMMITS: (unavailable: %v)\n", err)
		return nil
	}

	fmt.Printf("\nRECENT COMMITS on %s (last %d):\n", defaultBranch, len(commits))
	fmt.Printf("  %-9s  %-12s  %-22s  %s\n", "SHA", "DATE", "AUTHOR", "MESSAGE")
	fmt.Printf("  %-9s  %-12s  %-22s  %s\n",
		strings.Repeat("─", 9), strings.Repeat("─", 12),
		strings.Repeat("─", 22), strings.Repeat("─", 50),
	)
	for _, c := range commits {
		date := c.GetCommit().GetAuthor().GetDate().Format("2006-01-02")
		author := truncate(c.GetCommit().GetAuthor().GetName(), 22)
		msg := firstLine(c.GetCommit().GetMessage(), 50)
		fmt.Printf("  %-9s  %-12s  %-22s  %s\n", c.GetSHA()[:8], date, author, msg)
	}

	fmt.Println()
	return nil
}

// firstLine returns the first line of s, truncated to maxLen characters.
func firstLine(s string, maxLen int) string {
	if i := strings.Index(s, "\n"); i != -1 {
		s = s[:i]
	}
	return truncate(s, maxLen)
}

// truncate shortens s to maxLen, appending "..." if it was cut.
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
