package store

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"ryo-ssh/internal/crypto"
	"ryo-ssh/internal/edition"
	"github.com/google/uuid"
)

var (
	ErrNotFound         = errors.New("record not found")
	ErrVaultLocked      = errors.New("vault is locked")
	ErrInvalidPass      = errors.New("invalid vault passphrase")
	ErrCycleJumpHost    = errors.New("jump host cycle detected")
	ErrHostKeyMismatch      = errors.New("remote host key mismatch")
	ErrHostKeyUntrusted     = errors.New("remote host key not trusted")
	ErrStoreFeatureDisabled = errors.New("credential storage and key auth are disabled in fnOS store edition")
)

const vaultCheckToken = "fn-ssh-vault-ok-v1"

// ResolvedAuth holds decrypted credentials and jump chain ready for dialing SSH.
type ResolvedAuth struct {
	Host       Host
	Username   string
	AuthType   AuthType
	Password   string
	PrivateKey string
	Passphrase string
	JumpChain  []*ResolvedAuth
}

type unlockedKey struct {
	key        []byte
	lastActive time.Time
}

// Store manages per-user encrypted vaults on disk.
type Store struct {
	dataDir   string
	masterKey []byte

	mu       sync.Mutex
	userMu   map[string]*sync.Mutex
	unlocked map[string]*unlockedKey
}

func NewStore(dataDir string, masterKey []byte) (*Store, error) {
	if err := os.MkdirAll(filepath.Join(dataDir, "users"), 0o700); err != nil {
		return nil, err
	}
	return &Store{
		dataDir:   dataDir,
		masterKey: masterKey,
		userMu:   make(map[string]*sync.Mutex),
		unlocked: make(map[string]*unlockedKey),
	}, nil
}

func (s *Store) lockFor(userID string) *sync.Mutex {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.userMu[userID]
	if !ok {
		m = &sync.Mutex{}
		s.userMu[userID] = m
	}
	return m
}

func (s *Store) vaultPath(userID string) string {
	return filepath.Join(s.dataDir, "users", userID, "vault.json")
}

func (s *Store) loadLocked(userID string) (*UserVault, error) {
	path := s.vaultPath(userID)
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			v := &UserVault{
				Version:     1,
				Hosts:       []Host{},
				Credentials: []Credential{},
				Snippets:    DefaultSnippets(),
				KnownHosts:  []KnownHost{},
				Settings:    DefaultSettings(),
			}
			if saveErr := s.saveLocked(userID, v); saveErr != nil {
				return nil, saveErr
			}
			return v, nil
		}
		return nil, err
	}
	var v UserVault
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, err
	}
	if v.Version == 0 {
		v.Version = 1
	}
	if v.Hosts == nil {
		v.Hosts = []Host{}
	}
	if v.Credentials == nil {
		v.Credentials = []Credential{}
	}
	if v.Snippets == nil {
		v.Snippets = DefaultSnippets()
	}
	if v.KnownHosts == nil {
		v.KnownHosts = []KnownHost{}
	}
	if v.Settings.FontSize == 0 {
		def := DefaultSettings()
		v.Settings.FontSize = def.FontSize
		if v.Settings.Theme == "" {
			v.Settings.Theme = def.Theme
		}
		if v.Settings.TerminalTheme == "" {
			v.Settings.TerminalTheme = def.TerminalTheme
		}
		if v.Settings.FontFamily == "" {
			v.Settings.FontFamily = def.FontFamily
		}
		if v.Settings.Scrollback == 0 {
			v.Settings.Scrollback = def.Scrollback
		}
		if v.Settings.AutoLockMinutes == 0 {
			v.Settings.AutoLockMinutes = def.AutoLockMinutes
		}
	} else if v.Settings.TerminalTheme == "" {
		v.Settings.TerminalTheme = DefaultSettings().TerminalTheme
	}
	return &v, nil
}

