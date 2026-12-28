package sshmgr

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"ryo-ssh/internal/store"
	"github.com/google/uuid"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

const scrollbackLimit = 64 * 1024

var ErrSessionNotFound = errors.New("ssh session not found")

type SessionInfo struct {
	ID        string    `json:"id"`
	HostID    string    `json:"hostId"`
	HostName  string    `json:"hostName"`
	Addr      string    `json:"addr"`
	Username  string    `json:"username"`
	Status    string    `json:"status"` // "connected" | "closed"
	CreatedAt time.Time `json:"createdAt"`
}

type Subscriber struct {
	id string
	ch chan []byte
}

func (sub *Subscriber) Chunks() <-chan []byte {
	return sub.ch
}

// Session represents an active interactive SSH PTY session with an optional lazy SFTP client.
type Session struct {
	ID        string
	UserID    string
	HostID    string
	HostName  string
	Addr      string
	Username  string
	CreatedAt time.Time

	dial     *DialResult
	sshSess  *ssh.Session
	stdin    io.WriteCloser
	sftpMu   sync.Mutex
	sftpCli  *sftp.Client
	closedCh chan struct{}
	closeErr error

	mu          sync.Mutex
	closed      bool
	scrollback  []byte
	subscribers map[string]*Subscriber
	lastCols    int
	lastRows    int
	prevCPU     *cpuSample
	prevNet     *netSample
	prevTime    time.Time
}

type SessionManager struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

func NewSessionManager() *SessionManager {
	return &SessionManager{
		sessions: make(map[string]*Session),
	}
}

// OpenSession dials the SSH server, starts a PTY shell, and registers the session.
func (m *SessionManager) OpenSession(
	ctx context.Context,
	st *store.Store,
	userID string,
	auth *store.ResolvedAuth,
	runtimeSecret string,
	cols, rows int,
) (*Session, error) {
	if cols <= 0 {
		cols = 120
	}
	if rows <= 0 {
		rows = 32
	}
	dial, err := DialSSH(ctx, st, userID, auth, runtimeSecret)
	if err != nil {
		return nil, err
	}

	sshSess, err := dial.Client.NewSession()
	if err != nil {
		dial.Close()
		return nil, err
	}

	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}
	if err := sshSess.RequestPty("xterm-256color", rows, cols, modes); err != nil {
		_ = sshSess.Close()
		dial.Close()
		return nil, err
	}

	stdin, err := sshSess.StdinPipe()
	if err != nil {
		_ = sshSess.Close()
		dial.Close()
		return nil, err
	}
	stdout, err := sshSess.StdoutPipe()
	if err != nil {
		_ = sshSess.Close()
		dial.Close()
		return nil, err
	}
	stderr, err := sshSess.StderrPipe()
	if err != nil {
		_ = sshSess.Close()
		dial.Close()
		return nil, err
	}

	if err := sshSess.Shell(); err != nil {
		_ = sshSess.Close()
		dial.Close()
		return nil, err
	}

	s := &Session{
		ID:          uuid.NewString(),
		UserID:      userID,
		HostID:      auth.Host.ID,
		HostName:    auth.Host.Name,
		Addr:        fmt.Sprintf("%s:%d", auth.Host.Host, auth.Host.Port),
		Username:    auth.Username,
		CreatedAt:   time.Now().UTC(),
		dial:        dial,
		sshSess:     sshSess,
		stdin:       stdin,
		closedCh:    make(chan struct{}),
		subscribers: make(map[string]*Subscriber),
		lastCols:    cols,
		lastRows:    rows,
	}

	m.mu.Lock()
	m.sessions[s.ID] = s
	m.mu.Unlock()

	if auth.Host.ID != "" && st != nil {
		st.TouchHostUsed(userID, auth.Host.ID)
	}

	go s.pumpOutput(stdout)
	go s.pumpOutput(stderr)
	go s.waitExit()
	go s.keepaliveLoop(auth.Host.KeepAliveSec)

	if auth.Host.StartupCmd != "" {
		go func() {
			select {
			case <-s.closedCh:
				return
			case <-time.After(350 * time.Millisecond):
				_ = s.Write([]byte(auth.Host.StartupCmd + "\n"))
			}
		}()
	}

	return s, nil
}

func (s *Session) pumpOutput(r io.Reader) {
	buf := make([]byte, 16*1024)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			chunk := make([]byte, n)
			copy(chunk, buf[:n])
			s.appendAndFanout(chunk)
		}
		if err != nil {
			return
		}
	}
}

func (s *Session) appendAndFanout(chunk []byte) {
	s.mu.Lock()
	s.scrollback = append(s.scrollback, chunk...)
	if len(s.scrollback) > scrollbackLimit {
		s.scrollback = s.scrollback[len(s.scrollback)-scrollbackLimit:]
	}
	subs := make([]*Subscriber, 0, len(s.subscribers))
	for _, sub := range s.subscribers {
		subs = append(subs, sub)
	}
	s.mu.Unlock()

	for _, sub := range subs {
		select {
		case sub.ch <- chunk:
		default:
			// Slow consumer: drop oldest or skip to avoid blocking SSH read loop
		}
	}
}

