package store

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"testing"

	"ryo-ssh/internal/crypto"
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
  HostName 192.168.1.20
  User admin
  Port 2222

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
	if imported[0].Host != "192.168.1.20" || imported[0].Port != 2222 || imported[0].Username != "admin" {
		t.Fatalf("unexpected imported host: %+v", imported[0])
	}
}
