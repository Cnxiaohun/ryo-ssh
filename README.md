<div align="center">
  <img src="packaging/fpk/ryo-ssh/ICON_256.PNG" width="96" height="96" alt="Ryo SSH" />
  <h1>Ryo SSH</h1>
  <p>面向飞牛 OS（fnOS）、Windows、macOS、Linux 与 Docker 的跨平台轻量级 Web SSH 与 SFTP 客户端</p>
  <p>
    <a href="https://ryo.hvncloud.com">项目主页</a> ·
    <a href="docs/GUIDE.md">使用说明</a> ·
    <a href="https://github.com/Cnxiaohun/ryo-ssh/releases">下载发布包 (fnOS / Windows / macOS / Linux)</a> ·
    <a href="README.en.md">English</a>
  </p>
</div>

采用 Go 单二进制与离线内嵌前端构建，无需外部运行时；同时提供 `Dockerfile` 与 `docker-compose.yml`。现已覆盖 **飞牛 OS（`amd64` / `arm64` `.fpk`）**、**Windows 无边框桌面（`x64` / `ARM64` `.exe`）**、**macOS（Intel / Apple Silicon）**、**通用 Linux 5 架构单二进制** 与 **Docker**。

> 详细安装参数、多端存储路径、安全暴露建议与升级卸载说明见：**[使用说明](docs/GUIDE.md)**

## 界面预览

<div align="center">
  <img src="docs/preview.png" alt="Ryo SSH 界面预览（分屏终端 + 实时监控 + SFTP）" width="100%" />
</div>

## 功能特性

### 多端覆盖

| 平台 | 形态与说明 |
| --- | --- |
| **飞牛 OS (fnOS)** | 原生 `.fpk`（`amd64` / `arm64`），直接集成到飞牛桌面，按飞牛账号隔离配置与会话 |
| **Windows 桌面** | 无边框单文件 `.exe`（`x64` / `ARM64`），基于系统 WebView2 免安装运行，可选开启本机或局域网 Web 访问 |
| **macOS** | Intel 与 Apple Silicon 独立压缩包，附带 `Ryo SSH.command`，双击即可拉起浏览器使用 |
| **Linux & Docker** | 提供 `amd64` / `arm64` / `armv7` / `loong64` / `riscv64` 单文件二进制，以及 `docker compose` 一键部署 |

### 终端与日常操作

- **多标签与分屏工作区**：支持顶部标签拖拽排序，以及单屏、左右、上下、四分屏视图，多个终端可以同步广播输入命令。
- **内置 SFTP 文件管理**：侧栏可直接浏览远端目录，支持拖拽上传、下载、重命名和在线编辑小型配置文件。
- **自适应状态栏**：复用当前 SSH 连接低频读取主机状态——有温度传感器或显卡（NVIDIA / DRM）时自动展示温度与 GPU，没有则自动隐藏，不占版面。
- **快捷命令模板**：按分类整理常用命令，支持 `{{变量}}` 参数占位，点一下填入参数就能直接执行。

### 安全与个性化

- **凭据加密保存**：密码、SSH 私钥、口令和跳板机（`ProxyJump`）统一使用 `AES-256-GCM` 加密落盘，可额外开启 `Argon2id` 主密码锁。
- **OpenSSH 配置互通**：支持从本地 `~/.ssh/config` 批量导入主机，也可一键导出脱敏后的标准配置。
- **界面定制与多语言**：内置 18 种主机图标、深浅色主题、9 套终端配色及移动端虚拟按键栏；支持中 / 英文界面（默认跟随系统语言）与 GitHub 新版本提醒。

## 目录结构

```text
├── cmd/
│   ├── ryo-ssh/           # 飞牛 OS / 通用服务端入口（Unix Socket / TCP / 健康检查）
│   └── ryo-ssh-desktop/   # Windows 原生桌面端入口（Wails v2 / WebView2）
├── internal/
│   ├── auth/              # 飞牛统一网关身份提取
│   ├── crypto/            # AES-256-GCM / HKDF / Argon2id 加密模块
│   ├── store/             # 分用户加密配置存储与 SSH Config 导入导出
│   ├── sshmgr/            # SSH 拨号、PTY 会话缓冲、SFTP 与监控采集
│   ├── server/            # HTTP / WebSocket 路由与 API
│   └── web/               # 内嵌静态前端与离线 xterm.js
├── packaging/
│   ├── build_all.sh       # 一键编出全平台构建包
│   ├── source_icon.png    # 各平台共用源图标
│   ├── fpk/               # 飞牛 OS .fpk 打包脚本、清单与生命周期脚本
│   ├── windows/           # Windows 图标资源与多架构交叉编译脚本（amd64 / arm64）
│   ├── macos/             # macOS Intel / Apple Silicon 打包脚本
│   ├── linux/             # 通用 Linux 多架构单二进制打包脚本
│   └── docker/            # Docker 镜像构建与导出脚本
├── docs/                  # 静态主页与使用说明 (GUIDE.md)
├── Dockerfile             # 多阶段多架构 Docker 镜像定义
└── docker-compose.yml     # Docker Compose 一键启动配置
```

## 源码构建

环境要求：Go 1.24+、`fnpack`、`ffmpeg`（或 Python 3）。

```bash
go test ./...
bash packaging/build_all.sh             # 一键构建全平台包至 dist/
bash packaging/fpk/build_fpk.sh         # 仅打包飞牛 amd64 / arm64 .fpk
bash packaging/windows/build_windows.sh # 仅编译 Windows amd64 / arm64 .exe
bash packaging/linux/build_linux.sh     # 仅编译通用 Linux 多架构 .tar.gz
bash packaging/macos/build_macos.sh     # 仅编译 macOS Intel / M 系列 .tar.gz
docker compose up -d --build            # 使用 Docker Compose 本地构建并启动
```

打包产物输出至 `dist/`。

## 开源协议

本项目采用 [GNU General Public License v3.0 (GPL-3.0)](LICENSE) 开源。
