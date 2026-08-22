# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-08-22

### Added
- Core Google Play Store authentication via browser-based OAuth 2.0 PKCE flow (`apkfetch login`).
- Machine-encrypted local credential keystore with AES-256-GCM (`pkg/auth/keystore.go`).
- Complete application metadata inspection command (`apkfetch info <url-or-package>`).
- Full package resolution and download support for single APK and Android App Bundle split APKs (`apkfetch download`).
- Resumable chunked downloader with automatic retry, exponential backoff, SHA-256 verification, and atomic commit (`pkg/downloader`).
- Target device architecture selection (`--abi arm64-v8a`, `armeabi-v7a`, `x86_64`, `x86`).
- Configuration management commands (`apkfetch config get/set/list`).
- Session inspection and logout commands (`apkfetch whoami`, `apkfetch logout`).
- Global JSON output mode (`--json`) for automation.
- Cross-platform release workflows for macOS, Linux, and Windows.