func (s *Session) waitExit() {
	err := s.sshSess.Wait()
	s.closeWithError(err)
}

func (s *Session) keepaliveLoop(sec int) {
	if sec <= 0 {
		sec = 20
	}
	t := time.NewTicker(time.Duration(sec) * time.Second)
	defer t.Stop()
	for {
		select {
		case <-s.closedCh:
			return
		case <-t.C:
			if s.dial != nil && s.dial.Client != nil {
				_, _, _ = s.dial.Client.SendRequest("keepalive@openssh.com", true, nil)
			}
		}
	}
}

func (s *Session) closeWithError(err error) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	s.closeErr = err
	close(s.closedCh)
	subs := s.subscribers
	s.subscribers = map[string]*Subscriber{}
	s.mu.Unlock()

	for _, sub := range subs {
		close(sub.ch)
	}

	s.sftpMu.Lock()
	if s.sftpCli != nil {
		_ = s.sftpCli.Close()
		s.sftpCli = nil
	}
	s.sftpMu.Unlock()

	if s.stdin != nil {
		_ = s.stdin.Close()
	}
	if s.sshSess != nil {
		_ = s.sshSess.Close()
	}
	if s.dial != nil {
		s.dial.Close()
	}
}

func (s *Session) Write(data []byte) error {
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed {
		return io.ErrClosedPipe
	}
	_, err := s.stdin.Write(data)
	return err
}

func (s *Session) Resize(cols, rows int) error {
	if cols <= 0 || rows <= 0 {
		return nil
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return io.ErrClosedPipe
	}
	if s.lastCols == cols && s.lastRows == rows {
		s.mu.Unlock()
		return nil
	}
	s.lastCols = cols
	s.lastRows = rows
	s.mu.Unlock()
	return s.sshSess.WindowChange(rows, cols)
}

// Subscribe attaches a listener and returns initial scrollback snapshot plus a live channel.
func (s *Session) Subscribe() (snapshot []byte, sub *Subscriber, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return append([]byte(nil), s.scrollback...), nil, io.EOF
	}
	snap := make([]byte, len(s.scrollback))
	copy(snap, s.scrollback)
	sub = &Subscriber{
		id: uuid.NewString(),
		ch: make(chan []byte, 256),
	}
	s.subscribers[sub.id] = sub
	return snap, sub, nil
}

func (s *Session) Unsubscribe(sub *Subscriber) {
	if sub == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.subscribers[sub.id]; ok {
		delete(s.subscribers, sub.id)
		close(sub.ch)
	}
}

func (s *Session) Info() SessionInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	status := "connected"
	if s.closed {
		status = "closed"
	}
	return SessionInfo{
		ID:        s.ID,
		HostID:    s.HostID,
		HostName:  s.HostName,
		Addr:      s.Addr,
		Username:  s.Username,
		Status:    status,
		CreatedAt: s.CreatedAt,
	}
}

func (m *SessionManager) Get(userID, sessionID string) (*Session, error) {
	m.mu.RLock()
	s, ok := m.sessions[sessionID]
	m.mu.RUnlock()
	if !ok || s.UserID != userID {
		return nil, ErrSessionNotFound
	}
	return s, nil
}

func (m *SessionManager) List(userID string) []SessionInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []SessionInfo
	for _, s := range m.sessions {
		if s.UserID == userID {
			list = append(list, s.Info())
		}
	}
	return list
}

func (m *SessionManager) Close(userID, sessionID string) error {
	m.mu.Lock()
	s, ok := m.sessions[sessionID]
	if ok && s.UserID == userID {
		delete(m.sessions, sessionID)
	} else {
		ok = false
	}
	m.mu.Unlock()
	if !ok {
		return ErrSessionNotFound
	}
	s.closeWithError(nil)
	return nil
}

// BroadcastInput writes identical terminal input to all selected active sessions belonging to userID.
func (m *SessionManager) BroadcastInput(userID string, sessionIDs []string, data []byte) map[string]string {
	errs := make(map[string]string)
	for _, id := range sessionIDs {
		s, err := m.Get(userID, id)
		if err != nil {
			errs[id] = err.Error()
			continue
		}
		if err := s.Write(data); err != nil {
			errs[id] = err.Error()
		}
	}
	return errs
}

func (m *SessionManager) CloseAll() {
	m.mu.Lock()
	all := make([]*Session, 0, len(m.sessions))
	for _, s := range m.sessions {
		all = append(all, s)
	}
	m.sessions = make(map[string]*Session)
	m.mu.Unlock()
	for _, s := range all {
		s.closeWithError(nil)
	}
}
