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

### Platform Coverage

| Platform | Package & Notes |
| --- | --- |
| **fnOS** | Native `.fpk` packages (`amd64` / `arm64`) integrated into the fnOS desktop, with isolated storage and sessions per fnOS account |
| **Windows Desktop** | Frameless portable `.exe` (`x64` / `ARM64`) powered by system WebView2, with optional local or LAN Web access |
| **macOS** | Standalone archives for Intel and Apple Silicon, bundled with `Ryo SSH.command` for one-click launch |
| **Linux & Docker** | Single binaries for `amd64` / `arm64` / `armv7` / `loong64` / `riscv64`, plus a ready-to-run `docker compose` setup |

### Workspace & Everyday Tools

- **Tabs & Split Panes**: Drag to reorder terminal tabs, switch between `1x1`, `1x2`, `2x1`, and `2x2` split views, search output, or broadcast input across selected sessions.
- **Built-in SFTP**: Browse remote directories right in the sidebar, drag-and-drop upload, download, rename, and edit small config files inline.
- **Adaptive Status Bar**: Samples host metrics over the existing SSH connection—temperature sensors and NVIDIA/DRM GPUs show up automatically when detected, and stay hidden when unavailable.
- **Command Snippets**: Organize reusable commands by category with `{{param}}` prompts before execution.

### Security & Customization

- **Encrypted Credential Vault**: Passwords, private keys, passphrases, and `ProxyJump` settings are encrypted on disk with `AES-256-GCM`, with an optional `Argon2id` master-password lock.
- **OpenSSH Compatibility**: Import existing entries from `~/.ssh/config`, or export sanitized connection profiles for standard SSH clients.
- **Themes, Icons & Language**: Includes 18 host icons, light/dark themes, 9 terminal color schemes, a mobile touch keybar, automatic Chinese/English UI switching, and GitHub update notifications.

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