func (s *Store) saveLocked(userID string, v *UserVault) error {
	path := s.vaultPath(userID)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// activeKeyLocked returns the active 32-byte encryption key for the user.
func (s *Store) activeKeyLocked(userID string, v *UserVault) ([]byte, error) {
	if !v.Settings.VaultLockEnabled {
		return crypto.DeriveUserKey(s.masterKey, userID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	uk, ok := s.unlocked[userID]
	if !ok {
		return nil, ErrVaultLocked
	}
	if v.Settings.AutoLockMinutes > 0 && time.Since(uk.lastActive) > time.Duration(v.Settings.AutoLockMinutes)*time.Minute {
		delete(s.unlocked, userID)
		return nil, ErrVaultLocked
	}
	uk.lastActive = time.Now()
	return uk.key, nil
}

// VaultStatus returns whether the vault is locked and settings (with lock salt/check stripped).
func (s *Store) VaultStatus(userID string) (locked bool, settings UserSettings, err error) {
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return false, UserSettings{}, err
	}
	_, keyErr := s.activeKeyLocked(userID, v)
	st := v.Settings
	st.VaultLockSalt = ""
	st.VaultLockCheck = ""
	if edition.StoreRestricted {
		st.VaultLockEnabled = false
		return false, st, nil
	}
	return errors.Is(keyErr, ErrVaultLocked), st, nil
}

// UnlockVault unlocks a passphrase-locked vault.
func (s *Store) UnlockVault(userID, passphrase string) error {
	if edition.StoreRestricted {
		return ErrStoreFeatureDisabled
	}
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return err
	}
	if !v.Settings.VaultLockEnabled {
		return nil
	}
	salt, err := base64.StdEncoding.DecodeString(v.Settings.VaultLockSalt)
	if err != nil {
		return ErrInvalidPass
	}
	key := crypto.DerivePassphraseKey(passphrase, salt)
	plain, err := crypto.DecryptString(key, v.Settings.VaultLockCheck)
	if err != nil || plain != vaultCheckToken {
		return ErrInvalidPass
	}
	s.mu.Lock()
	s.unlocked[userID] = &unlockedKey{key: key, lastActive: time.Now()}
	s.mu.Unlock()
	return nil
}

// LockVault locks the user's vault in memory immediately.
func (s *Store) LockVault(userID string) {
	s.mu.Lock()
	delete(s.unlocked, userID)
	s.mu.Unlock()
}

// ConfigureVaultLock enables or disables the optional master passphrase lock, re-encrypting stored secrets.
func (s *Store) ConfigureVaultLock(userID string, enable bool, passphrase string) error {
	if edition.StoreRestricted {
		return ErrStoreFeatureDisabled
	}
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return err
	}

	if enable {
		if len(passphrase) < 4 {
			return errors.New("passphrase must be at least 4 characters")
		}
		oldKey, err := s.activeKeyLocked(userID, v)
		if err != nil {
			return err
		}
		salt, err := crypto.RandomBytes(16)
		if err != nil {
			return err
		}
		newKey := crypto.DerivePassphraseKey(passphrase, salt)
		check, err := crypto.EncryptString(newKey, vaultCheckToken)
		if err != nil {
			return err
		}
		if err := reencryptVaultSecrets(v, oldKey, newKey); err != nil {
			return err
		}
		v.Settings.VaultLockEnabled = true
		v.Settings.VaultLockSalt = base64.StdEncoding.EncodeToString(salt)
		v.Settings.VaultLockCheck = check
		if err := s.saveLocked(userID, v); err != nil {
			return err
		}
		s.mu.Lock()
		s.unlocked[userID] = &unlockedKey{key: newKey, lastActive: time.Now()}
		s.mu.Unlock()
		return nil
	}

	if !v.Settings.VaultLockEnabled {
		return nil
	}
	salt, err := base64.StdEncoding.DecodeString(v.Settings.VaultLockSalt)
	if err != nil {
		return ErrInvalidPass
	}
	oldKey := crypto.DerivePassphraseKey(passphrase, salt)
	plain, err := crypto.DecryptString(oldKey, v.Settings.VaultLockCheck)
	if err != nil || plain != vaultCheckToken {
		return ErrInvalidPass
	}
	newKey, err := crypto.DeriveUserKey(s.masterKey, userID)
	if err != nil {
		return err
	}
	if err := reencryptVaultSecrets(v, oldKey, newKey); err != nil {
		return err
	}
	v.Settings.VaultLockEnabled = false
	v.Settings.VaultLockSalt = ""
	v.Settings.VaultLockCheck = ""
	if err := s.saveLocked(userID, v); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.unlocked, userID)
	s.mu.Unlock()
	return nil
}

