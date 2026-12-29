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

- **多端原生支持（fnOS / Windows / macOS / Linux）**：
  - **飞牛 OS**：提供 `amd64`（`x86`）与 `arm64`（`arm`）双架构 `.fpk` 包，以 `iframe` 形式嵌入飞牛桌面；通过 `X-Trim-Userid` 实现多用户数据与会话隔离。
  - **Windows 桌面端**：基于 Wails v2 + 系统内置 WebView2 构建无边框原生窗口，提供 `amd64` 与 `arm64` 单文件版本，免安装、不写软件注册表，配置与凭据保存在 `%AppData%\ryo-ssh\`；默认同步开启本机 Web 监听（`127.0.0.1:8822`），可在设置或命令行（`--listen` / `--no-web`）切换仅本机、局域网或关闭。
  - **macOS 独立版**：提供 Intel（`amd64`）与 Apple Silicon（`arm64`）双架构单二进制包，附带可双击启动并自动打开浏览器的 `Ryo SSH.command`。
  - **通用 Linux 独立版**：不依赖飞牛环境，单二进制可直接运行在各类 Linux 发行版（`amd64` / `arm64` / `armv7` / `loong64` / `riscv64`），开箱监听本地 `127.0.0.1:8822` 提供 Web SSH & SFTP。
- **凭据加密与 OpenSSH 导入/导出**：本地 `master.key` + `HKDF-SHA256` 派生分用户密钥，以 `AES-256-GCM` 加密保存密码、SSH 私钥及口令；支持跨主机可复用凭据库、可选 `Argon2id` 主密码锁、跳板机（`ProxyJump`），以及 `~/.ssh/config` 批量导入与脱敏导出。
- **多终端工作区**：离线内嵌 `@xterm/xterm`，支持多标签拖拽排序、单屏/左右/上下/四分屏、多会话同步广播输入、输出搜索（`Ctrl+F`）、64KB 回滚缓冲及断线重连。
- **SFTP 与在线编辑**：内置远端目录浏览、拖拽上传、下载、新建/重命名/删除与 2MB 以内文本在线编辑。
- **无 Agent 监控 & 快捷命令**：复用 SSH 连接采集 CPU/内存/磁盘/网速/负载/延迟；支持分类快捷命令及 `{{参数}}` 变量。
- **外观与图标**：内置 18 种系统与基础设施图标、深浅色界面、9 套终端配色及移动端虚拟键位栏。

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
