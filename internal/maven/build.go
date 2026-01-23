package maven

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/krrish175-byte/java-maven-build-runner/internal/logger"
)

// BuildResult contains the result of a Maven build
type BuildResult struct {
	Success   bool
	Duration  time.Duration
	ExitCode  int
	OutputLog string
}

// BuildOptions contains options for running a Maven build
type BuildOptions struct {
	ProjectDir string
	Goals      []string
	Logger     *logger.Logger
	SkipTests  bool
	MavenOpts  string
}

// Build runs Maven build on the specified project
func Build(opts BuildOptions) (*BuildResult, error) {
	startTime := time.Now()

	// Verify project directory exists
	if _, err := os.Stat(opts.ProjectDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("project directory does not exist: %s", opts.ProjectDir)
	}

	// Look for pom.xml
	pomPath := filepath.Join(opts.ProjectDir, "pom.xml")
	if _, err := os.Stat(pomPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("pom.xml not found in project directory: %s", opts.ProjectDir)
	}

	opts.Logger.Success("Found pom.xml in project directory")

	// Determine Maven executable
	mvnCmd := getMavenCommand()

	// Default goals if not specified
	goals := opts.Goals
	if len(goals) == 0 {
		goals = []string{"clean", "install"}
	}

	// Build command arguments
	args := goals

	// Add skip tests flag if requested
	if opts.SkipTests {
		args = append(args, "-DskipTests")
	}

	// Add batch mode for non-interactive output
	args = append(args, "-B")

	// Add error stack traces for debugging
	args = append(args, "-e")

	opts.Logger.Info("Running: %s %s", mvnCmd, strings.Join(args, " "))
	opts.Logger.Divider()

	// Create command
	cmd := exec.Command(mvnCmd, args...)
	cmd.Dir = opts.ProjectDir

	// Set Maven options if provided
	if opts.MavenOpts != "" {
		cmd.Env = append(os.Environ(), "MAVEN_OPTS="+opts.MavenOpts)
	}

	// Create pipes for stdout and stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	// Start the command
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start Maven: %w", err)
	}

	// Stream output
	var outputBuilder strings.Builder
	outputChan := make(chan string, 100)
	doneChan := make(chan bool, 2)

	// Stream stdout
	go streamOutput(stdout, outputChan, doneChan)
	// Stream stderr
	go streamOutput(stderr, outputChan, doneChan)

	// Collect and log output
	go func() {
		for line := range outputChan {
			outputBuilder.WriteString(line)
			outputBuilder.WriteString("\n")

			// Write to multi-writer (console + file)
			fmt.Fprintln(opts.Logger.GetMultiWriter(), line)
		}
	}()

	// Wait for both streams to complete
	<-doneChan
	<-doneChan
	close(outputChan)

	// Wait for command to complete
	err = cmd.Wait()

	opts.Logger.Divider()

	duration := time.Since(startTime)

	result := &BuildResult{
		Success:   err == nil,
		Duration:  duration,
		OutputLog: outputBuilder.String(),
	}

	// Get exit code
	if exitErr, ok := err.(*exec.ExitError); ok {
		result.ExitCode = exitErr.ExitCode()
	} else if err == nil {
		result.ExitCode = 0
	}

	return result, nil
}

// streamOutput reads from a reader and sends lines to a channel
func streamOutput(r io.Reader, output chan<- string, done chan<- bool) {
	scanner := bufio.NewScanner(r)
	// Increase buffer size for long lines
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		output <- scanner.Text()
	}
	done <- true
}

// getMavenCommand returns the appropriate Maven command for the OS
func getMavenCommand() string {
	// Check for Maven wrapper first
	if runtime.GOOS == "windows" {
		if _, err := os.Stat("mvnw.cmd"); err == nil {
			return ".\\mvnw.cmd"
		}
	} else {
		if _, err := os.Stat("mvnw"); err == nil {
			return "./mvnw"
		}
	}

	// Fall back to system Maven
	if runtime.GOOS == "windows" {
		return "mvn.cmd"
	}
	return "mvn"
}

// DetectMavenVersion detects the Maven version being used
func DetectMavenVersion(projectDir string, log *logger.Logger) (string, error) {
	mvnCmd := getMavenCommand()

	cmd := exec.Command(mvnCmd, "--version")
	cmd.Dir = projectDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to detect Maven version: %w", err)
	}

	// Parse version from output (first line typically contains version)
	lines := strings.Split(string(output), "\n")
	if len(lines) > 0 {
		log.Info("Maven version: %s", strings.TrimSpace(lines[0]))
		return strings.TrimSpace(lines[0]), nil
	}

	return "unknown", nil
}

// DetectJavaVersion detects the Java version being used
func DetectJavaVersion(log *logger.Logger) (string, error) {
	cmd := exec.Command("java", "-version")

	// Java -version outputs to stderr
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to detect Java version: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) > 0 {
		log.Info("Java version: %s", strings.TrimSpace(lines[0]))
		return strings.TrimSpace(lines[0]), nil
	}

	return "unknown", nil
}