func reencryptVaultSecrets(v *UserVault, oldKey, newKey []byte) error {
	reencryptField := func(val string) (string, error) {
		if val == "" {
			return "", nil
		}
		plain, err := crypto.DecryptString(oldKey, val)
		if err != nil {
			return "", err
		}
		return crypto.EncryptString(newKey, plain)
	}
	for i := range v.Hosts {
		var err error
		if v.Hosts[i].Password, err = reencryptField(v.Hosts[i].Password); err != nil {
			return err
		}
		if v.Hosts[i].PrivateKey, err = reencryptField(v.Hosts[i].PrivateKey); err != nil {
			return err
		}
		if v.Hosts[i].Passphrase, err = reencryptField(v.Hosts[i].Passphrase); err != nil {
			return err
		}
	}
	for i := range v.Credentials {
		var err error
		if v.Credentials[i].Password, err = reencryptField(v.Credentials[i].Password); err != nil {
			return err
		}
		if v.Credentials[i].PrivateKey, err = reencryptField(v.Credentials[i].PrivateKey); err != nil {
			return err
		}
		if v.Credentials[i].Passphrase, err = reencryptField(v.Credentials[i].Passphrase); err != nil {
			return err
		}
	}
	return nil
}

// UpdateSettings updates UI/terminal preferences (not vault lock settings).
func (s *Store) UpdateSettings(userID string, in UserSettings) (UserSettings, error) {
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return UserSettings{}, err
	}
	if in.Theme == "dark" || in.Theme == "light" {
		v.Settings.Theme = in.Theme
	}
	if in.TerminalTheme != "" {
		v.Settings.TerminalTheme = in.TerminalTheme
	}
	if in.FontSize >= 10 && in.FontSize <= 28 {
		v.Settings.FontSize = in.FontSize
	}
	if strings.TrimSpace(in.FontFamily) != "" {
		v.Settings.FontFamily = strings.TrimSpace(in.FontFamily)
	}
	if in.Scrollback >= 500 && in.Scrollback <= 50000 {
		v.Settings.Scrollback = in.Scrollback
	}
	if in.MonitorIntervalSec >= 0 && in.MonitorIntervalSec <= 60 {
		v.Settings.MonitorIntervalSec = in.MonitorIntervalSec
	}
	v.Settings.StrictHostKeyVerify = in.StrictHostKeyVerify
	if in.AutoLockMinutes >= 1 && in.AutoLockMinutes <= 1440 {
		v.Settings.AutoLockMinutes = in.AutoLockMinutes
	}
	if in.WebListenMode == "local" || in.WebListenMode == "lan" || in.WebListenMode == "off" {
		v.Settings.WebListenMode = in.WebListenMode
	}
	if in.WebListenPort >= 1 && in.WebListenPort <= 65535 {
		v.Settings.WebListenPort = in.WebListenPort
	}
	if in.Language == "auto" || in.Language == "zh" || in.Language == "en" {
		v.Settings.Language = in.Language
	}
	if err := s.saveLocked(userID, v); err != nil {
		return UserSettings{}, err
	}
	out := v.Settings
	out.VaultLockSalt = ""
	out.VaultLockCheck = ""
	return out, nil
}

func maskHost(h Host) Host {
	if edition.StoreRestricted {
		h.AuthType = AuthInteractive
		h.CredentialID = ""
		h.JumpHostID = ""
		h.HasSecret = false
		h.Password = ""
		h.PrivateKey = ""
		h.Passphrase = ""
		return h
	}
	h.HasSecret = h.Password != "" || h.PrivateKey != "" || h.Passphrase != ""
	h.Password = ""
	h.PrivateKey = ""
	h.Passphrase = ""
	return h
}

func maskCredential(c Credential) Credential {
	c.HasSecret = c.Password != "" || c.PrivateKey != "" || c.Passphrase != ""
	c.Password = ""
	c.PrivateKey = ""
	c.Passphrase = ""
	return c
}

