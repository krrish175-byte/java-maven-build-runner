package git

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/krrish175-byte/java-maven-build-runner/internal/logger"
)

// CloneOptions contains options for cloning a repository
type CloneOptions struct {
	RepoURL   string
	Token     string
	TargetDir string
	Logger    *logger.Logger
}

// Clone clones a GitHub repository with optional authentication
func Clone(opts CloneOptions) (string, error) {
	// Parse and validate the URL
	repoURL, err := parseRepoURL(opts.RepoURL, opts.Token)
	if err != nil {
		return "", fmt.Errorf("invalid repository URL: %w", err)
	}

	// Determine target directory
	targetDir := opts.TargetDir
	if targetDir == "" {
		// Extract repo name from URL for temp directory
		repoName := extractRepoName(opts.RepoURL)
		targetDir = filepath.Join(os.TempDir(), "maven-build-runner", repoName)
	}

	// Clean up existing directory if it exists
	if _, err := os.Stat(targetDir); err == nil {
		opts.Logger.Info("Cleaning up existing directory: %s", targetDir)
		if err := os.RemoveAll(targetDir); err != nil {
			return "", fmt.Errorf("failed to clean up existing directory: %w", err)
		}
	}

	// Create parent directory
	if err := os.MkdirAll(filepath.Dir(targetDir), 0755); err != nil {
		return "", fmt.Errorf("failed to create parent directory: %w", err)
	}

	opts.Logger.Info("Cloning repository to: %s", targetDir)

	// Build git clone command
	cmd := exec.Command("git", "clone", "--depth", "1", repoURL, targetDir)

	// Capture output
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Sanitize output to remove token if present
		sanitizedOutput := sanitizeOutput(string(output), opts.Token)
		opts.Logger.Error("Git clone failed: %s", sanitizedOutput)
		return "", fmt.Errorf("git clone failed: %w", err)
	}

	opts.Logger.Success("Repository cloned successfully")
	return targetDir, nil
}

// parseRepoURL parses the repository URL and embeds token if provided
func parseRepoURL(repoURL, token string) (string, error) {
	// Handle GitHub shorthand (e.g., "owner/repo")
	if !strings.Contains(repoURL, "://") && strings.Count(repoURL, "/") == 1 {
		repoURL = "https://github.com/" + repoURL
	}

	// Ensure .git suffix
	if !strings.HasSuffix(repoURL, ".git") {
		repoURL = repoURL + ".git"
	}

	// Parse the URL
	parsedURL, err := url.Parse(repoURL)
	if err != nil {
		return "", err
	}

	// Ensure HTTPS
	if parsedURL.Scheme != "https" {
		parsedURL.Scheme = "https"
	}

	// Embed token if provided
	if token != "" {
		parsedURL.User = url.UserPassword("x-access-token", token)
	}

	return parsedURL.String(), nil
}

// extractRepoName extracts the repository name from a URL
func extractRepoName(repoURL string) string {
	// Remove .git suffix
	repoURL = strings.TrimSuffix(repoURL, ".git")

	// Get the last part of the path
	parts := strings.Split(repoURL, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return "repo"
}

// sanitizeOutput removes sensitive information from output
func sanitizeOutput(output, token string) string {
	if token != "" {
		return strings.ReplaceAll(output, token, "***")
	}
	return output
}

// Cleanup removes the cloned repository directory
func Cleanup(dir string, log *logger.Logger) {
	if dir != "" {
		log.Info("Cleaning up cloned repository...")
		os.RemoveAll(dir)
	}
}
