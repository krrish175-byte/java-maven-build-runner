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

type BuildResult struct {
	Success   bool
	Duration  time.Duration
	ExitCode  int
	OutputLog string
}

type BuildOptions struct {
	ProjectDir string
	Goals      []string
	Logger     *logger.Logger
	SkipTests  bool
	MavenOpts  string
}

func Build(opts BuildOptions) (*BuildResult, error) {
	startTime := time.Now()

	if _, err := os.Stat(opts.ProjectDir); os.IsNotExist(err) {
		return nil, fmt.Errorf("project directory does not exist: %s", opts.ProjectDir)
	}

	pomPath := filepath.Join(opts.ProjectDir, "pom.xml")
	if _, err := os.Stat(pomPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("pom.xml not found in project directory: %s", opts.ProjectDir)
	}

	opts.Logger.Success("Found pom.xml in project directory")

	mvnCmd := getMavenCommand()

	goals := opts.Goals
	if len(goals) == 0 {
		goals = []string{"clean", "install"}
	}

	args := goals

	if opts.SkipTests {
		args = append(args, "-DskipTests")
	}

	args = append(args, "-B")

	args = append(args, "-e")

	opts.Logger.Info("Running: %s %s", mvnCmd, strings.Join(args, " "))
	opts.Logger.Divider()

	cmd := exec.Command(mvnCmd, args...)
	cmd.Dir = opts.ProjectDir

	if opts.MavenOpts != "" {
		cmd.Env = append(os.Environ(), "MAVEN_OPTS="+opts.MavenOpts)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stdout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("failed to start Maven: %w", err)
	}

	var outputBuilder strings.Builder
	outputChan := make(chan string, 100)
	doneChan := make(chan bool, 2)

	go streamOutput(stdout, outputChan, doneChan)
	go streamOutput(stderr, outputChan, doneChan)

	go func() {
		for line := range outputChan {
			outputBuilder.WriteString(line)
			outputBuilder.WriteString("\n")

			fmt.Fprintln(opts.Logger.GetMultiWriter(), line)
		}
	}()

	<-doneChan
	<-doneChan
	close(outputChan)

	err = cmd.Wait()

	opts.Logger.Divider()

	duration := time.Since(startTime)

	result := &BuildResult{
		Success:   err == nil,
		Duration:  duration,
		OutputLog: outputBuilder.String(),
	}

	if exitErr, ok := err.(*exec.ExitError); ok {
		result.ExitCode = exitErr.ExitCode()
	} else if err == nil {
		result.ExitCode = 0
	}

	return result, nil
}

func streamOutput(r io.Reader, output chan<- string, done chan<- bool) {
	scanner := bufio.NewScanner(r)
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 1024*1024)

	for scanner.Scan() {
		output <- scanner.Text()
	}
	done <- true
}

func getMavenCommand() string {
	if runtime.GOOS == "windows" {
		if _, err := os.Stat("mvnw.cmd"); err == nil {
			return ".\\mvnw.cmd"
		}
	} else {
		if _, err := os.Stat("mvnw"); err == nil {
			return "./mvnw"
		}
	}

	if runtime.GOOS == "windows" {
		return "mvn.cmd"
	}
	return "mvn"
}

func DetectMavenVersion(projectDir string, log *logger.Logger) (string, error) {
	mvnCmd := getMavenCommand()

	cmd := exec.Command(mvnCmd, "--version")
	cmd.Dir = projectDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to detect Maven version: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) > 0 {
		log.Info("Maven version: %s", strings.TrimSpace(lines[0]))
		return strings.TrimSpace(lines[0]), nil
	}

	return "unknown", nil
}

func DetectJavaVersion(log *logger.Logger) (string, error) {
	cmd := exec.Command("java", "-version")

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
