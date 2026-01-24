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

type CloneOptions struct {
	RepoURL   string
	Token     string
	TargetDir string
	Logger    *logger.Logger
}

func Clone(opts CloneOptions) (string, error) {
	repoURL, err := parseRepoURL(opts.RepoURL, opts.Token)
	if err != nil {
		return "", fmt.Errorf("invalid repository URL: %w", err)
	}

	targetDir := opts.TargetDir
	if targetDir == "" {
		repoName := extractRepoName(opts.RepoURL)
		targetDir = filepath.Join(os.TempDir(), "maven-build-runner", repoName)
	}

	if _, err := os.Stat(targetDir); err == nil {
		opts.Logger.Info("Cleaning up existing directory: %s", targetDir)
		if err := os.RemoveAll(targetDir); err != nil {
			return "", fmt.Errorf("failed to clean up existing directory: %w", err)
		}
	}

	if err := os.MkdirAll(filepath.Dir(targetDir), 0755); err != nil {
		return "", fmt.Errorf("failed to create parent directory: %w", err)
	}

	opts.Logger.Info("Cloning repository to: %s", targetDir)

	cmd := exec.Command("git", "clone", "--depth", "1", repoURL, targetDir)

	output, err := cmd.CombinedOutput()
	if err != nil {
		sanitizedOutput := sanitizeOutput(string(output), opts.Token)
		opts.Logger.Error("Git clone failed: %s", sanitizedOutput)
		return "", fmt.Errorf("git clone failed: %w", err)
	}

	opts.Logger.Success("Repository cloned successfully")
	return targetDir, nil
}

func parseRepoURL(repoURL, token string) (string, error) {
	if !strings.Contains(repoURL, "://") && strings.Count(repoURL, "/") == 1 {
		repoURL = "https://github.com/" + repoURL
	}

	if !strings.HasSuffix(repoURL, ".git") {
		repoURL = repoURL + ".git"
	}

	parsedURL, err := url.Parse(repoURL)
	if err != nil {
		return "", err
	}

	if parsedURL.Scheme != "https" {
		parsedURL.Scheme = "https"
	}

	if token != "" {
		parsedURL.User = url.UserPassword("x-access-token", token)
	}

	return parsedURL.String(), nil
}

func extractRepoName(repoURL string) string {
	repoURL = strings.TrimSuffix(repoURL, ".git")

	parts := strings.Split(repoURL, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return "repo"
}

func sanitizeOutput(output, token string) string {
	if token != "" {
		return strings.ReplaceAll(output, token, "***")
	}
	return output
}

func Cleanup(dir string, log *logger.Logger) {
	if dir != "" {
		log.Info("Cleaning up cloned repository...")
		os.RemoveAll(dir)
	}
}
