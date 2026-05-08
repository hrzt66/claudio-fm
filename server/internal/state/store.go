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

type Snapshot struct {
	Messages   []string             `json:"messages"`
	Recent     []contracts.PlanItem `json:"recent"`
	MusicQueue contracts.MusicQueue `json:"musicQueue,omitempty"`
	UpdatedAt  string               `json:"updatedAt"`
}

type Store struct {
	path string
	mu   sync.Mutex
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

func (s *Store) Load() (Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadUnlocked()
}

func (s *Store) AppendMessage(message string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	snapshot, err := s.loadUnlocked()
	if err != nil {
		return err
	}
	snapshot.Messages = append(snapshot.Messages, message)
	snapshot.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	return s.saveUnlocked(snapshot)
}

func (s *Store) MusicQueue() (contracts.MusicQueue, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	snapshot, err := s.loadUnlocked()
	if err != nil {
		return contracts.MusicQueue{}, false, err
	}
	queue := normalizeQueue(snapshot.MusicQueue)
	if len(queue.Tracks) == 0 {
		return contracts.MusicQueue{}, false, nil
	}
	return queue, true, nil
}

func (s *Store) SaveMusicQueue(queue contracts.MusicQueue) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	snapshot, err := s.loadUnlocked()
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	queue = normalizeQueue(queue)
	if queue.GeneratedAt == "" {
		queue.GeneratedAt = now
	}
	queue.UpdatedAt = now
	snapshot.MusicQueue = queue
	snapshot.UpdatedAt = now
	return s.saveUnlocked(snapshot)
}

func (s *Store) AdvanceMusicQueue() (contracts.MusicQueue, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	snapshot, err := s.loadUnlocked()
	if err != nil {
		return contracts.MusicQueue{}, err
	}
	queue := normalizeQueue(snapshot.MusicQueue)
	if len(queue.Tracks) == 0 {
		return contracts.MusicQueue{}, errors.New("music queue has no tracks")
	}
	queue.CurrentIndex = (queue.CurrentIndex + 1) % len(queue.Tracks)
	now := time.Now().UTC().Format(time.RFC3339)
	if queue.GeneratedAt == "" {
		queue.GeneratedAt = now
	}
	queue.UpdatedAt = now
	snapshot.MusicQueue = queue
	snapshot.UpdatedAt = now
	if err := s.saveUnlocked(snapshot); err != nil {
		return contracts.MusicQueue{}, err
	}
	return queue, nil
}

func (s *Store) InsertMusicQueueTrack(track contracts.StaticTrack) (contracts.MusicQueue, error) {
	if strings.TrimSpace(track.Title) == "" {
		return contracts.MusicQueue{}, errors.New("music queue track title is required")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	snapshot, err := s.loadUnlocked()
	if err != nil {
		return contracts.MusicQueue{}, err
	}
	queue := normalizeQueue(snapshot.MusicQueue)
	for index, existing := range queue.Tracks {
		if sameTrack(existing, track) {
			queue.CurrentIndex = index
			now := time.Now().UTC().Format(time.RFC3339)
			if queue.GeneratedAt == "" {
				queue.GeneratedAt = now
			}
			queue.UpdatedAt = now
			snapshot.MusicQueue = queue
			snapshot.UpdatedAt = now
			if err := s.saveUnlocked(snapshot); err != nil {
				return contracts.MusicQueue{}, err
			}
			return queue, nil
		}
	}

	insertAt := queue.CurrentIndex
	if len(queue.Tracks) == 0 {
		insertAt = 0
	}
	queue.Tracks = append(queue.Tracks, contracts.StaticTrack{})
	copy(queue.Tracks[insertAt+1:], queue.Tracks[insertAt:])
	queue.Tracks[insertAt] = track
	queue.CurrentIndex = insertAt
	if len(queue.Tracks) > 10 {
		queue.Tracks = queue.Tracks[:10]
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if queue.GeneratedAt == "" {
		queue.GeneratedAt = now
	}
	queue.UpdatedAt = now
	snapshot.MusicQueue = queue
	snapshot.UpdatedAt = now
	if err := s.saveUnlocked(snapshot); err != nil {
		return contracts.MusicQueue{}, err
	}
	return queue, nil
}

func (s *Store) loadUnlocked() (Snapshot, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return Snapshot{}, nil
	}
	if err != nil {
		return Snapshot{}, err
	}
	if len(data) == 0 {
		return Snapshot{}, nil
	}
	var snapshot Snapshot
	if err := json.Unmarshal(data, &snapshot); err != nil {
		return Snapshot{}, err
	}
	return snapshot, nil
}

func (s *Store) saveUnlocked(snapshot Snapshot) error {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, append(data, '\n'), 0o644)
}

func normalizeQueue(queue contracts.MusicQueue) contracts.MusicQueue {
	if len(queue.Tracks) == 0 {
		queue.CurrentIndex = 0
		return queue
	}
	if queue.CurrentIndex < 0 || queue.CurrentIndex >= len(queue.Tracks) {
		queue.CurrentIndex = 0
	}
	return queue
}

func sameTrack(left, right contracts.StaticTrack) bool {
	return strings.EqualFold(strings.TrimSpace(left.Title), strings.TrimSpace(right.Title)) &&
		strings.EqualFold(strings.TrimSpace(left.Artist), strings.TrimSpace(right.Artist))
}
