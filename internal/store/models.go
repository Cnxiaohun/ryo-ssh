package store

import "time"

type AuthType string

const (
	AuthPassword    AuthType = "password"
	AuthPrivateKey  AuthType = "key"
	AuthInteractive AuthType = "interactive"
)

// Credential is a reusable authentication identity stored encrypted in the vault.
type Credential struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	AuthType   AuthType  `json:"authType"`
	Username   string    `json:"username"`
	Password   string    `json:"password,omitempty"`
	PrivateKey string    `json:"privateKey,omitempty"`
	Passphrase string    `json:"passphrase,omitempty"`
	HasSecret  bool      `json:"hasSecret,omitempty"`
	Notes      string    `json:"notes,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// Host represents a saved SSH server entry.
type Host struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Group        string    `json:"group"`
	Host         string    `json:"host"`
	Port         int       `json:"port"`
	Username     string    `json:"username"`
	AuthType     AuthType  `json:"authType"`
	CredentialID string    `json:"credentialId,omitempty"` // Optional reference to Credential vault
	Password     string    `json:"password,omitempty"`     // Inline secret if CredentialID is empty
	PrivateKey   string    `json:"privateKey,omitempty"`   // Inline key if CredentialID is empty
	Passphrase   string    `json:"passphrase,omitempty"`   // Inline passphrase if CredentialID is empty
	HasSecret    bool      `json:"hasSecret,omitempty"`
	JumpHostID   string    `json:"jumpHostId,omitempty"` // Bastion host ID
	KeepAliveSec int       `json:"keepAliveSec,omitempty"`
	Favorite     bool      `json:"favorite"`
	Tags         []string  `json:"tags,omitempty"`
	Notes        string    `json:"notes,omitempty"`
	StartupCmd   string    `json:"startupCmd,omitempty"`
	Icon         string    `json:"icon,omitempty"`
	Color        string    `json:"color,omitempty"`
	LastUsedAt   time.Time `json:"lastUsedAt,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// Snippet represents a reusable quick command.
type Snippet struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Category    string    `json:"category"`
	Command     string    `json:"command"`
	AutoExecute bool      `json:"autoExecute"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// KnownHost records a trusted SSH host public key fingerprint (TOFU / verified).
type KnownHost struct {
	Addr        string    `json:"addr"`
	KeyType     string    `json:"keyType"`
	Fingerprint string    `json:"fingerprint"`
	PublicKey   string    `json:"publicKey"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// UserSettings controls UI, terminal, and optional vault lock preferences.
type UserSettings struct {
	Theme               string `json:"theme"`         // "dark" | "light"
	TerminalTheme       string `json:"terminalTheme"` // "obsidian" | "tokyo-night" | "catppuccin" | "dracula" | "nord"
	FontSize            int    `json:"fontSize"`
	FontFamily          string `json:"fontFamily"`
	Scrollback          int    `json:"scrollback"`
	MonitorIntervalSec  int    `json:"monitorIntervalSec"`  // 0 disables monitor polling
	StrictHostKeyVerify bool   `json:"strictHostKeyVerify"` // false = TOFU auto-trust on first connect
	VaultLockEnabled    bool   `json:"vaultLockEnabled"`
	VaultLockSalt       string `json:"vaultLockSalt,omitempty"`
	VaultLockCheck      string `json:"vaultLockCheck,omitempty"`
	AutoLockMinutes     int    `json:"autoLockMinutes"`
	WebListenMode       string `json:"webListenMode,omitempty"` // Desktop optional web listener: "local" | "lan" | "off"
	WebListenPort       int    `json:"webListenPort,omitempty"`
	Language            string `json:"language,omitempty"` // "auto" | "zh" | "en"
}

// UserVault holds all encrypted user data on disk.
type UserVault struct {
	Version     int          `json:"version"`
	Hosts       []Host       `json:"hosts"`
	Credentials []Credential `json:"credentials"`
	Snippets    []Snippet    `json:"snippets"`
	KnownHosts  []KnownHost  `json:"knownHosts"`
	Settings    UserSettings `json:"settings"`
}

func DefaultSettings() UserSettings {
	return UserSettings{
		Theme:               "dark",
		TerminalTheme:       "tokyo-night",
		FontSize:            14,
		FontFamily:          "'JetBrains Mono', 'Fira Code', 'Cascadia Code', Menlo, Monaco, Consolas, monospace",
		Scrollback:          5000,
		MonitorIntervalSec:  3,
		StrictHostKeyVerify: false,
		VaultLockEnabled:    false,
		AutoLockMinutes:     30,
	}
}

func DefaultSnippets() []Snippet {
	now := time.Now().UTC()
	return []Snippet{
		{
			ID:          "builtin-sysinfo",
			Name:        "系统概览",
			Category:    "系统诊断",
			Command:     "uname -a && uptime && free -h && df -h",
			AutoExecute: true,
			Description: "查看内核、负载、内存与磁盘",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          "builtin-docker-ps",
			Name:        "Docker 容器列表",
			Category:    "容器运维",
			Command:     "docker ps --format 'table {{.Names}}\t{{.Status}}\t{{.Ports}}'",
			AutoExecute: true,
			Description: "查看运行中的容器",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          "builtin-docker-logs",
			Name:        "实时查看容器日志",
			Category:    "容器运维",
			Command:     "docker logs -f --tail 100 {{container}}",
			AutoExecute: false,
			Description: "填写容器名后跟踪最新日志",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          "builtin-ports",
			Name:        "监听端口检查",
			Category:    "网络排查",
			Command:     "ss -tulnp",
			AutoExecute: true,
			Description: "列出当前 TCP/UDP 监听端口",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
		{
			ID:          "builtin-top-mem",
			Name:        "内存占用 Top 10",
			Category:    "系统诊断",
			Command:     "ps aux --sort=-%mem | head -n 11",
			AutoExecute: true,
			Description: "查看占用内存最高的进程",
			CreatedAt:   now,
			UpdatedAt:   now,
		},
	}
}
