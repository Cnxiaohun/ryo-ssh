<div align="center">
  <img src="packaging/fpk/ryo-ssh/ICON_256.PNG" width="96" height="96" alt="Ryo SSH" />
  <h1>Ryo SSH</h1>
  <p>Cross-platform lightweight Web SSH &amp; SFTP client for fnOS, Windows, macOS, Linux, and Docker</p>
  <p>
    <a href="https://ryo.hvncloud.com">Homepage</a> ·
    <a href="docs/GUIDE.md">User Guide (zh-CN)</a> ·
    <a href="https://github.com/Cnxiaohun/ryo-ssh/releases">Releases (fnOS / Windows / macOS / Linux)</a> ·
    <a href="README.md">简体中文</a>
  </p>
</div>

Built with a single Go binary and an offline embedded frontend—no external runtime required; a `Dockerfile` and `docker-compose.yml` are also included. Targets **fnOS (`amd64` / `arm64` `.fpk`)**, **Windows frameless desktop (`x64` / `ARM64` `.exe`)**, **macOS (Intel / Apple Silicon)**, **generic Linux (5 architectures)**, and **Docker**.

> For detailed installation flags, per-platform storage paths, network exposure security guidelines, and upgrade/uninstall instructions, see **[User Guide](docs/GUIDE.md)**.

## UI Preview

<div align="center">
  <img src="docs/preview.png" alt="Ryo SSH UI Preview (Split Terminals + Live Monitor + SFTP)" width="100%" />
</div>

## Features

- Available as fnOS `.fpk` packages, frameless Windows desktop executables (WebView2), macOS & Linux single binaries, and Docker images
- Drag-to-reorder tabs, `1x1` / `1x2` / `2x1` / `2x2` split panes, terminal search (`Ctrl+F`), and multi-session broadcast input
- Built-in SFTP sidebar for browsing, drag-and-drop uploads, downloads, and inline editing of small config files
- Agentless host monitoring over the active SSH connection, automatically showing temperature sensors and NVIDIA/DRM GPUs when available
- Encrypted credential storage (`AES-256-GCM`) with reusable credentials, optional `Argon2id` master-password lock, and `ProxyJump` support
- Batch import from `~/.ssh/config` and sanitized config export without secrets
- Categorized command snippets with `{{param}}` prompts, 18 host icons, light/dark themes, and 9 terminal color schemes
- Chinese & English UI switching (auto-detected from system language), mobile virtual keybar, and GitHub release update notifications

## Repository Layout

```text
├── cmd/
│   ├── ryo-ssh/           # fnOS / Linux / macOS / Docker server entrypoint (Unix Socket / TCP / Healthcheck)
│   └── ryo-ssh-desktop/   # Windows native desktop entrypoint (Wails v2 / WebView2)
├── internal/
│   ├── auth/              # fnOS gateway identity extractor
│   ├── crypto/            # AES-256-GCM / HKDF / Argon2id cryptography
│   ├── store/             # Encrypted per-user vault & OpenSSH config import/export
│   ├── sshmgr/            # SSH dialing, PTY session buffer, SFTP, and agentless metrics
│   ├── server/            # HTTP / WebSocket routing and APIs
│   └── web/               # Embedded static SPA and offline xterm.js assets
├── packaging/
│   ├── build_all.sh       # Build all platform release artifacts into dist/
│   ├── source_icon.png    # Shared source icon across platforms
│   ├── fpk/               # fnOS .fpk packaging script, manifest, and lifecycle scripts
│   ├── windows/           # Windows icons, manifest resources, and amd64/arm64 build script
│   ├── macos/             # macOS Intel / Apple Silicon build script
│   ├── linux/             # Generic Linux multi-arch tarball build script
│   └── docker/            # Docker image build and offline export script
├── docs/                  # Static homepage, UI preview, and user guide (GUIDE.md)
├── Dockerfile             # Multi-stage, multi-arch Docker image definition
└── docker-compose.yml     # Ready-to-use Docker Compose setup
```

## Build from Source

Requirements: Go 1.24+, `fnpack`, `ffmpeg` (or Python 3).

```bash
go test ./...
bash packaging/build_all.sh             # Build all platform artifacts into dist/
bash packaging/fpk/build_fpk.sh         # Build fnOS amd64 / arm64 .fpk
bash packaging/windows/build_windows.sh # Cross-compile Windows amd64 / arm64 .exe
bash packaging/linux/build_linux.sh     # Cross-compile generic Linux .tar.gz
bash packaging/macos/build_macos.sh     # Cross-compile macOS Intel / Apple Silicon .tar.gz
docker compose up -d --build            # Build and start via Docker Compose
```

All build outputs are placed in `dist/`.

## License

Released under the [GNU General Public License v3.0 (GPL-3.0)](LICENSE).
