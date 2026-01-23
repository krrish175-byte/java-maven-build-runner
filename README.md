# Java Maven Build Runner

A standalone Go-based tool to clone, build, and capture logs for Java Maven projects from GitHub.

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-green.svg)

## Overview

Java Maven Build Runner is a standalone automation tool written in Go that:

- 📦 **Clones** Java Maven projects from GitHub (public or private)
- 🔨 **Builds** projects using `mvn clean install`
- 📝 **Captures** detailed build logs to a file
- 🐳 **Runs** anywhere via Docker

The tool is designed to work across a wide range of real-world Java codebases, handling common variations in Maven project structure while providing clear, reproducible build results.

---

## Quick Start

### Option 1: Run with Docker (Recommended)

```bash
# Build the Docker image
docker build -t maven-build-runner .

# Run with a public repository
docker run -v $(pwd)/output:/output maven-build-runner \
  --repo https://github.com/spring-projects/spring-petclinic \
  --output /output/build.log

# Run with a private repository  
docker run -v $(pwd)/output:/output \
  -e GITHUB_TOKEN=ghp_your_token_here \
  maven-build-runner \
  --repo https://github.com/your-org/private-repo \
  --output /output/build.log
```

### Option 2: Using Docker Compose

```bash
# Set your GitHub token (optional for public repos)
export GITHUB_TOKEN=ghp_your_token_here

# Run with docker-compose
docker-compose run build-runner \
  --repo https://github.com/spring-projects/spring-petclinic \
  --output /output/build.log
```

### Option 3: Run Locally (Requires Go, Java, Maven)

```bash
# Build the Go binary
go build -o maven-build-runner .

# Run directly
./maven-build-runner --repo https://github.com/spring-projects/spring-petclinic
```

---

## Command Line Options

| Flag | Short | Description | Default |
|------|-------|-------------|---------|
| `--repo` | `-r` | GitHub repository URL (required) | - |
| `--token` | `-t` | GitHub Personal Access Token | `$GITHUB_TOKEN` |
| `--output` | `-o` | Output log file path | `build.log` |
| `--skip-tests` | - | Skip running tests during build | `false` |
| `--cleanup` | - | Clean up cloned repo after build | `true` |
| `--maven-opts` | - | Additional Maven JVM options | - |

### Examples

```bash
# Basic usage with public repo
./maven-build-runner --repo https://github.com/spring-projects/spring-petclinic

# Short form with owner/repo syntax
./maven-build-runner -r spring-projects/spring-petclinic

# Skip tests for faster builds
./maven-build-runner -r spring-projects/spring-petclinic --skip-tests

# Custom output file
./maven-build-runner -r spring-projects/spring-petclinic -o my-build.log

# With GitHub token for private repos
./maven-build-runner -r my-org/private-repo -t ghp_xxxxxxxxxxxx

# Using environment variable for token
export GITHUB_TOKEN=ghp_xxxxxxxxxxxx
./maven-build-runner -r my-org/private-repo
```

---

## Creating a GitHub Personal Access Token

A GitHub Personal Access Token (PAT) is required for:
- 🔒 Cloning **private repositories**
- 🚀 Avoiding **rate limits** on public repositories

### Steps to Create a Token

1. Go to [GitHub Settings → Developer settings → Personal access tokens → Tokens (classic)](https://github.com/settings/tokens)

2. Click **"Generate new token (classic)"**

3. Configure the token:
   - **Note**: Give it a descriptive name like "maven-build-runner"
   - **Expiration**: Choose based on your needs
   - **Scopes**: Select the following:
     - ✅ `repo` (Full control of private repositories)

4. Click **"Generate token"**

5. **Copy the token immediately** - you won't be able to see it again!

### Using the Token

```bash
# Option 1: Pass directly as flag
./maven-build-runner -r owner/repo -t ghp_xxxxxxxxxxxx

# Option 2: Set as environment variable
export GITHUB_TOKEN=ghp_xxxxxxxxxxxx
./maven-build-runner -r owner/repo

# Option 3: With Docker
docker run -e GITHUB_TOKEN=ghp_xxxx maven-build-runner -r owner/repo
```

> ⚠️ **Security Note**: Never commit your token to version control. Use environment variables or secrets management.

---

## Project Structure

```
java-maven-build-runner/
├── main.go                    # CLI entry point
├── internal/
│   ├── git/
│   │   └── clone.go           # Git clone operations
│   ├── maven/
│   │   └── build.go           # Maven build execution
│   └── logger/
│       └── logger.go          # Logging utilities
├── Dockerfile                 # Docker image definition
├── docker-compose.yml         # Docker Compose config
├── go.mod                     # Go module definition
└── README.md                  # This file
```

---

## How It Works

```
┌─────────────────────────────────────────────────────────┐
│                  Java Maven Build Runner                │
└─────────────────────────────────────────────────────────┘
                           │
           ┌───────────────┼───────────────┐
           ▼               ▼               ▼
    ┌─────────────┐ ┌─────────────┐ ┌─────────────┐
    │  1. Clone   │ │  2. Build   │ │  3. Report  │
    │             │ │             │ │             │
    │ Authenticate│ │ mvn clean   │ │ Save logs   │
    │ with token  │ │ install     │ │ to file     │
    └─────────────┘ └─────────────┘ └─────────────┘
```

### Build Process

1. **Clone**: Shallow clone (`--depth 1`) with optional authentication
2. **Detect**: Check Java and Maven versions
3. **Build**: Execute `mvn clean install -B -e`
4. **Capture**: Stream output to console and log file
5. **Cleanup**: Remove cloned repository (optional)

---

## Tested Repositories

The tool has been tested with these public Maven projects:

| Repository | Description |
|------------|-------------|
| [spring-petclinic](https://github.com/spring-projects/spring-petclinic) | Spring Boot sample application |
| [junit5-samples](https://github.com/junit-team/junit5-samples) | JUnit 5 sample projects |
| [google-java-format](https://github.com/google/google-java-format) | Google's Java formatter |

---

## Troubleshooting

### Build fails with "pom.xml not found"
The repository might not be a Maven project, or the pom.xml is in a subdirectory.

### Authentication errors
- Verify your GitHub token is correct
- Ensure the token has `repo` scope for private repositories
- Check if the token has expired

### Maven version issues
The tool uses the Maven version installed in the Docker container (Maven 3.x). If a project requires a specific Maven version, you may need to modify the Dockerfile.

### Out of memory errors
Increase Maven heap space:
```bash
./maven-build-runner -r owner/repo --maven-opts "-Xmx1024m"
```

---

## Development

### Building Locally

```bash
# Install dependencies
go mod tidy

# Build
go build -o maven-build-runner .

# Run tests
go test ./...
```

### Building Docker Image

```bash
docker build -t maven-build-runner .
```

---

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
