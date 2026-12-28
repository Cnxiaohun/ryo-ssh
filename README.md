<div align="center">
  <img src="fpk/ryo-ssh/ICON_256.PNG" width="96" height="96" alt="Ryo SSH" />
  <h1>Ryo SSH</h1>
  <p>面向飞牛 OS（fnOS）与 Windows 桌面的轻量级原生 Web SSH 与 SFTP 客户端</p>
  <p>
    <a href="https://ryo.hvncloud.com">项目主页</a> ·
    <a href="docs/GUIDE.md">使用说明</a> ·
    <a href="https://github.com/Cnxiaohun/ryo-ssh/releases">下载安装包 (.fpk / Windows .exe)</a>
  </p>
</div>

采用 Go 单二进制与离线内嵌前端构建，无需 Docker 及外部运行时。目前支持 **飞牛 OS（fnOS）**（通过飞牛统一网关与本地 Unix Domain Socket 原生接入飞牛桌面）与 **Windows 桌面端**（单文件免安装，本地加密存储，不写注册表）。

> 详细安装、功能用法、凭据安全与升级/卸载说明请点击跳转：👉 **[使用说明](docs/GUIDE.md)**

## 功能特性

- **多端原生支持（fnOS & Windows）**：
  - **飞牛 OS**：标准 `.fpk` 打包，以 `iframe` 形式嵌入飞牛桌面；通过 `X-Trim-Userid` 实现多用户数据与会话隔离。
  - **Windows 桌面端**：基于 Wails v2 + 系统内置 WebView2 构建无边框原生窗口，单文件免安装、不写软件注册表，配置与凭据保存在 `%AppData%\ryo-ssh\`。
- **凭据加密与复用**：本地 `master.key` + `HKDF-SHA256` 派生分用户密钥，以 `AES-256-GCM` 加密保存密码、SSH 私钥及口令；支持跨主机可复用凭据库、可选 `Argon2id` 主密码锁、跳板机（`ProxyJump`）与 `~/.ssh/config` 导入。
- **多终端工作区**：离线内嵌 `@xterm/xterm`，支持多标签、单屏/左右/上下/四分屏、多会话同步广播输入、输出搜索（`Ctrl+F`）、64KB 回滚缓冲及断线重连。
- **SFTP 与在线编辑**：内置远端目录浏览、拖拽上传、下载、新建/重命名/删除与 2MB 以内文本在线编辑。
- **无 Agent 监控 & 快捷命令**：复用 SSH 连接采集 CPU/内存/磁盘/网速/负载/延迟；支持分类快捷命令及 `{{参数}}` 变量。
- **外观与图标**：内置 18 种系统与基础设施图标、深浅色界面、9 套终端配色及移动端虚拟键位栏。

## 目录结构

```text
├── cmd/
│   ├── ryo-ssh/           # 飞牛 OS 服务端入口（Unix Socket / TCP / 健康检查）
│   └── ryo-ssh-desktop/   # Windows 原生桌面端入口（Wails v2 / WebView2）
├── desktop/               # Windows 图标资源与交叉编译脚本
├── docs/                  # 静态主页与使用说明 (GUIDE.md)
├── internal/
│   ├── auth/              # 飞牛统一网关身份提取
│   ├── crypto/            # AES-256-GCM / HKDF / Argon2id 加密模块
│   ├── store/             # 分用户加密配置存储与 SSH Config 导入
│   ├── sshmgr/            # SSH 拨号、PTY 会话缓冲、SFTP 与监控采集
│   ├── server/            # HTTP / WebSocket 路由与 API
│   └── web/               # 内嵌静态前端与离线 xterm.js
└── fpk/
    ├── build_fpk.sh       # 编译并打包 .fpk
    └── ryo-ssh/           # fnOS .fpk 清单、生命周期脚本与卸载向导
```

## 源码构建

环境要求：Go 1.24+、`fnpack`、`ffmpeg`（或 Python 3）。

```bash
go test ./...
bash fpk/build_fpk.sh       # 打包飞牛 .fpk
bash desktop/build_windows.sh  # 交叉编译 Windows .exe
```

打包产物输出至 `dist/`。

## 开源协议

本项目采用 [GNU General Public License v3.0 (GPL-3.0)](LICENSE) 开源。
