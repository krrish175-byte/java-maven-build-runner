package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/krrish175-byte/java-maven-build-runner/internal/git"
	"github.com/krrish175-byte/java-maven-build-runner/internal/logger"
	"github.com/krrish175-byte/java-maven-build-runner/internal/maven"
)

// Version information
var (
	version = "1.0.0"
	banner  = `
   ___                  __  ___                    ___      _ __   __
  / _ \___ __  _____ _  /  |/  /__ __  _____ ___  / _ )__ __(_) /__/ /__ ____
 / // / _ '/ |/ / _ '/ / /|_/ / _ '/ |/ / -_) _ \/ _  / // / / / _  / -_) __/
/____/\_,_/|___/\_,_/ /_/  /_/\_,_/|___/\__/_//_/____/\_,_/_/_/\_,_/\__/_/
                                                                    v%s
`
)

// Config holds the application configuration
type Config struct {
	RepoURL    string
	Token      string
	OutputFile string
	SkipTests  bool
	Cleanup    bool
	MavenOpts  string
}

func main() {
	// Print banner
	fmt.Printf(banner, version)
	fmt.Println()

	// Parse flags
	config := parseFlags()

	// Validate config
	if err := validateConfig(config); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		flag.Usage()
		os.Exit(1)
	}

	// Run the build
	exitCode := run(config)
	os.Exit(exitCode)
}

func parseFlags() *Config {
	config := &Config{}

	flag.StringVar(&config.RepoURL, "repo", "", "GitHub repository URL (required)")
	flag.StringVar(&config.RepoURL, "r", "", "GitHub repository URL (shorthand)")

	flag.StringVar(&config.Token, "token", "", "GitHub Personal Access Token (optional for public repos)")
	flag.StringVar(&config.Token, "t", "", "GitHub Personal Access Token (shorthand)")

	flag.StringVar(&config.OutputFile, "output", "build.log", "Output log file path")
	flag.StringVar(&config.OutputFile, "o", "build.log", "Output log file path (shorthand)")

	flag.BoolVar(&config.SkipTests, "skip-tests", false, "Skip running tests during build")
	flag.BoolVar(&config.Cleanup, "cleanup", true, "Clean up cloned repository after build")
	flag.StringVar(&config.MavenOpts, "maven-opts", "", "Additional Maven options (e.g., -Xmx512m)")

	// Check for token in environment variable
	if envToken := os.Getenv("GITHUB_TOKEN"); envToken != "" && config.Token == "" {
		config.Token = envToken
	}

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s --repo https://github.com/spring-projects/spring-petclinic\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -r owner/repo -t ghp_xxxx -o output.log\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  GITHUB_TOKEN=ghp_xxxx %s -r owner/repo\n", os.Args[0])
	}

	flag.Parse()
	return config
}

func validateConfig(config *Config) error {
	if config.RepoURL == "" {
		return fmt.Errorf("repository URL is required")
	}
	return nil
}

func run(config *Config) int {
	// Initialize logger
	absOutputPath, err := filepath.Abs(config.OutputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving output path: %v\n", err)
		return 1
	}

	log, err := logger.New(absOutputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating logger: %v\n", err)
		return 1
	}
	defer log.Close()

	log.Info("Starting Java Maven Build Runner v%s", version)
	log.Info("Repository: %s", config.RepoURL)
	log.Info("Output log: %s", absOutputPath)
	log.Divider()

	// Step 1: Detect environment
	log.Step(1, "Detecting build environment...")
	maven.DetectJavaVersion(log)

	// Step 2: Clone repository
	log.Step(2, "Cloning repository...")
	cloneOpts := git.CloneOptions{
		RepoURL: config.RepoURL,
		Token:   config.Token,
		Logger:  log,
	}

	repoDir, err := git.Clone(cloneOpts)
	if err != nil {
		log.Error("Failed to clone repository: %v", err)
		return 1
	}

	// Cleanup on exit if requested
	if config.Cleanup {
		defer git.Cleanup(repoDir, log)
	} else {
		log.Info("Repository cloned to: %s (cleanup disabled)", repoDir)
	}

	// Step 3: Detect Maven version
	log.Step(3, "Detecting Maven version...")
	maven.DetectMavenVersion(repoDir, log)

	// Step 4: Run Maven build
	log.Step(4, "Running Maven build...")
	buildOpts := maven.BuildOptions{
		ProjectDir: repoDir,
		Goals:      []string{"clean", "install"},
		Logger:     log,
		SkipTests:  config.SkipTests,
		MavenOpts:  config.MavenOpts,
	}

	result, err := maven.Build(buildOpts)
	if err != nil {
		log.Error("Build failed: %v", err)
		return 1
	}

	// Step 5: Report results
	log.Step(5, "Build completed!")
	log.Divider()

	if result.Success {
		log.Success("BUILD SUCCESSFUL")
	} else {
		log.Error("BUILD FAILED (exit code: %d)", result.ExitCode)
	}

	log.Info("Duration: %s", formatDuration(result.Duration))
	log.Info("Full build log saved to: %s", absOutputPath)

	if result.Success {
		return 0
	}
	return 1
}

// formatDuration formats a duration in a human-readable way
func formatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	minutes := int(d.Minutes())
	seconds := int(d.Seconds()) % 60
	return fmt.Sprintf("%dm %ds", minutes, seconds)
}
