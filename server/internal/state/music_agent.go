package state

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"claudio-fm/server/internal/contracts"
)

type MusicAgentStore struct {
	path string
	mu   sync.Mutex
}

func NewMusicAgentStore(path string) *MusicAgentStore {
	return &MusicAgentStore{path: path}
}

func (s *MusicAgentStore) Load() (contracts.MusicSessionState, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) || len(data) == 0 {
		return contracts.MusicSessionState{}, false, nil
	}
	if err != nil {
		return contracts.MusicSessionState{}, false, err
	}

	var session contracts.MusicSessionState
	if err := json.Unmarshal(data, &session); err != nil {
		return contracts.MusicSessionState{}, false, err
	}
	return session, true, nil
}

func (s *MusicAgentStore) Save(session contracts.MusicSessionState) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	if strings.TrimSpace(session.UpdatedAt) == "" {
		session.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	}

	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, append(data, '\n'), 0o644)
}
