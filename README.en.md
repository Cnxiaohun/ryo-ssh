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

- **Cross-Platform Support (fnOS / Windows / macOS / Linux / Docker)**:
  - **fnOS**: Standard `.fpk` packages for `amd64` (`x86`) and `arm64` (`arm`), embedded into the fnOS desktop via `iframe`, with per-user data and session isolation through `X-Trim-Userid`.
  - **Windows Desktop**: Frameless native window powered by Wails v2 + system WebView2 (`amd64` & `arm64`), single-file portable executable with zero software registry config, storing data locally in `%AppData%\ryo-ssh\`. Also enables a local Web listener (`127.0.0.1:8822`) by default, configurable in Settings or via `--listen` / `--no-web` (`local`, `lan`, or `off`).
  - **macOS Standalone**: Prebuilt single-binary archives for Intel (`amd64`) and Apple Silicon (`arm64`), bundled with a double-clickable `Ryo SSH.command` launcher that auto-opens the browser.
  - **Generic Linux Standalone**: Standalone single binary for `amd64`, `arm64`, `armv7`, `loong64`, and `riscv64`—listens on `127.0.0.1:8822` out of the box without requiring fnOS.
- **Encrypted Vault & OpenSSH Import/Export**: Local `master.key` + `HKDF-SHA256` per-user key derivation with `AES-256-GCM` encryption for passwords, SSH private keys, and passphrases. Supports reusable credentials, optional `Argon2id` master-password lock, `ProxyJump` bastion chaining, and batch `~/.ssh/config` import & sanitized export.
- **Multi-Terminal Workspace**: Offline embedded `@xterm/xterm` with drag-to-reorder top tabs, `1x1` / `1x2` / `2x1` / `2x2` split layouts, multi-session broadcast input, terminal search (`Ctrl+F`), 64 KB scrollback buffer, and reconnect.
- **SFTP & Online Editor**: Built-in remote file browser supporting directory navigation, drag-and-drop upload, download, mkdir/rename/delete, and inline editing for text files up to 2 MB.
- **Agentless Monitoring & Snippets**: Reuses the active SSH connection to collect CPU, memory, disk, network throughput, load average, and latency; includes categorized command snippets with `{{param}}` prompts.
- **Themes & Icons**: 18 built-in OS/infrastructure host icons, light/dark UI themes, 9 terminal color schemes, and a touch virtual keybar for mobile viewports.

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
