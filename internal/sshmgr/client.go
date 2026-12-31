package sshmgr

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"ryo-ssh/internal/edition"
	"ryo-ssh/internal/store"
	"golang.org/x/crypto/ssh"
)

// DialResult holds the connected SSH client and any intermediate jump clients that must be closed with it.
type DialResult struct {
	Client      *ssh.Client
	JumpClients []*ssh.Client
}

func (d *DialResult) Close() {
	if d == nil {
		return
	}
	if d.Client != nil {
		_ = d.Client.Close()
	}
	for i := len(d.JumpClients) - 1; i >= 0; i-- {
		if d.JumpClients[i] != nil {
			_ = d.JumpClients[i].Close()
		}
	}
}

// BuildClientConfig constructs an ssh.ClientConfig for a ResolvedAuth.
func BuildClientConfig(st *store.Store, userID string, auth *store.ResolvedAuth, runtimeSecret string) (*ssh.ClientConfig, error) {
	var methods []ssh.AuthMethod
	if edition.StoreRestricted {
		if runtimeSecret == "" {
			return nil, errors.New("interactive SSH password is required")
		}
		methods = append(methods, ssh.Password(runtimeSecret))
		methods = append(methods, ssh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
			answers := make([]string, len(questions))
			for i := range questions {
				answers[i] = runtimeSecret
			}
			return answers, nil
		}))
	} else {
		password := auth.Password
		passphrase := auth.Passphrase
		if runtimeSecret != "" {
			if auth.AuthType == store.AuthPrivateKey && auth.PrivateKey != "" && passphrase == "" {
				passphrase = runtimeSecret
			} else {
				password = runtimeSecret
			}
		}

		if auth.PrivateKey != "" {
			var signer ssh.Signer
			var err error
			if passphrase != "" {
				signer, err = ssh.ParsePrivateKeyWithPassphrase([]byte(auth.PrivateKey), []byte(passphrase))
			} else {
				signer, err = ssh.ParsePrivateKey([]byte(auth.PrivateKey))
			}
			if err != nil {
				return nil, fmt.Errorf("parse private key failed: %w", err)
			}
			methods = append(methods, ssh.PublicKeys(signer))
		}
		if password != "" {
			methods = append(methods, ssh.Password(password))
			methods = append(methods, ssh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
				answers := make([]string, len(questions))
				for i := range questions {
					answers[i] = password
				}
				return answers, nil
			}))
		}
		if len(methods) == 0 {
			return nil, errors.New("no authentication credentials available (provide password or private key)")
		}
	}

	hostKeyCallback := ssh.InsecureIgnoreHostKey()
	if st != nil {
		hostKeyCallback = func(hostname string, remote net.Addr, key ssh.PublicKey) error {
			sum := sha256.Sum256(key.Marshal())
			fp := "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])
			pub := base64.StdEncoding.EncodeToString(key.Marshal())
			return st.VerifyOrTrustHostKey(userID, hostname, key.Type(), fp, pub)
		}
	}

	username := strings.TrimSpace(auth.Username)
	if username == "" {
		username = "root"
	}

	return &ssh.ClientConfig{
		User:            username,
		Auth:            methods,
		HostKeyCallback: hostKeyCallback,
		Timeout:         15 * time.Second,
	}, nil
}

// DialSSH connects to the target host, traversing any jump host chain if configured.
func DialSSH(ctx context.Context, st *store.Store, userID string, auth *store.ResolvedAuth, runtimeSecret string) (*DialResult, error) {
	if auth == nil {
		return nil, errors.New("missing resolved auth")
	}

	var jumpClients []*ssh.Client
	var currentClient *ssh.Client

	cleanup := func() {
		for i := len(jumpClients) - 1; i >= 0; i-- {
			_ = jumpClients[i].Close()
		}
	}

	if !edition.StoreRestricted {
		for _, jump := range auth.JumpChain {
			cfg, err := BuildClientConfig(st, userID, jump, "")
			if err != nil {
				cleanup()
				return nil, fmt.Errorf("jump host %s config: %w", jump.Host.Name, err)
			}
			addr := fmt.Sprintf("%s:%d", jump.Host.Host, jump.Host.Port)
			var next *ssh.Client
			if currentClient == nil {
				next, err = dialDirect(ctx, addr, cfg)
			} else {
				next, err = dialViaClient(ctx, currentClient, addr, cfg)
			}
			if err != nil {
				cleanup()
				return nil, fmt.Errorf("jump host %s (%s): %w", jump.Host.Name, addr, err)
			}
			jumpClients = append(jumpClients, next)
			currentClient = next
		}
	}

	cfg, err := BuildClientConfig(st, userID, auth, runtimeSecret)
	if err != nil {
		cleanup()
		return nil, err
	}
	targetAddr := fmt.Sprintf("%s:%d", auth.Host.Host, auth.Host.Port)
	var target *ssh.Client
	if currentClient == nil {
		target, err = dialDirect(ctx, targetAddr, cfg)
	} else {
		target, err = dialViaClient(ctx, currentClient, targetAddr, cfg)
	}
	if err != nil {
		cleanup()
		return nil, err
	}

	return &DialResult{
		Client:      target,
		JumpClients: jumpClients,
	}, nil
}

func dialDirect(ctx context.Context, addr string, cfg *ssh.ClientConfig) (*ssh.Client, error) {
	d := net.Dialer{Timeout: cfg.Timeout}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	c, chans, reqs, err := ssh.NewClientConn(conn, addr, cfg)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	return ssh.NewClient(c, chans, reqs), nil
}

func dialViaClient(ctx context.Context, jump *ssh.Client, addr string, cfg *ssh.ClientConfig) (*ssh.Client, error) {
	type dialRes struct {
		conn net.Conn
		err  error
	}
	ch := make(chan dialRes, 1)
	go func() {
		conn, err := jump.Dial("tcp", addr)
		ch <- dialRes{conn: conn, err: err}
	}()
	var conn net.Conn
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r := <-ch:
		if r.err != nil {
			return nil, r.err
		}
		conn = r.conn
	}
	c, chans, reqs, err := ssh.NewClientConn(conn, addr, cfg)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	return ssh.NewClient(c, chans, reqs), nil
}