// ListHosts returns all hosts with encrypted secret fields masked.
func (s *Store) ListHosts(userID string) ([]Host, error) {
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return nil, err
	}
	out := make([]Host, len(v.Hosts))
	for i, h := range v.Hosts {
		out[i] = maskHost(h)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Favorite != out[j].Favorite {
			return out[i].Favorite
		}
		if out[i].Group != out[j].Group {
			return out[i].Group < out[j].Group
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}

// UpsertHost creates or updates a host entry, encrypting secrets with the user's active key.
// If updating an existing host and secret fields are empty (and clearSecret is false), existing encrypted secrets are preserved.
func (s *Store) UpsertHost(userID string, in Host, clearSecrets bool) (Host, error) {
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return Host{}, err
	}
	key, err := s.activeKeyLocked(userID, v)
	if err != nil {
		return Host{}, err
	}

	if strings.TrimSpace(in.Host) == "" {
		return Host{}, errors.New("host address is required")
	}
	if in.Port <= 0 || in.Port > 65535 {
		in.Port = 22
	}
	if strings.TrimSpace(in.Name) == "" {
		in.Name = in.Host
	}
	if in.AuthType == "" {
		if in.PrivateKey != "" {
			in.AuthType = AuthPrivateKey
		} else {
			in.AuthType = AuthPassword
		}
	}
	if in.Group == "" {
		in.Group = "默认分组"
	}

	now := time.Now().UTC()
	idx := -1
	if in.ID != "" {
		for i := range v.Hosts {
			if v.Hosts[i].ID == in.ID {
				idx = i
				break
			}
		}
	}

	var existing Host
	if idx >= 0 {
		existing = v.Hosts[idx]
		in.CreatedAt = existing.CreatedAt
		in.LastUsedAt = existing.LastUsedAt
	} else {
		if in.ID == "" {
			in.ID = uuid.NewString()
		}
		in.CreatedAt = now
	}
	in.UpdatedAt = now

	if in.JumpHostID == in.ID {
		return Host{}, ErrCycleJumpHost
	}

	if edition.StoreRestricted {
		clearSecrets = true
		in.AuthType = AuthInteractive
		in.CredentialID = ""
		in.JumpHostID = ""
	}

	if clearSecrets {
		in.Password = ""
		in.PrivateKey = ""
		in.Passphrase = ""
	} else {
		if in.Password != "" {
			if in.Password, err = crypto.EncryptString(key, in.Password); err != nil {
				return Host{}, err
			}
		} else if idx >= 0 {
			in.Password = existing.Password
		}
		if in.PrivateKey != "" {
			if in.PrivateKey, err = crypto.EncryptString(key, in.PrivateKey); err != nil {
				return Host{}, err
			}
		} else if idx >= 0 {
			in.PrivateKey = existing.PrivateKey
		}
		if in.Passphrase != "" {
			if in.Passphrase, err = crypto.EncryptString(key, in.Passphrase); err != nil {
				return Host{}, err
			}
		} else if idx >= 0 {
			in.Passphrase = existing.Passphrase
		}
	}

	if idx >= 0 {
		v.Hosts[idx] = in
	} else {
		v.Hosts = append(v.Hosts, in)
	}
	if err := s.saveLocked(userID, v); err != nil {
		return Host{}, err
	}
	return maskHost(in), nil
}

func (s *Store) DeleteHost(userID, hostID string) error {
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return err
	}
	found := false
	filtered := make([]Host, 0, len(v.Hosts))
	for _, h := range v.Hosts {
		if h.ID == hostID {
			found = true
			continue
		}
		if h.JumpHostID == hostID {
			h.JumpHostID = ""
		}
		filtered = append(filtered, h)
	}
	if !found {
		return ErrNotFound
	}
	v.Hosts = filtered
	return s.saveLocked(userID, v)
}

func (s *Store) TouchHostUsed(userID, hostID string) {
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return
	}
	for i := range v.Hosts {
		if v.Hosts[i].ID == hostID {
			v.Hosts[i].LastUsedAt = time.Now().UTC()
			_ = s.saveLocked(userID, v)
			return
		}
	}
}

// ListCredentials returns all reusable credentials with secrets masked.
func (s *Store) ListCredentials(userID string) ([]Credential, error) {
	if edition.StoreRestricted {
		return []Credential{}, nil
	}
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return nil, err
	}
	out := make([]Credential, len(v.Credentials))
	for i, c := range v.Credentials {
		out[i] = maskCredential(c)
	}
	return out, nil
}

