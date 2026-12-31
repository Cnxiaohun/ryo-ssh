package sshmgr

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"testing"

	"ryo-ssh/internal/edition"
	"ryo-ssh/internal/store"
)

func TestBuildClientConfigStoreMode(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keyPEM := string(pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(priv),
	}))

	auth := &store.ResolvedAuth{
		Host:       store.Host{Host: "127.0.0.1", Port: 22},
		Username:   "tester",
		AuthType:   store.AuthPrivateKey,
		Password:   "stored-pass",
		PrivateKey: keyPEM,
	}

	if edition.StoreRestricted {
		if _, err := BuildClientConfig(nil, "1000", auth, ""); err == nil {
			t.Fatal("expected error when runtimeSecret is empty in store mode")
		}
		cfg, err := BuildClientConfig(nil, "1000", auth, "manual-pass")
		if err != nil {
			t.Fatalf("expected runtimeSecret password auth to succeed: %v", err)
		}
		if len(cfg.Auth) != 2 {
			t.Fatalf("expected only password + keyboard-interactive auth methods (no publickey), got %d", len(cfg.Auth))
		}
	} else {
		cfg, err := BuildClientConfig(nil, "1000", auth, "")
		if err != nil {
			t.Fatalf("expected default mode to allow stored credentials: %v", err)
		}
		if len(cfg.Auth) == 0 {
			t.Fatal("expected auth methods in default mode")
		}
	}
}
