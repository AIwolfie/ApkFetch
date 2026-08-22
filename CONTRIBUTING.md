# Contributing to APKFetch

Thank you for your interest in contributing to APKFetch!

## Development Setup

### Prerequisites
- Go 1.22 or higher
- Git

### Build & Run Locally
```bash
git clone https://github.com/AIwolfie/ApkFetch.git
cd apkfetch
go mod download
go build -o apkfetch main.go
```

### Running Tests
```bash
go test -v ./...
```

### Code Guidelines
1. Ensure all new features have accompanying unit/integration tests in `tests/`.
2. Format code with `go fmt ./...`.
3. Adhere to the clean separation between CLI, Auth, Play Store, Downloader, and Config modules.
4. Never log or leak authentication secrets or tokens.