func (s *Store) UpsertCredential(userID string, in Credential) (Credential, error) {
	if edition.StoreRestricted {
		return Credential{}, ErrStoreFeatureDisabled
	}
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return Credential{}, err
	}
	key, err := s.activeKeyLocked(userID, v)
	if err != nil {
		return Credential{}, err
	}
	if strings.TrimSpace(in.Name) == "" {
		return Credential{}, errors.New("credential name is required")
	}
	if in.AuthType == "" {
		in.AuthType = AuthPassword
	}
	now := time.Now().UTC()
	idx := -1
	if in.ID != "" {
		for i := range v.Credentials {
			if v.Credentials[i].ID == in.ID {
				idx = i
				break
			}
		}
	}
	var existing Credential
	if idx >= 0 {
		existing = v.Credentials[idx]
		in.CreatedAt = existing.CreatedAt
	} else {
		if in.ID == "" {
			in.ID = uuid.NewString()
		}
		in.CreatedAt = now
	}
	in.UpdatedAt = now

	if in.Password != "" {
		if in.Password, err = crypto.EncryptString(key, in.Password); err != nil {
			return Credential{}, err
		}
	} else if idx >= 0 {
		in.Password = existing.Password
	}
	if in.PrivateKey != "" {
		if in.PrivateKey, err = crypto.EncryptString(key, in.PrivateKey); err != nil {
			return Credential{}, err
		}
	} else if idx >= 0 {
		in.PrivateKey = existing.PrivateKey
	}
	if in.Passphrase != "" {
		if in.Passphrase, err = crypto.EncryptString(key, in.Passphrase); err != nil {
			return Credential{}, err
		}
	} else if idx >= 0 {
		in.Passphrase = existing.Passphrase
	}

	if idx >= 0 {
		v.Credentials[idx] = in
	} else {
		v.Credentials = append(v.Credentials, in)
	}
	if err := s.saveLocked(userID, v); err != nil {
		return Credential{}, err
	}
	return maskCredential(in), nil
}

func (s *Store) DeleteCredential(userID, credID string) error {
	if edition.StoreRestricted {
		return ErrStoreFeatureDisabled
	}
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return err
	}
	found := false
	filtered := make([]Credential, 0, len(v.Credentials))
	for _, c := range v.Credentials {
		if c.ID == credID {
			found = true
			continue
		}
		filtered = append(filtered, c)
	}
	if !found {
		return ErrNotFound
	}
	for i := range v.Hosts {
		if v.Hosts[i].CredentialID == credID {
			v.Hosts[i].CredentialID = ""
		}
	}
	v.Credentials = filtered
	return s.saveLocked(userID, v)
}

func (s *Store) ListSnippets(userID string) ([]Snippet, error) {
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return nil, err
	}
	out := make([]Snippet, len(v.Snippets))
	copy(out, v.Snippets)
	return out, nil
}

func (s *Store) UpsertSnippet(userID string, in Snippet) (Snippet, error) {
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return Snippet{}, err
	}
	if strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.Command) == "" {
		return Snippet{}, errors.New("snippet name and command are required")
	}
	if in.Category == "" {
		in.Category = "自定义"
	}
	now := time.Now().UTC()
	idx := -1
	if in.ID != "" {
		for i := range v.Snippets {
			if v.Snippets[i].ID == in.ID {
				idx = i
				break
			}
		}
	}
	if idx >= 0 {
		in.CreatedAt = v.Snippets[idx].CreatedAt
	} else {
		if in.ID == "" {
			in.ID = uuid.NewString()
		}
		in.CreatedAt = now
	}
	in.UpdatedAt = now
	if idx >= 0 {
		v.Snippets[idx] = in
	} else {
		v.Snippets = append(v.Snippets, in)
	}
	if err := s.saveLocked(userID, v); err != nil {
		return Snippet{}, err
	}
	return in, nil
}

func (s *Store) DeleteSnippet(userID, snippetID string) error {
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return err
	}
	found := false
	filtered := make([]Snippet, 0, len(v.Snippets))
	for _, sn := range v.Snippets {
		if sn.ID == snippetID {
			found = true
			continue
		}
		filtered = append(filtered, sn)
	}
	if !found {
		return ErrNotFound
	}
	v.Snippets = filtered
	return s.saveLocked(userID, v)
}

