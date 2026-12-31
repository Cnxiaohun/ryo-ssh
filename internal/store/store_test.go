package store

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"strings"
	"testing"

	"ryo-ssh/internal/crypto"
	"ryo-ssh/internal/edition"
)

func genTestRSAKeyPEM(t *testing.T) string {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der := x509.MarshalPKCS1PrivateKey(priv)
	return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: der}))
}

func TestStoreHostsCredentialsAndVaultLock(t *testing.T) {
	dir := t.TempDir()
	mk, err := crypto.LoadOrCreateMasterKey(dir + "/master.key")
	if err != nil {
		t.Fatal(err)
	}
	st, err := NewStore(dir, mk)
	if err != nil {
		t.Fatal(err)
	}

	// Default convenience mode: unlocked out of the box
	locked, _, err := st.VaultStatus("1000")
	if err != nil {
		t.Fatal(err)
	}
	if locked {
		t.Fatal("expected default convenience mode to be unlocked")
	}

	if edition.StoreRestricted {
		if _, err := st.UpsertCredential("1000", Credential{Name: "Key", AuthType: AuthPrivateKey, PrivateKey: "secret"}); err != ErrStoreFeatureDisabled {
			t.Fatalf("expected ErrStoreFeatureDisabled for UpsertCredential, got %v", err)
		}
		if err := st.ConfigureVaultLock("1000", true, "pass1234"); err != ErrStoreFeatureDisabled {
			t.Fatalf("expected ErrStoreFeatureDisabled for ConfigureVaultLock, got %v", err)
		}
		saved, err := st.UpsertHost("1000", Host{
			Name:       "App Server",
			Host:       "10.0.1.50",
			Port:       2222,
			Username:   "ops",
			AuthType:   AuthPassword,
			Password:   "should-not-persist",
			PrivateKey: "should-not-persist-key",
			Passphrase: "kp",
			JumpHostID: "some-jump",
		}, false)
		if err != nil {
			t.Fatal(err)
		}
		if saved.HasSecret || saved.AuthType != AuthInteractive || saved.JumpHostID != "" {
			t.Fatalf("store edition leaked secret/auth fields: %+v", saved)
		}
		resolved, err := st.ResolveHostAuth("1000", saved.ID)
		if err != nil {
			t.Fatal(err)
		}
		if resolved.Password != "" || resolved.PrivateKey != "" || resolved.Passphrase != "" || len(resolved.JumpChain) != 0 {
			t.Fatalf("store edition resolved forbidden secrets: %+v", resolved)
		}
		return
	}

	// Create reusable credential
	pemKey := genTestRSAKeyPEM(t)
	cred, err := st.UpsertCredential("1000", Credential{
		Name:       "Prod Root Key",
		AuthType:   AuthPrivateKey,
		Username:   "ops",
		PrivateKey: pemKey,
		Passphrase: "key-pass",
	})
	if err != nil {
		t.Fatal(err)
	}
	if cred.PrivateKey != "" || !cred.HasSecret {
		t.Fatal("expected masked credential in response with HasSecret=true")
	}

	// Create jump host and target host referencing the credential
	jump, err := st.UpsertHost("1000", Host{
		Name:     "Bastion",
		Host:     "10.0.0.1",
		Port:     22,
		Username: "jump",
		AuthType: AuthPassword,
		Password: "jump-password",
	}, false)
	if err != nil {
		t.Fatal(err)
	}

	target, err := st.UpsertHost("1000", Host{
		Name:         "App Server",
		Host:         "10.0.1.50",
		Port:         2222,
		Icon:         "redhat",
		CredentialID: cred.ID,
		JumpHostID:   jump.ID,
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	if target.Icon != "redhat" {
		t.Fatalf("expected icon redhat, got %q", target.Icon)
	}

	// Resolve auth in convenience mode
	resolved, err := st.ResolveHostAuth("1000", target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if resolved.Username != "ops" || resolved.PrivateKey != pemKey || resolved.Passphrase != "key-pass" {
		t.Fatalf("unexpected resolved credential: %+v", resolved)
	}
	if len(resolved.JumpChain) != 1 || resolved.JumpChain[0].Password != "jump-password" {
		t.Fatalf("unexpected jump chain: %+v", resolved.JumpChain)
	}

	// User isolation check
	if _, err := st.ResolveHostAuth("1001", target.ID); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound for different user, got %v", err)
	}

	// Enable Vault Lock and test lock/unlock cycle
	if err := st.ConfigureVaultLock("1000", true, "my-master-pass"); err != nil {
		t.Fatal(err)
	}
	st.LockVault("1000")
	locked, _, err = st.VaultStatus("1000")
	if err != nil || !locked {
		t.Fatalf("expected vault locked=true, err=%v", err)
	}
	if _, err := st.ResolveHostAuth("1000", target.ID); err != ErrVaultLocked {
		t.Fatalf("expected ErrVaultLocked, got %v", err)
	}
	if err := st.UnlockVault("1000", "wrong-pass"); err != ErrInvalidPass {
		t.Fatalf("expected ErrInvalidPass, got %v", err)
	}
	if err := st.UnlockVault("1000", "my-master-pass"); err != nil {
		t.Fatal(err)
	}
	resolved2, err := st.ResolveHostAuth("1000", target.ID)
	if err != nil || resolved2.PrivateKey != pemKey {
		t.Fatalf("failed to resolve after unlock: %v", err)
	}

	// Disable Vault Lock back to convenience mode
	if err := st.ConfigureVaultLock("1000", false, "my-master-pass"); err != nil {
		t.Fatal(err)
	}
	resolved3, err := st.ResolveHostAuth("1000", target.ID)
	if err != nil || resolved3.PrivateKey != pemKey {
		t.Fatalf("failed to resolve after disabling lock: %v", err)
	}
}

func TestImportOpenSSHConfig(t *testing.T) {
	dir := t.TempDir()
	mk, _ := crypto.LoadOrCreateMasterKey(dir + "/master.key")
	st, _ := NewStore(dir, mk)

	cfg := `
Host nas-home
  HostName=192.168.1.20 # primary lan
  User "admin"
  Port=2222
  ServerAliveInterval 45

Host *
  ServerAliveInterval 60
`
	imported, err := st.ImportSSHConfig("1000", cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(imported) != 1 {
		t.Fatalf("expected 1 imported host, got %d", len(imported))
	}
	if imported[0].Host != "192.168.1.20" || imported[0].Port != 2222 || imported[0].Username != "admin" || imported[0].KeepAliveSec != 45 {
		t.Fatalf("unexpected imported host: %+v", imported[0])
	}
}

func TestExportOpenSSHConfig(t *testing.T) {
	dir := t.TempDir()
	mk, _ := crypto.LoadOrCreateMasterKey(dir + "/master.key")
	st, _ := NewStore(dir, mk)

	emptyCfg, count, err := st.ExportSSHConfig("1000")
	if err != nil {
		t.Fatal(err)
	}
	if count != 0 || !strings.Contains(emptyCfg, "No saved hosts") {
		t.Fatalf("unexpected empty export: count=%d cfg=%q", count, emptyCfg)
	}

	bastion, err := st.UpsertHost("1000", Host{
		Name:     "Jump Box",
		Group:    "Infra",
		Host:     "jump.example.com",
		Port:     22,
		Username: "ops",
		AuthType: AuthPassword,
		Password: "top-secret-password",
	}, false)
	if err != nil {
		t.Fatal(err)
	}
	_, err = st.UpsertHost("1000", Host{
		Name:         "Jump Box",
		Group:        "Prod",
		Host:         "10.0.1.50",
		Port:         2222,
		Username:     "deploy",
		AuthType:     AuthPrivateKey,
		PrivateKey:   "-----BEGIN PRIVATE KEY-----\nSECRET\n-----END PRIVATE KEY-----",
		JumpHostID:   bastion.ID,
		KeepAliveSec: 60,
		Notes:        "IdentityFile: ~/.ssh/id_ed25519",
	}, false)
	if err != nil {
		t.Fatal(err)
	}

	cfg, count, err := st.ExportSSHConfig("1000")
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("expected 2 exported hosts, got %d", count)
	}
	if strings.Contains(cfg, "top-secret-password") || strings.Contains(cfg, "BEGIN PRIVATE KEY") {
		t.Fatalf("exported config leaked secrets:\n%s", cfg)
	}
	for _, want := range []string{
		"Host Jump-Box\n",
		"HostName jump.example.com\n",
		"User ops\n",
		"Host Jump-Box-2\n",
		"HostName 10.0.1.50\n",
		"Port 2222\n",
		"User deploy\n",
		"ServerAliveInterval 60\n",
	} {
		if !strings.Contains(cfg, want) {
			t.Fatalf("expected %q in exported config:\n%s", want, cfg)
		}
	}
	if !edition.StoreRestricted {
		for _, want := range []string{"ProxyJump Jump-Box\n", "IdentityFile ~/.ssh/id_ed25519\n"} {
			if !strings.Contains(cfg, want) {
				t.Fatalf("expected %q in exported config:\n%s", want, cfg)
			}
		}
	} else if strings.Contains(cfg, "IdentityFile") || strings.Contains(cfg, "ProxyJump") {
		t.Fatalf("store edition should not export IdentityFile/ProxyJump:\n%s", cfg)
	}

	// Verify exported config round-trips cleanly back through ImportSSHConfig.
	reimported, err := st.ImportSSHConfig("2000", cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(reimported) != 2 {
		t.Fatalf("expected 2 re-imported hosts, got %d", len(reimported))
	}
}

func TestUpdateSettingsLanguageAndWebListen(t *testing.T) {
	dir := t.TempDir()
	mk, _ := crypto.LoadOrCreateMasterKey(dir + "/master.key")
	st, _ := NewStore(dir, mk)

	saved, err := st.UpdateSettings("desktop", UserSettings{
		Theme:         "light",
		Language:      "en",
		WebListenMode: "lan",
		WebListenPort: 9922,
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Language != "en" || saved.WebListenMode != "lan" || saved.WebListenPort != 9922 {
		t.Fatalf("unexpected settings: %+v", saved)
	}

	// Invalid language should be ignored while keeping existing value.
	saved2, err := st.UpdateSettings("desktop", UserSettings{
		Language: "fr",
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved2.Language != "en" {
		t.Fatalf("expected language to stay en, got %q", saved2.Language)
	}
}
