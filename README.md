<div align="center">

# ⚡ APKFetch

### The High-Performance, Cross-Platform Google Play Downloader CLI

[![GitHub Release](https://img.shields.io/github/v/release/apkfetch/apkfetch?style=for-the-badge&logo=github&color=3b82f6)](https://github.com/apkfetch/apkfetch/releases)
[![Build Status](https://img.shields.io/github/actions/workflow/status/apkfetch/apkfetch/test.yml?branch=main&style=for-the-badge&logo=githubactions&logoColor=white&color=22c55e)](https://github.com/apkfetch/apkfetch/actions)
[![Go Report Card](https://goreportcard.com/badge/github.com/apkfetch/apkfetch?style=for-the-badge)](https://goreportcard.com/report/github.com/apkfetch/apkfetch)
[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg?style=for-the-badge&color=8b5cf6)](LICENSE)
[![Platform](https://img.shields.io/badge/Platform-macOS%20%7C%20Linux%20%7C%20Windows-gray?style=for-the-badge&logo=android&logoColor=white)](#-supported-platforms)

<p align="center">
  <a href="#-features">Features</a> •
  <a href="#-installation">Installation</a> •
  <a href="#-quick-start">Quick Start</a> •
  <a href="#-commands">Commands</a> •
  <a href="#-split-apks--apks-bundler">Split APKs</a> •
  <a href="#-security--privacy">Security</a> •
  <a href="#-contributing">Contributing</a>
</p>

```
  ____   ____  _  ______ _____ _____ _____ ____ _   _ 
 / _ \ \ / / |/ / |  ___|  ___|_   _/  ___|  _ \ | | |
/ /_\ \ V /| ' /  | |_  | |__   | | \ `--.| | | | |_| |
|  _  |\ / | . \  |  _| |  __|  | |  `--. \ | | |  _  |
| | | || | | |\ \ | |   | |___  | | /\__/ / |_/ / | | |
\_| |_/\_/ \_| \_/ \_|   \____/  \_/ \____/|____/\_| |_/
```

**APKFetch** is a production-grade, zero-telemetry command-line application built to streamline authenticating and downloading Android applications directly from the Google Play Store. It natively handles modern Android App Bundles (Split APKs, architecture-specific binaries, localization resources), hardware profile emulation, resumable chunked streaming, and cryptographic verification.

</div>

---

## ✨ Features

- **🔐 Zero-Friction Browser Authentication**: Seamlessly authenticates via your default browser with Google OAuth 2.0 + PKCE. Never types, prompts for, or handles plaintext Google passwords.
- **🛡️ AES-256-GCM Encrypted Keystore**: Authentication tokens and device IDs are stored with authenticated encryption using hardware/user entropy salts and strict filesystem permissions (`0600`).
- **📦 Android App Bundle & Split APK Resolution**: Automatically negotiates delivery for modern modular apps (`base.apk`, `split_config.arm64_v8a.apk`, `split_config.en.apk`, `split_config.xxhdpi.apk`).
- **🗜️ Native `.apks` Bundler**: Bundles split APK directories directly into single standard `.apks` archive packages with descriptor metadata (`--bundle`).
- **⚡ Resilient Downloader Engine**: Multi-chunk download pipeline featuring automatic HTTP `Range` resume, exponential backoff retry loops, and temporary atomic `.part` commits.
- **🔍 Cryptographic Checksum Validation**: Automatically verifies SHA-256 / SHA-1 checksums and byte boundaries before completing downloads.
- **📱 Dynamic Device Profile Emulation**: Emulate physical devices (`Pixel 7 Pro`, `Galaxy S23`, `Generic x86_64`) to fetch device-specific builds and architectures (`arm64-v8a`, `armeabi-v7a`, `x86_64`, `x86`).
- **🚀 Concurrent Batch Queue**: Process bulk package manifests with worker pools (`apkfetch batch apps.txt --concurrency 4`).
- **🤖 Headless & CI/CD Native**: Full `--json` output across all commands for scriptability, pipeline automation, and container environments.

---

## 💻 Supported Platforms

Standalone, zero-dependency static binaries are provided for all major architectures:

| Operating System | Architecture | Binary Distribution |
| :--- | :--- | :--- |
| **macOS** | Apple Silicon (`arm64`) | `apkfetch-macos-arm64` |
| **macOS** | Intel 64-bit (`x64`) | `apkfetch-macos-x64` |
| **Linux** | AMD64 / x86_64 (`x64`) | `apkfetch-linux-x64` |
| **Linux** | ARM64 / AArch64 (`arm64`) | `apkfetch-linux-arm64` |
| **Windows** | 64-bit (`x64`) | `apkfetch-windows-x64.exe` |

---

## 📦 Installation

### Direct Binary Download (Recommended)

#### macOS / Linux
```bash
# Download the latest binary for your architecture
curl -fsSL https://github.com/apkfetch/apkfetch/releases/latest/download/apkfetch-linux-x64 -o apkfetch

# Make executable and place in PATH
chmod +x apkfetch
sudo mv apkfetch /usr/local/bin/
```

#### Windows (PowerShell)
```powershell
# Download Windows x64 binary
Invoke-WebRequest -Uri "https://github.com/apkfetch/apkfetch/releases/latest/download/apkfetch-windows-x64.exe" -OutFile "apkfetch.exe"

# Optional: Add to PATH
Move-Item -Path ".\apkfetch.exe" -Destination "$env:USERPROFILE\bin\"
```

### Go Install
```bash
go install github.com/apkfetch/apkfetch@latest
```

### Build from Source
```bash
# Clone the repository
git clone https://github.com/apkfetch/apkfetch.git
cd apkfetch

# Build release binary
go build -ldflags="-s -w" -o apkfetch main.go
```

---

## 🚀 Quick Start

### 1. Authenticate with Google Play
```bash
apkfetch login
```
*Your browser opens Google's OAuth consent screen. Once approved, session tokens are securely encrypted into your local keystore.*

### 2. Inspect App Metadata (Without Downloading)
```bash
apkfetch info "https://play.google.com/store/apps/details?id=org.videolan.vlc"
```

```text
┌───────────────────────────────────────────┐
│ VLC for Android                           │
├───────────────────────────────────────────┤
│ Package                  org.videolan.vlc │
│ Version                            3.5.4  │
│ Developer                       Videolabs │
│ Category                     Video Players │
│ Price                                Free │
│ Source                  Google Play Store │
└───────────────────────────────────────────┘
```

### 3. Download App Package (APK / Split APKs)
```bash
apkfetch download "https://play.google.com/store/apps/details?id=com.spotify.music"
```

Terminal live output:
```text
◉ APKFetch v1.0.0
  ✓ Package identified: com.spotify.music
  → Searching Google Play Store...
┌───────────────────────────────────────────┐
│ Spotify: Music and Podcasts               │
├───────────────────────────────────────────┤
│ Package                  com.spotify.music│
│ Version                            8.9.12 │
│ Developer                       Spotify AB│
│ Source                  Google Play Store │
└───────────────────────────────────────────┘
  → Checking account access & device delivery...
  → Preparing download...
Downloading base.apk (42.8 MB)...
  ████████████████████████████████  100%  42.8 MB / 42.8 MB  12.4 MB/s
Downloading split_config.arm64_v8a.apk (15.0 MB)...
  ████████████████████████████████  100%  15.0 MB / 15.0 MB  14.2 MB/s
  ✓ Download verified and complete

Saved to:
  ./downloads/com.spotify.music
```

### 4. Pack into a Single `.apks` Archive
```bash
apkfetch download com.spotify.music --bundle
```
*Produces `./downloads/com.spotify.music.apks` containing all splits and descriptor metadata.*

---

## 🕹️ Command Reference

| Command | Syntax | Description |
| :--- | :--- | :--- |
| **`login`** | `apkfetch login` | Authenticate with Google via secure browser OAuth |
| **`logout`** | `apkfetch logout` | Delete stored credentials and purge session |
| **`whoami`** | `apkfetch whoami` | View active Google account, GSF ID, and device profile |
| **`download`** | `apkfetch download <url\|pkg>` | Download APK or Split APK package |
| **`info`** | `apkfetch info <url\|pkg>` | Fetch store metadata without downloading |
| **`batch`** | `apkfetch batch <file>` | Download multiple packages concurrently from a manifest |
| **`device list`** | `apkfetch device list` | List available Android hardware emulation profiles |
| **`device set`** | `apkfetch device set <name>` | Select active device profile (`Pixel 7 Pro`, `Galaxy S23`, etc.) |
| **`config list`** | `apkfetch config list` | Show all configuration keys and active settings |
| **`config get`** | `apkfetch config get <key>` | Read configuration value |
| **`config set`** | `apkfetch config set <key> <val>` | Update configuration value |
| **`update`** | `apkfetch update` | Check GitHub for newest releases |
| **`version`** | `apkfetch version` | Print version, architecture, and compiler details |

### Download Flags
- `-o, --output <dir>`: Target download directory (default: `./downloads`)
- `-f, --filename <name>`: Custom file name for single APK downloads
- `--abi <arch>`: Target Android device ABI (`arm64-v8a`, `armeabi-v7a`, `x86_64`, `x86`)
- `--bundle`: Automatically bundle Split APKs into a `.apks` zip archive
- `--force`: Overwrite existing local files
- `-y, --yes`: Auto-confirm interactive prompts
- `--json`: Format output as JSON for scripting
- `-v, --verbose`: Enable verbose debugging logs
- `-q, --quiet`: Mute all non-error output

---

## 🧩 Split APKs & APKS Bundler

Modern Android applications use **Android App Bundles (AAB)** where Google Play delivers tailored split APKs instead of a legacy monolithic APK.

APKFetch automatically organizes downloads into clean directories:
```
downloads/
└── com.example.app/
    ├── base.apk
    ├── split_config.arm64_v8a.apk
    ├── split_config.en.apk
    ├── split_config.xxhdpi.apk
    └── metadata.json
```

Or packaged directly with `--bundle`:
```
downloads/
└── com.example.app.apks
```

### Installing Split APKs on Android Devices
Using ADB:
```bash
adb install-multiple base.apk split_config.arm64_v8a.apk split_config.en.apk split_config.xxhdpi.apk
```
Or using [bundletool](https://github.com/google/bundletool):
```bash
bundletool install-apks --apks=com.example.app.apks
```

---

## 🔒 Security & Privacy Architecture

- **No Plaintext Passwords**: APKFetch uses standard OAuth 2.0 PKCE via your browser. It never requests, parses, or stores your Google password.
- **Hardware-Salted AES-256-GCM**: Credentials and session keys are encrypted locally using AES-GCM with keys derived from machine and user-specific hardware identifiers.
- **Strict File Permissions**: Credentials and configuration files are written with restricted file permissions (`0600` on Unix, restricted ACLs on Windows).
- **Path Traversal Protection**: All user input, URLs, package names, and output directories are sanitized against directory traversal exploits (`../`).
- **No Third-Party Telemetry**: Zero analytics, telemetry, or third-party servers. All network requests go strictly to official Google endpoints (`accounts.google.com`, `android.clients.google.com`, `play.google.com`).

---

## 🛠️ Architecture Overview

```
apkfetch/
├── cmd/             # CLI command interface (Cobra)
├── pkg/
│   ├── auth/        # Browser OAuth, PKCE, GSF Checkin, AES Keystore
│   ├── playstore/   # Google Play Client, FDFE protocol, Metadata scraper, APKS bundler
│   ├── downloader/  # Resumable chunked downloader, retry backoff, SHA-256 verifier
│   ├── config/      # OS-specific configuration management
│   └── ui/          # Terminal rendering, ANSI boxes, spinners, JSON formatter
└── tests/           # Unit, integration, and crypto roundtrip test suites
```

---

## 🤝 Contributing

Contributions are warmly welcomed! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for instructions on setting up your local development environment and submitting pull requests.

1. Fork the Project
2. Create your Feature Branch (`git checkout -b feature/AmazingFeature`)
3. Commit your Changes (`git commit -m 'feat: add support for WearOS devices'`)
4. Push to the Branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

---

## 📄 License

APKFetch is open-source software licensed under the [Apache License, Version 2.0](LICENSE).