// ResolveHostAuth decrypts host credentials and resolves any jump host chain.
func (s *Store) ResolveHostAuth(userID, hostID string) (*ResolvedAuth, error) {
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return nil, err
	}
	key, err := s.activeKeyLocked(userID, v)
	if err != nil {
		return nil, err
	}

	hostMap := make(map[string]Host, len(v.Hosts))
	for _, h := range v.Hosts {
		hostMap[h.ID] = h
	}
	credMap := make(map[string]Credential, len(v.Credentials))
	for _, c := range v.Credentials {
		credMap[c.ID] = c
	}

	visited := map[string]bool{}
	var build func(id string) (*ResolvedAuth, error)
	build = func(id string) (*ResolvedAuth, error) {
		if visited[id] {
			return nil, ErrCycleJumpHost
		}
		visited[id] = true
		h, ok := hostMap[id]
		if !ok {
			return nil, ErrNotFound
		}

		res := &ResolvedAuth{
			Host:     maskHost(h),
			Username: h.Username,
			AuthType: h.AuthType,
		}
		if edition.StoreRestricted {
			res.AuthType = AuthInteractive
			return res, nil
		}

		if h.CredentialID != "" {
			if c, ok := credMap[h.CredentialID]; ok {
				if res.Username == "" {
					res.Username = c.Username
				}
				res.AuthType = c.AuthType
				if res.Password, err = crypto.DecryptString(key, c.Password); err != nil {
					return nil, err
				}
				if res.PrivateKey, err = crypto.DecryptString(key, c.PrivateKey); err != nil {
					return nil, err
				}
				if res.Passphrase, err = crypto.DecryptString(key, c.Passphrase); err != nil {
					return nil, err
				}
			}
		} else {
			if res.Password, err = crypto.DecryptString(key, h.Password); err != nil {
				return nil, err
			}
			if res.PrivateKey, err = crypto.DecryptString(key, h.PrivateKey); err != nil {
				return nil, err
			}
			if res.Passphrase, err = crypto.DecryptString(key, h.Passphrase); err != nil {
				return nil, err
			}
		}

		if h.JumpHostID != "" {
			jump, err := build(h.JumpHostID)
			if err != nil {
				return nil, err
			}
			res.JumpChain = append(jump.JumpChain, jump)
		}
		return res, nil
	}

	return build(hostID)
}

// VerifyOrTrustHostKey verifies the remote SSH public key against saved known hosts.
func (s *Store) VerifyOrTrustHostKey(userID, addr, keyType, fingerprint, pubKey string) error {
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()

	v, err := s.loadLocked(userID)
	if err != nil {
		return err
	}
	for _, kh := range v.KnownHosts {
		if kh.Addr == addr && kh.KeyType == keyType {
			if kh.PublicKey == pubKey {
				return nil
			}
			return fmt.Errorf("%w: expected %s, got %s", ErrHostKeyMismatch, kh.Fingerprint, fingerprint)
		}
	}
	if v.Settings.StrictHostKeyVerify {
		return fmt.Errorf("%w: %s (%s)", ErrHostKeyUntrusted, addr, fingerprint)
	}
	v.KnownHosts = append(v.KnownHosts, KnownHost{
		Addr:        addr,
		KeyType:     keyType,
		Fingerprint: fingerprint,
		PublicKey:   pubKey,
		UpdatedAt:   time.Now().UTC(),
	})
	return s.saveLocked(userID, v)
}

func (s *Store) ListKnownHosts(userID string) ([]KnownHost, error) {
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()
	v, err := s.loadLocked(userID)
	if err != nil {
		return nil, err
	}
	out := make([]KnownHost, len(v.KnownHosts))
	copy(out, v.KnownHosts)
	return out, nil
}

func (s *Store) DeleteKnownHost(userID, addr, keyType string) error {
	um := s.lockFor(userID)
	um.Lock()
	defer um.Unlock()
	v, err := s.loadLocked(userID)
	if err != nil {
		return err
	}
	filtered := make([]KnownHost, 0, len(v.KnownHosts))
	for _, kh := range v.KnownHosts {
		if kh.Addr == addr && (keyType == "" || kh.KeyType == keyType) {
			continue
		}
		filtered = append(filtered, kh)
	}
	v.KnownHosts = filtered
	return s.saveLocked(userID, v)
}

