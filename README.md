<div align="center">
  <img src="fpk/ryo-ssh/ICON_256.PNG" width="96" height="96" alt="Ryo SSH" />
  <h1>Ryo SSH</h1>
  <p>面向飞牛 OS（fnOS）的轻量级原生 Web SSH 与 SFTP 客户端</p>
</div>

采用 Go 单二进制与离线内嵌前端构建，无需 Docker 及外部运行时，通过飞牛统一网关与本地 Unix Domain Socket 接入飞牛桌面。

## 功能特性

- **飞牛桌面原生集成**：标准 `.fpk` 打包，支持以 `iframe` 形式直接在飞牛桌面打开；通过 `X-Trim-Userid` 实现多用户数据与会话隔离。
- **凭据加密与复用**：本地 `master.key` + `HKDF-SHA256` 派生分用户密钥，使用 `AES-256-GCM` 加密存储密码、SSH 私钥及口令；支持跨主机可复用凭据库、可选 `Argon2id` 主密码锁定、跳板机（`ProxyJump`）串联与 `~/.ssh/config` 导入。
- **多终端工作区**：离线内嵌 `@xterm/xterm`，支持多标签、单屏/左右/上下/四分屏、多会话同步广播输入、输出搜索（`Ctrl+F`）、64KB 回滚缓冲及断线重连。
- **SFTP 与在线编辑**：内置远端目录浏览、拖拽上传、下载、新建/重命名/删除与 2MB 以内文本在线编辑。
- **无 Agent 系统监控 & 快捷命令**：复用 SSH 连接低频采集 CPU、内存、磁盘、网络速率、负载与延迟；支持分类快捷命令及 `{{参数}}` 占位符。
- **自定义外观与图标**：内置 18 种系统与基础设施矢量图标、深浅色界面、9 套终端配色方案及移动端虚拟辅助按键栏。

## 目录结构

```text
├── cmd/ryo-ssh/           # 主程序入口（Unix Socket / TCP / 健康检查）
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

## 构建与打包

要求：Go 1.24+、`fnpack`、`ffmpeg`（或 Python 3）。

```bash
go test ./...
bash fpk/build_fpk.sh
```

打包产物位于 `dist/ryo-ssh-<version>.fpk`，可在飞牛应用中心通过「手动安装」上传安装。
