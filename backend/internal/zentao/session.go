package zentao

import (
	"context"
	"errors"
	"sync"
	"time"
)

// Session is one authenticated connection held in the sidecar.
type Session struct {
	Client   *Client
	Config   Config
	User     User
	LastUsed time.Time

	mu       sync.Mutex
	stopOnce sync.Once
	stop     chan struct{}

	optionsMu        sync.Mutex
	optionsCache     map[int]BugFormOptions
	testOptionsCache map[int]TestTaskFormOptions
	buildsCache      map[string][]Option
	projectsCache    []Project
}

// StartKeepAlive pings my-profile so the ZenTao PHP session does not expire
// while DBX stays open. Cookie mode cannot re-login, so this is best effort.
func (s *Session) StartKeepAlive(interval time.Duration) {
	if interval <= 0 || s.stop != nil {
		return
	}
	s.stop = make(chan struct{})
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-s.stop:
				return
			case <-ticker.C:
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				if _, err := s.Client.Get(ctx, "my-profile.json"); err != nil &&
					errors.Is(err, ErrLoginRequired) && s.canRelogin() {
					// 保活时发现会话没了就地换一个（sso/password 能自己登），
					// 不用等用户下一次操作才碰壁。
					_, _ = s.Client.Login(ctx)
				}
				cancel()
			}
		}
	}()
}

// canRelogin 表示这个连接能在会话失效后自己恢复。
func (s *Session) canRelogin() bool {
	return s.Config.AuthMode == "sso" || s.Config.AuthMode == "password"
}

// Stop ends the keep-alive loop.
func (s *Session) Stop() {
	if s.stop == nil {
		return
	}
	s.stopOnce.Do(func() { close(s.stop) })
}

// Read runs a read request. In password mode a lost session is re-established
// once and the read retried. Writes never come through here.
func (s *Session) Read(ctx context.Context, fn func(context.Context) error) error {
	err := fn(ctx)
	if err == nil || !errors.Is(err, ErrLoginRequired) {
		return err
	}
	// sso 与 password 都能自己换回有效会话，cookie 模式只能让用户重新粘贴。
	if s.Config.AuthMode != "password" && s.Config.AuthMode != "sso" {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, loginErr := s.Client.Login(ctx); loginErr != nil {
		return err
	}
	return fn(ctx)
}

// Store keeps sessions keyed by DBX connection id.
type Store struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

func NewStore() *Store { return &Store{sessions: map[string]*Session{}} }

func (s *Store) Put(connectionID string, session *Session) {
	s.mu.Lock()
	previous := s.sessions[connectionID]
	session.LastUsed = time.Now()
	s.sessions[connectionID] = session
	s.mu.Unlock()
	if previous != nil && previous != session {
		previous.Stop()
	}
}

func (s *Store) Get(connectionID string) (*Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.sessions[connectionID]
	return session, ok
}

func (s *Store) Delete(connectionID string) {
	s.mu.Lock()
	previous := s.sessions[connectionID]
	delete(s.sessions, connectionID)
	s.mu.Unlock()
	if previous != nil {
		previous.Stop()
	}
}