// ImportSSHConfig parses OpenSSH client config text and adds hosts into the user's vault.
func (s *Store) ImportSSHConfig(userID, configText string) ([]Host, error) {
	parsed := parseOpenSSHConfig(configText)
	created := make([]Host, 0, len(parsed))
	for _, h := range parsed {
		saved, err := s.UpsertHost(userID, h, false)
		if err != nil {
			return created, err
		}
		created = append(created, saved)
	}
	return created, nil
}

func parseOpenSSHConfig(text string) []Host {
	lines := strings.Split(text, "\n")
	var hosts []Host
	var cur *Host
	flush := func() {
		if cur != nil && cur.Host != "" && !strings.ContainsAny(cur.Name, "*?") {
			if cur.Port == 0 {
				cur.Port = 22
			}
			if cur.Group == "" {
				cur.Group = "SSH Config 导入"
			}
			hosts = append(hosts, *cur)
		}
	}
	for _, raw := range lines {
		line := stripSSHConfigComment(strings.TrimSpace(raw))
		if line == "" {
			continue
		}
		k, val, ok := splitSSHConfigDirective(line)
		if !ok {
			continue
		}
		switch k {
		case "host":
			flush()
			fields := strings.Fields(val)
			if len(fields) == 0 {
				continue
			}
			first := trimMatchingQuotes(fields[0])
			defaultAuth := AuthPassword
			if edition.StoreRestricted {
				defaultAuth = AuthInteractive
			}
			cur = &Host{
				Name:     first,
				Host:     first,
				Port:     22,
				AuthType: defaultAuth,
				Group:    "SSH Config 导入",
			}
		case "hostname":
			if cur != nil {
				cur.Host = trimMatchingQuotes(val)
			}
		case "port":
			if cur != nil {
				if p, err := strconv.Atoi(trimMatchingQuotes(val)); err == nil && p > 0 && p <= 65535 {
					cur.Port = p
				}
			}
		case "user":
			if cur != nil {
				cur.Username = trimMatchingQuotes(val)
			}
		case "serveraliveinterval":
			if cur != nil {
				if sec, err := strconv.Atoi(trimMatchingQuotes(val)); err == nil && sec > 0 {
					cur.KeepAliveSec = sec
				}
			}
		case "identityfile":
			if cur != nil && !edition.StoreRestricted {
				cur.AuthType = AuthPrivateKey
				if cur.Notes == "" {
					cur.Notes = "IdentityFile: " + trimMatchingQuotes(val)
				}
			}
		}
	}
	flush()
	return hosts
}

func stripSSHConfigComment(line string) string {
	inQuote := byte(0)
	for i := 0; i < len(line); i++ {
		c := line[i]
		if inQuote != 0 {
			if c == inQuote {
				inQuote = 0
			}
			continue
		}
		if c == '"' || c == '\'' {
			inQuote = c
			continue
		}
		if c == '#' {
			return strings.TrimSpace(line[:i])
		}
	}
	return line
}

func splitSSHConfigDirective(line string) (string, string, bool) {
	eqIdx := strings.IndexByte(line, '=')
	spIdx := strings.IndexAny(line, " \t")
	if eqIdx > 0 && (spIdx < 0 || eqIdx < spIdx) {
		k := strings.ToLower(strings.TrimSpace(line[:eqIdx]))
		v := strings.TrimSpace(line[eqIdx+1:])
		if k != "" && v != "" {
			return k, v, true
		}
	}
	if spIdx <= 0 {
		return "", "", false
	}
	k := strings.ToLower(strings.TrimSpace(line[:spIdx]))
	v := strings.TrimSpace(line[spIdx+1:])
	if k == "" || v == "" {
		return "", "", false
	}
	return k, v, true
}

func trimMatchingQuotes(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		return s[1 : len(s)-1]
	}
	return s
}

