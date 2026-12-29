# Ryo SSH 使用说明

[← 返回仓库主页](../README.md)

## 目录

- [一、版本与安装包选型](#一版本与安装包选型)
- [二、安装与运行](#二安装与运行)
- [三、升级、卸载与数据迁移](#三升级卸载与数据迁移)
- [四、安全提醒与网络暴露建议](#四安全提醒与网络暴露建议)
- [五、主机与连接管理](#五主机与连接管理)
- [六、凭据库与主密码锁](#六凭据库与主密码锁)
- [七、终端工作区、SFTP 与监控](#七终端工作区sftp-与监控)

---

## 一、版本与安装包选型

| 形态 | 文件名 / 部署方式 | 适用架构 | 配置与密钥存储位置 |
| --- | --- | --- | --- |
| 飞牛 OS 原生包 | `ryo-ssh-fnos-amd64-<ver>.fpk`<br>`ryo-ssh-fnos-arm64-<ver>.fpk` | `x86_64`、`ARM64` | `/vol1/@appdata/ryo-ssh`<br>`/vol1/@appconf/ryo-ssh` |
| Windows 桌面端 | `ryo-ssh-windows-amd64-<ver>.exe`<br>`ryo-ssh-windows-arm64-<ver>.exe` | `x64`、`ARM64` | `%AppData%\ryo-ssh\` |
| macOS 独立版 | `ryo-ssh-darwin-amd64-<ver>.tar.gz`<br>`ryo-ssh-darwin-arm64-<ver>.tar.gz` | Intel (`x86_64`)、M 系列 (`arm64`) | 启动目录下 `./data/`（可用 `--data` 指定） |
| 通用 Linux 独立版 | `ryo-ssh-linux-<arch>-<ver>.tar.gz` | `amd64`、`arm64`、`armv7`、`loong64`、`riscv64` | 启动目录下 `./data/`（可用 `--data` 指定） |
| Docker 容器版 | `Dockerfile` / `docker-compose.yml` | `linux/amd64`、`linux/arm64`、`linux/arm/v7` | 容器内 `/data`（建议挂载宿主机 `./data:/data`） |

---

## 二、安装与运行

### 1. 飞牛 OS（fnOS）

1. 从 [GitHub Releases](https://github.com/Cnxiaohun/ryo-ssh/releases) 下载对应架构的 `.fpk` 安装包。
2. 登录飞牛桌面，进入 **应用中心 → 右上角「手动安装」**，上传 `.fpk`。
3. 按系统提示确认安装第三方未签名应用，完成后桌面会出现 **Ryo SSH** 图标。

### 2. Windows 桌面端

1. 下载 `ryo-ssh-windows-amd64-<ver>.exe` 或 `ryo-ssh-windows-arm64-<ver>.exe`。
2. 双击直接运行（依赖 Windows 10/11 系统内置的 Edge WebView2 运行时）。
3. 程序为绿色单文件，不写入软件配置注册表项；顶栏支持空白处拖拽窗口、双击切换最大化/还原以及多标签拖拽排序。
4. **内置 Web 访问监听（默认本机 `127.0.0.1:8822`）**：可在 **设置 → Web 访问监听** 中随时切换「仅本机 (`127.0.0.1`) / 局域网 (`0.0.0.0`) / 关闭」及自定义端口（也可启动时传 `--listen 0.0.0.0:8822` 或 `--no-web`）；开启监听后顶栏右侧可点击按钮直接在浏览器打开，若端口 `8822` 被占用仅跳过 Web 监听，不影响桌面窗口正常使用。

### 3. macOS 独立版（Intel & M 系列芯片）

1. 从 [GitHub Releases](https://github.com/Cnxiaohun/ryo-ssh/releases) 下载对应芯片版本：
   - **Apple Silicon（M1/M2/M3/M4）**：`ryo-ssh-darwin-arm64-<ver>.tar.gz`
   - **Intel 芯片**：`ryo-ssh-darwin-amd64-<ver>.tar.gz`
2. 解压后可直接双击目录内的 **`Ryo SSH.command`**（会自动监听 `127.0.0.1:8822` 并打开默认浏览器），或在终端运行 `./ryo-ssh --open`。
3. 首次运行如遇到 macOS 门禁提示未签名，可在终端对解压目录执行一次 `xattr -dr com.apple.quarantine .` 后再打开。

### 4. 通用 Linux 独立版

解压对应架构压缩包后直接执行：

```bash
# 仅本机访问（默认监听 127.0.0.1:8822，自动启用本地单用户模式）
./ryo-ssh

# 自定义数据目录并开放局域网监听（请先阅读第四节安全提醒）
./ryo-ssh --listen 0.0.0.0:8822 --data /var/lib/ryo-ssh --allow-local-dev
```

常用命令行参数：

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `--listen` | 无参数启动时为 `127.0.0.1:8822` | HTTP / WebSocket 监听地址 |
| `--socket` | 空 | Unix Domain Socket 路径（飞牛网关模式使用） |
| `--data` | `./data` | 加密凭据库与配置文件目录 |
| `--key` | `<data>/master.key` | 主密钥文件路径 |
| `--allow-local-dev` | `false`（无参启动时自动开启） | 允许无飞牛网关头 `X-Trim-Userid` 时使用本地身份 |
| `--open` | `false` | 启动 TCP 监听后自动打开系统默认浏览器 |
| `--healthcheck` | 空 | 探测指定 Unix Socket 或 HTTP URL（如 `http://127.0.0.1:8822/healthz`） |

### 5. Docker 部署

在仓库根目录直接使用 Docker Compose 启动：

```bash
docker compose up -d --build
```

默认配置：
- 映射端口 `8822:8822`，容器启动命令为 `--listen 0.0.0.0:8822 --data /data --allow-local-dev`；
- 数据卷挂载 `./data:/data`；
- 内置 `HEALTHCHECK` 通过 `ryo-ssh --healthcheck http://127.0.0.1:8822/healthz` 探测服务状态。

如需自行构建或导出离线镜像包（例如导入飞牛 Docker「本地镜像」）：

```bash
# 构建当前平台镜像并导出 dist/ryo-ssh-docker-<arch>-<ver>.tar.gz
bash packaging/docker/build_docker.sh

# 使用 buildx 构建多架构镜像（linux/amd64,linux/arm64,linux/arm/v7）
MULTIARCH=1 bash packaging/docker/build_docker.sh
```

---

## 三、升级、卸载与数据迁移

### 1. 飞牛 OS 覆盖升级与卸载

- **覆盖升级**：在应用中心直接通过 **手动安装** 上传新版 `.fpk` 覆盖即可，服务器配置、凭据库与主密钥会完整保留，**不要先卸载再安装**。
- **卸载数据保留**：卸载向导默认选中 **「保留配置与凭据（重装后可继续使用）」**，保留数据位于 `/vol1/@appdata/ryo-ssh` 与 `/vol1/@appconf/ryo-ssh`。若需彻底销毁所有配置与密钥，请手动勾选 **「清除所有应用数据与密钥（不可恢复）」**。

### 2. 数据备份与迁移

迁移或备份时，必须**成对保存**主密钥与数据目录（例如 `master.key` + `data/users/`）：

- **飞牛 OS**：`/vol1/@appdata/ryo-ssh/`（含 `master.key` 与各 `X-Trim-Userid` 对应的用户目录）
- **Windows**：`%AppData%\ryo-ssh\`（升级新版本 `.exe` 会自动复用原目录）
- **macOS / Linux / Docker**：`--data` 所指目录（默认 `./data/`，Compose 下为 `./data/`）

---

## 四、安全提醒与网络暴露建议

> [!WARNING]
> **Docker、通用版 `--allow-local-dev` 及 Windows 桌面开启「局域网 (`0.0.0.0`)」模式没有独立登录页面。**
> 飞牛 OS 版本通过飞牛统一网关与 `X-Trim-Userid` 完成身份校验并隔离各飞牛用户；而 Docker、Linux/macOS `--listen 0.0.0.0:8822 --allow-local-dev` 以及 Windows 桌面端切换为「局域网 (`0.0.0.0`)」监听后，会直接信任接入请求为本地单用户。

在非纯本机回环（`127.0.0.1`）环境下部署时，请遵守以下原则：

1. **禁止直接将 `8822` 端口裸露到公网或不可信局域网**
   - 本机使用：监听 `127.0.0.1:8822`（或通过 SSH 端口转发访问）。
   - 远程/NAS 访问：建议放在 **飞牛网关、VPN（WireGuard / Tailscale）、或带前置身份认证（Basic Auth / OIDC / Authelia）的 HTTPS 反向代理** 之后；或将 Docker 端口改为 `127.0.0.1:8822:8822` 后再由反代转发。
2. **开启应用内「主密码保护（Argon2id）」**
   - 在 **设置 → 主密码保护** 启用主密码后，即使页面被打开或宿主机磁盘上的 `master.key` 与 `vault.json` 被同时读取，在未解锁前仍无法建立 SSH 连接或解密凭据。
3. **妥善保管 `master.key` 与主密码**
   - 所有密码、私钥和口令均使用 `HKDF-SHA256` + `AES-256-GCM` 加密保存。丢失 `master.key` 或遗忘 Argon2id 主密码均无法找回已加密凭据。
4. **主机公钥指纹校验**
   - 默认策略为 **TOFU（首次信任）**：首次连接自动记录远端 SSH 公钥指纹，后续若指纹发生变化将拒绝连接并告警（防范中间人攻击）。高安全需求可在 **设置** 中启用 **严格主机密钥校验**，仅放行已知指纹。
5. **OpenSSH Config 导出边界**
   - 导出功能仅输出连接拓扑与参数，**不会导出明文密码或内联私钥**。

---

## 五、主机与连接管理

1. **新建主机**
   - 点击左侧栏 `+ 新建主机`，填写名称、分组、主机地址、端口与用户名。
   - 认证来源支持：**主机独立凭据**（密码 / SSH 私钥及口令 / 每次连接手输）或 **引用凭据库对象**。
   - 支持配置前置跳板机（`ProxyJump`）、登录后自动执行命令、置顶分组以及 18 种内置系统与基础设施图标。
2. **快速直连**
   - 在主页顶部输入 `user@host[:port]` 按回车即可连接；若命中已保存主机，会自动切换或建立该主机连接。
3. **导入与导出 OpenSSH 配置**
   - **导入**：点击左侧栏 **导入**，粘贴 `~/.ssh/config` 批量导入主机，支持 `Host`、`HostName`、`Port`、`User`、`ServerAliveInterval`、`IdentityFile` 以及 `Key=Value`、引号值和行内 `#` 注释。
   - **导出**：点击左侧栏 **导出**，生成标准 OpenSSH 客户端配置（含 `Host`、`HostName`、`Port`、`User`、`ProxyJump`、`ServerAliveInterval`、`IdentityFile` 备注，不含密码与私钥明文），支持一键复制或下载为 `config`。
4. **会话焦点与多开**
   - 点击左侧主机或主页卡片时，若该主机已有活跃会话则直接聚焦切换；如需同机多开终端，点击主机旁的 **`+`** 按钮。

---

## 六、凭据库与主密码锁

- **可复用凭据库**：在左侧切换到 **凭据库** 创建独立密码或私钥凭据，供多台主机引用；凭据变更时只需更新一处。
- **多用户隔离（飞牛 OS）**：不同飞牛账号通过各自独立目录与派生密钥隔离配置、凭据库及在线会话，互不可见。
- **手动锁定**：启用主密码后，顶栏会显示锁图标，离开座位时可随时点击一键锁定所有待解密凭据。

---

## 七、终端工作区、SFTP 与监控

- **多标签与分屏**：顶栏支持单屏、左右分屏、上下分屏、四分屏；顶部终端标签支持**直接拖动排序**（同步调整分屏窗格顺序），标签过多时支持鼠标滚轮横向滚动。
- **多会话广播**：点击顶栏 **广播** 后勾选多个标签，输入内容或快捷命令将同步发送至所有选中终端。
- **终端搜索与重连**：按 `Ctrl+F`（macOS 为 `Cmd+F`）打开搜索栏；每个会话保留 64KB 回滚缓冲，断开后点击窗格右上角刷新图标即可重连。
- **SFTP 文件管理**：支持目录跳转、多文件拖拽上传、下载、新建目录、重命名、删除以及 2MB 以内文本在线编辑。
- **自适应无 Agent 监控 & 快捷命令**：复用已有 SSH 连接按主机实际硬件自适应探测并展示指标——仅在设备存在且有有效数据时显示（基础含 CPU、内存、磁盘、网速、负载、延迟，按需动态显示温度传感器、NVIDIA / DRM GPU、Swap、运行时间等；间隔设为 `0` 可关闭）；快捷命令支持分类与 `{{参数名}}` 动态填参。
- **外观、多语言与版本检测**：支持深浅界面主题、9 套终端配色（5 深 + 4 浅）与 **中 / 英文界面切换**（首次默认跟随系统语言，可在设置中固定），窄屏自动展示底部虚拟键位栏；并在侧栏与设置页自动检测 GitHub 最新发行版提示更新。
