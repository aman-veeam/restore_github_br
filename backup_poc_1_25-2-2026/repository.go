package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/go-github/v57/github"
	"golang.org/x/oauth2"
)

// createRepo creates a new GitHub repository
func createRepo(ctx context.Context, config *Config, token string) error {
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(ctx, ts)
	client := github.NewClient(tc)

	repo := &github.Repository{
		Name:    github.String(config.TargetRepo),
		Private: github.Bool(false),
	}

	// Check if repo already exists
	existingRepo, resp, err := client.Repositories.Get(ctx, config.TargetOrg, config.TargetRepo)
	if err == nil && existingRepo != nil {
		log.Printf("Warning: Repository %s/%s already exists, will attempt to push to it\n", config.TargetOrg, config.TargetRepo)
		return nil
	}

	// If error is not 404, something else went wrong
	if resp != nil && resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("failed to check if repository exists: %w", err)
	}

	// Create new repository
	_, _, err = client.Repositories.Create(ctx, config.TargetOrg, repo)
	if err != nil {
		return fmt.Errorf("failed to create repository: %w", err)
	}

	// Wait a moment for the repository to be fully created
	time.Sleep(2 * time.Second)

	return nil
}
