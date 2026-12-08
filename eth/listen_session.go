package eth

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/log"
)

var listenSessionName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// listenSession writes transaction observations to a per-experiment file. While
// no session is open, Logger returns nil and observations are not recorded.
type listenSession struct {
	dir string

	mu     sync.RWMutex
	file   *os.File
	logger log.Logger
	name   string
}

func newListenSession(dir string) *listenSession {
	return &listenSession{dir: dir}
}

// Logger returns the logger of the open session, or nil if there is none.
func (s *listenSession) Logger() log.Logger {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.logger
}

// start opens <dir>/listen-<name>.log and writes the session start record.
func (s *listenSession) start(name string, peers []map[string]string) (string, error) {
	if !listenSessionName.MatchString(name) {
		return "", errors.New("session name must match [A-Za-z0-9_-]{1,64}")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.logger != nil {
		return "", fmt.Errorf("session %q is already running", s.name)
	}
	path := filepath.Join(s.dir, "listen-"+name+".log")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", fmt.Errorf("open session log: %w", err)
	}
	s.file, s.name = f, name
	s.logger = log.NewLogger(log.JSONHandler(f))
	s.logger.Info("session_start",
		"timestamp", time.Now().Format(time.RFC3339Nano),
		"session", name,
		"peer_count", len(peers),
		"peers", peers,
	)
	return path, nil
}

// stop writes the session end record and closes the file. It is a no-op when
// no session is open.
func (s *listenSession) stop(peers []map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.logger == nil {
		return nil
	}
	s.logger.Info("session_end",
		"timestamp", time.Now().Format(time.RFC3339Nano),
		"session", s.name,
		"peer_count", len(peers),
		"peers", peers,
	)
	err := s.file.Close()
	s.file, s.logger, s.name = nil, nil, ""
	return err
}

// peerSnapshot lists the ID and address of every currently connected peer.
func (h *handler) peerSnapshot() []map[string]string {
	peers := h.peers.all()
	out := make([]map[string]string, 0, len(peers))
	for _, p := range peers {
		out = append(out, map[string]string{
			"id": p.ID(),
			"ip": p.Node().IP().String(),
		})
	}
	return out
}
