package crypto

import (
	"path/filepath"
	"testing"
)

func TestMasterKeyAndEncryptDecrypt(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "master.key")

	k1, err := LoadOrCreateMasterKey(keyPath)
	if err != nil {
		t.Fatalf("LoadOrCreateMasterKey failed: %v", err)
	}
	if len(k1) != 32 {
		t.Fatalf("expected 32-byte key, got %d", len(k1))
	}

	k2, err := LoadOrCreateMasterKey(keyPath)
	if err != nil {
		t.Fatalf("reload key failed: %v", err)
	}
	if string(k1) != string(k2) {
		t.Fatal("reloaded master key mismatch")
	}

	u1, err := DeriveUserKey(k1, "1000")
	if err != nil {
		t.Fatal(err)
	}
	u2, err := DeriveUserKey(k1, "1001")
	if err != nil {
		t.Fatal(err)
	}
	if string(u1) == string(u2) {
		t.Fatal("different users should derive different keys")
	}

	secret := "s3cr3t-ssh-password-!@#"
	enc, err := EncryptString(u1, secret)
	if err != nil {
		t.Fatal(err)
	}
	if enc == secret || enc == "" {
		t.Fatalf("expected encrypted payload, got %q", enc)
	}

	dec, err := DecryptString(u1, enc)
	if err != nil {
		t.Fatal(err)
	}
	if dec != secret {
		t.Fatalf("decrypted mismatch: got %q, want %q", dec, secret)
	}

	if _, err := DecryptString(u2, enc); err == nil {
		t.Fatal("expected decryption with another user's key to fail")
	}
}
