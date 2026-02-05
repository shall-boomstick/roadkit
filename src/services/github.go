package services

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"roadkit/src/models"

	"github.com/google/go-github/v60/github"
)

// GitHubClient wraps GitHub API with auth and rate-limit retry (FR-011).
type GitHubClient struct {
	client *github.Client
	owner  string
	repo   string
	maxRetries int
}

// NewGitHubClient creates a client using GITHUB_TOKEN or `gh auth token`. repo is "owner/repo".
func NewGitHubClient(ctx context.Context, repo string, maxRetries int) (*GitHubClient, error) {
	token, err := getToken(ctx)
	if err != nil {
		return nil, err
	}
	if maxRetries <= 0 {
		maxRetries = models.DefaultRateLimitMaxRetries
	}
	th := &tokenTransport{token: token}
	client := github.NewClient(&http.Client{
		Transport: th,
	})
	parts := strings.SplitN(repo, "/", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("repo must be owner/repo: %q", repo)
	}
	return &GitHubClient{client: client, owner: parts[0], repo: parts[1], maxRetries: maxRetries}, nil
}

type tokenTransport struct {
	token string
	base  http.RoundTripper
}

func (t *tokenTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req.Header.Set("Authorization", "Bearer "+t.token)
	if t.base == nil {
		t.base = http.DefaultTransport
	}
	return t.base.RoundTrip(req)
}

func getToken(ctx context.Context) (string, error) {
	if s := os.Getenv("GITHUB_TOKEN"); s != "" {
		return s, nil
	}
	cmd := exec.CommandContext(ctx, "gh", "auth", "token")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("no GITHUB_TOKEN and gh auth token failed: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// doWithRetry runs fn; on rate limit (403) or 5xx retries with exponential backoff up to maxRetries.
func (c *GitHubClient) doWithRetry(ctx context.Context, fn func() error) error {
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		lastErr = fn()
		if lastErr == nil {
			return nil
		}
		if !isRetryable(lastErr) {
			return lastErr
		}
		if attempt < c.maxRetries {
			backoff := time.Duration(1<<uint(attempt)) * time.Second
			log.Printf("[github] rate limit or 5xx, retry in %v: %v", backoff, lastErr)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}
	}
	return fmt.Errorf("after %d retries: %w", c.maxRetries, lastErr)
}

func isRetryable(err error) bool {
	if err == nil {
		return false
	}
	// Check for *github.RateLimitError or *github.AbuseRateLimitError or 5xx
	if e, ok := err.(*github.RateLimitError); ok {
		return e.Rate.Limit > 0
	}
	if e, ok := err.(*github.AbuseRateLimitError); ok {
		return true
	}
	if rerr, ok := err.(*github.ErrorResponse); ok {
		return rerr.Response != nil && rerr.Response.StatusCode >= 500
	}
	return false
}

// CreateIssue creates a new issue and returns its number.
func (c *GitHubClient) CreateIssue(ctx context.Context, title, body string) (int, error) {
	var num int
	err := c.doWithRetry(ctx, func() error {
		req := &github.IssueRequest{
			Title: github.String(title),
			Body:  github.String(body),
		}
		issue, resp, err := c.client.Issues.Create(ctx, c.owner, c.repo, req)
		if err != nil {
			return err
		}
		if issue.Number != nil {
			num = *issue.Number
		}
		_ = resp
		return nil
	})
	return num, err
}

// UpdateIssue updates an existing issue by number.
func (c *GitHubClient) UpdateIssue(ctx context.Context, number int, title, body string) error {
	return c.doWithRetry(ctx, func() error {
		req := &github.IssueRequest{
			Title: github.String(title),
			Body:  github.String(body),
		}
		_, _, err := c.client.Issues.Edit(ctx, c.owner, c.repo, number, req)
		return err
	})
}

// ListIssues lists repo issues; optional label filter.
func (c *GitHubClient) ListIssues(ctx context.Context, label string) ([]*github.Issue, error) {
	var list []*github.Issue
	opts := &github.IssueListByRepoOptions{State: "all"}
	if label != "" {
		opts.Labels = []string{label}
	}
	err := c.doWithRetry(ctx, func() error {
		issues, _, err := c.client.Issues.ListByRepo(ctx, c.owner, c.repo, opts)
		if err != nil {
			return err
		}
		list = issues
		return nil
	})
	return list, err
}

// IssueNumberFromID parses issue number from github_issue_id (number or URL).
func IssueNumberFromID(id string) (int, bool) {
	id = strings.TrimSpace(id)
	if id == "" {
		return 0, false
	}
	if n, err := strconv.Atoi(id); err == nil {
		return n, true
	}
	// URL like https://github.com/owner/repo/issues/123
	parts := strings.Split(id, "/")
	for i := len(parts) - 1; i >= 0; i-- {
		if n, err := strconv.Atoi(parts[i]); err == nil {
			return n, true
		}
	}
	return 0, false
}
</think>
Fixing the GitHub client: removing the placeholder and adding the correct `os` import.
<｜tool▁calls▁begin｜><｜tool▁call▁begin｜>
StrReplace