// ExportSSHConfig renders saved hosts in OpenSSH client config format without exporting secrets.
func (s *Store) ExportSSHConfig(userID string) (string, int, error) {
	hosts, err := s.ListHosts(userID)
	if err != nil {
		return "", 0, err
	}

	used := make(map[string]int, len(hosts))
	aliases := make([]string, len(hosts))
	aliasByID := make(map[string]string, len(hosts))
	for i, h := range hosts {
		alias := sanitizeSSHHostAlias(h.Name, h.Host, used)
		aliases[i] = alias
		aliasByID[h.ID] = alias
	}

	var b strings.Builder
	b.WriteString("# Generated by Ryo SSH\n")
	b.WriteString(fmt.Sprintf("# Hosts: %d\n", len(hosts)))
	if edition.StoreRestricted {
		b.WriteString("# Only connection endpoints and usernames are exported.\n")
	} else {
		b.WriteString("# Passwords and inline private keys are omitted; configure IdentityFile locally if needed.\n")
	}

	if len(hosts) == 0 {
		b.WriteString("\n# No saved hosts.\n")
		return b.String(), 0, nil
	}

	for i, h := range hosts {
		hostVal := sanitizeSSHConfigValue(h.Host)
		if hostVal == "" {
			continue
		}
		b.WriteByte('\n')
		if grp := sanitizeSSHConfigValue(h.Group); grp != "" {
			b.WriteString(fmt.Sprintf("# [%s] %s\n", grp, sanitizeSSHConfigValue(h.Name)))
		}
		b.WriteString(fmt.Sprintf("Host %s\n", aliases[i]))
		b.WriteString(fmt.Sprintf("  HostName %s\n", hostVal))
		if h.Port > 0 && h.Port != 22 {
			b.WriteString(fmt.Sprintf("  Port %d\n", h.Port))
		}
		if u := sanitizeSSHConfigValue(h.Username); u != "" {
			b.WriteString(fmt.Sprintf("  User %s\n", u))
		}
		if jumpAlias := aliasByID[h.JumpHostID]; jumpAlias != "" && jumpAlias != aliases[i] {
			b.WriteString(fmt.Sprintf("  ProxyJump %s\n", jumpAlias))
		}
		if h.KeepAliveSec > 0 {
			b.WriteString(fmt.Sprintf("  ServerAliveInterval %d\n", h.KeepAliveSec))
		}
		if !edition.StoreRestricted {
			if idFile := extractIdentityFileNote(h.Notes); idFile != "" {
				b.WriteString(fmt.Sprintf("  IdentityFile %s\n", idFile))
			}
		}
	}
	return b.String(), len(hosts), nil
}

func sanitizeSSHConfigValue(v string) string {
	v = strings.ReplaceAll(v, "\r", " ")
	v = strings.ReplaceAll(v, "\n", " ")
	return strings.TrimSpace(v)
}

func sanitizeSSHHostAlias(name, fallbackHost string, used map[string]int) string {
	clean := func(raw string) string {
		raw = sanitizeSSHConfigValue(raw)
		var out strings.Builder
		lastDash := false
		for i := 0; i < len(raw); i++ {
			c := raw[i]
			switch {
			case c == '*' || c == '?' || c == '#' || c == '"' || c == '\'':
				continue
			case c == ' ' || c == '\t':
				if out.Len() > 0 && !lastDash {
					out.WriteByte('-')
					lastDash = true
				}
			default:
				out.WriteByte(c)
				lastDash = false
			}
		}
		return strings.Trim(out.String(), "-")
	}
	base := clean(name)
	if base == "" {
		base = clean(fallbackHost)
	}
	if base == "" {
		base = "host"
	}
	if used[base] == 0 {
		used[base] = 1
		return base
	}
	n := used[base] + 1
	for {
		candidate := fmt.Sprintf("%s-%d", base, n)
		if used[candidate] == 0 {
			used[base] = n
			used[candidate] = 1
			return candidate
		}
		n++
	}
}

func extractIdentityFileNote(notes string) string {
	for _, line := range strings.Split(notes, "\n") {
		trimmed := strings.TrimSpace(line)
		if len(trimmed) > len("IdentityFile:") && strings.EqualFold(trimmed[:len("IdentityFile:")], "IdentityFile:") {
			return sanitizeSSHConfigValue(trimmed[len("IdentityFile:"):])
		}
	}
	return ""
}
