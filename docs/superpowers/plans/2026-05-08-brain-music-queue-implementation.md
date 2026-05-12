# Brain Music Queue Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a locally persisted, backend-owned Music tab queue where Brain recommends ten tracks from the user's playlists per fixed listening slot, playback loops through that queue, and requested songs are inserted immediately.

**Architecture:** Add shared queue contracts, persist the queue in the state service, add planner/Brain queue recommendation with deterministic fallback, expose gateway queue endpoints, and move frontend Music tab playback to the saved queue. Keep pure queue behavior in small helper modules so state transitions can be tested without a browser.

**Tech Stack:** Go 1.24 backend services with `net/http` and JSON file persistence; Node `node:test` frontend tests; vanilla ES modules in the frontend.

---

## File Map

- `server/internal/contracts/contracts.go`: add `MusicQueue`, `MusicQueueResponse`, and queue request structs.
- `server/internal/state/store.go`: persist `MusicQueue` in the existing `Snapshot` and add queue mutation methods.
- `server/internal/state/store_test.go`: cover load/save, next wrapping, and requested-song insertion.
- `server/internal/brain/openai.go`: add `QueuePlanner` support to request ten local playlist tracks from Brain.
- `server/internal/brain/openai_test.go`: cover queue recommendation prompt, parsing, and strict local candidate context.
- `server/internal/planner/planner.go`: add queue building, slot selection, Brain sanitization, and deterministic fallback.
- `server/internal/planner/planner_test.go`: cover slot selection, Brain queue use, sanitization, fallback, and duplicates.
- `server/cmd/planner-service/main.go`: add `/music/queue/recommend`.
- `server/cmd/state-service/main.go`: add `/music/queue`, `/music/queue/next`, and `/music/queue/request`.
- `server/cmd/gateway-service/main.go`: add public `/api/music/queue`, `/api/music/queue/next`, and `/api/music/queue/request`.
- `server/cmd/gateway-service/main_test.go`: cover queue response preview URL rewriting and queue wrapping handler helpers.
- `frontend/src/services/musicQueue.js`: new frontend API client and pure queue normalizer.
- `frontend/tests/musicQueue.test.js`: cover queue fetch, next, request persistence calls, and normalization.
- `frontend/src/components/musicList.js`: allow rendering a queue as the Music tab source.
- `frontend/tests/musicList.test.js`: add queue rendering expectations.
- `frontend/src/services/brainActions.js`: persist requested songs through the queue request callback.
- `frontend/tests/brainActions.test.js`: cover requested-song action calling queue persistence.
- `frontend/src/main.js`: wire queue load, playback ended next-track flow, requested-song insertion, and Music tab rendering.

---

### Task 1: Add Shared Queue Contracts

**Files:**
- Modify: `server/internal/contracts/contracts.go`

- [ ] **Step 1: Add queue contract types**

Append these structs after `type Music struct` in `server/internal/contracts/contracts.go`:

```go
type MusicQueue struct {
	Slot         string        `json:"slot"`
	GeneratedAt string        `json:"generatedAt"`
	UpdatedAt   string        `json:"updatedAt"`
	CurrentIndex int          `json:"currentIndex"`
	Tracks       []StaticTrack `json:"tracks"`
	Reason       string        `json:"reason,omitempty"`
}

type MusicQueueResponse struct {
	Queue        MusicQueue  `json:"queue"`
	CurrentTrack StaticTrack `json:"currentTrack"`
}

type MusicQueueRequest struct {
	Queue MusicQueue `json:"queue"`
}

type MusicQueueTrackRequest struct {
	Track StaticTrack `json:"track"`
}
```

- [ ] **Step 2: Run contract compile check**

Run:

```bash
go test ./server/internal/contracts
```

Expected: PASS or `[no test files]`.

- [ ] **Step 3: Commit**

```bash
git add server/internal/contracts/contracts.go
git commit -m "feat: add music queue contracts"
```

---

### Task 2: Persist Queue State and Pure Queue Mutations

**Files:**
- Modify: `server/internal/state/store.go`
- Modify: `server/internal/state/store_test.go`

- [ ] **Step 1: Write failing state store tests**

Add these tests to `server/internal/state/store_test.go`:

```go
func TestStoreSavesAndLoadsMusicQueue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store := NewStore(path)
	queue := contracts.MusicQueue{
		Slot:         "afternoon",
		GeneratedAt: "2026-05-08T06:00:00Z",
		UpdatedAt:   "2026-05-08T06:00:00Z",
		CurrentIndex: 1,
		Tracks: []contracts.StaticTrack{
			{Title: "世界赠予我的", Artist: "王菲"},
			{Title: "一程山路", Artist: "毛不易"},
		},
		Reason: "soft reset",
	}

	if err := store.SaveMusicQueue(queue); err != nil {
		t.Fatalf("SaveMusicQueue: %v", err)
	}
	loaded, ok, err := store.MusicQueue()
	if err != nil {
		t.Fatalf("MusicQueue: %v", err)
	}
	if !ok {
		t.Fatal("expected saved queue")
	}
	if loaded.CurrentIndex != 1 || loaded.Tracks[1].Title != "一程山路" {
		t.Fatalf("loaded queue = %#v", loaded)
	}
}

func TestStoreAdvanceMusicQueueWraps(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store := NewStore(path)
	if err := store.SaveMusicQueue(contracts.MusicQueue{
		Slot:         "night",
		CurrentIndex: 1,
		Tracks: []contracts.StaticTrack{
			{Title: "Anchor", Artist: "Novo Amor"},
			{Title: "十年", Artist: "陈奕迅"},
		},
	}); err != nil {
		t.Fatalf("SaveMusicQueue: %v", err)
	}

	updated, err := store.AdvanceMusicQueue()
	if err != nil {
		t.Fatalf("AdvanceMusicQueue: %v", err)
	}
	if updated.CurrentIndex != 0 {
		t.Fatalf("CurrentIndex = %d", updated.CurrentIndex)
	}
}

func TestStoreInsertRequestedTrackKeepsQueueAtTen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store := NewStore(path)
	tracks := []contracts.StaticTrack{}
	for idx := 0; idx < 10; idx++ {
		tracks = append(tracks, contracts.StaticTrack{Title: string(rune('A' + idx)), Artist: "Artist"})
	}
	if err := store.SaveMusicQueue(contracts.MusicQueue{
		Slot:         "afternoon",
		CurrentIndex: 2,
		Tracks:       tracks,
	}); err != nil {
		t.Fatalf("SaveMusicQueue: %v", err)
	}

	updated, err := store.InsertMusicQueueTrack(contracts.StaticTrack{Title: "七里香", Artist: "周杰伦"})
	if err != nil {
		t.Fatalf("InsertMusicQueueTrack: %v", err)
	}
	if updated.CurrentIndex != 2 {
		t.Fatalf("CurrentIndex = %d", updated.CurrentIndex)
	}
	if len(updated.Tracks) != 10 {
		t.Fatalf("Tracks length = %d", len(updated.Tracks))
	}
	if updated.Tracks[2].Title != "七里香" || updated.Tracks[3].Title != "C" {
		t.Fatalf("Tracks around insert = %#v", updated.Tracks[2:4])
	}
}

func TestStoreInsertRequestedTrackMovesToExistingDuplicate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store := NewStore(path)
	if err := store.SaveMusicQueue(contracts.MusicQueue{
		Slot:         "night",
		CurrentIndex: 0,
		Tracks: []contracts.StaticTrack{
			{Title: "Anchor", Artist: "Novo Amor"},
			{Title: "七里香", Artist: "周杰伦"},
		},
	}); err != nil {
		t.Fatalf("SaveMusicQueue: %v", err)
	}

	updated, err := store.InsertMusicQueueTrack(contracts.StaticTrack{Title: "七里香", Artist: "周杰伦"})
	if err != nil {
		t.Fatalf("InsertMusicQueueTrack: %v", err)
	}
	if updated.CurrentIndex != 1 {
		t.Fatalf("CurrentIndex = %d", updated.CurrentIndex)
	}
	if len(updated.Tracks) != 2 {
		t.Fatalf("Tracks length = %d", len(updated.Tracks))
	}
}
```

Also add the contracts import:

```go
import (
	"path/filepath"
	"testing"

	"claudio-fm/server/internal/contracts"
)
```

- [ ] **Step 2: Run tests to verify failure**

Run:

```bash
go test ./server/internal/state -run 'MusicQueue|AdvanceMusicQueue|InsertRequested' -count=1
```

Expected: FAIL because `SaveMusicQueue`, `MusicQueue`, `AdvanceMusicQueue`, and `InsertMusicQueueTrack` are undefined.

- [ ] **Step 3: Implement queue persistence**

Update `Snapshot` in `server/internal/state/store.go`:

```go
type Snapshot struct {
	Messages   []string             `json:"messages"`
	Recent     []contracts.PlanItem `json:"recent"`
	MusicQueue contracts.MusicQueue `json:"musicQueue,omitempty"`
	UpdatedAt  string               `json:"updatedAt"`
}
```

Add these methods to `Store`:

```go
func (s *Store) MusicQueue() (contracts.MusicQueue, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	snapshot, err := s.loadUnlocked()
	if err != nil {
		return contracts.MusicQueue{}, false, err
	}
	if len(snapshot.MusicQueue.Tracks) == 0 {
		return contracts.MusicQueue{}, false, nil
	}
	return normalizeQueue(snapshot.MusicQueue), true, nil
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
		return contracts.MusicQueue{}, errors.New("music queue is empty")
	}
	queue.CurrentIndex = (queue.CurrentIndex + 1) % len(queue.Tracks)
	now := time.Now().UTC().Format(time.RFC3339)
	queue.UpdatedAt = now
	snapshot.MusicQueue = queue
	snapshot.UpdatedAt = now
	return queue, s.saveUnlocked(snapshot)
}

func (s *Store) InsertMusicQueueTrack(track contracts.StaticTrack) (contracts.MusicQueue, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	snapshot, err := s.loadUnlocked()
	if err != nil {
		return contracts.MusicQueue{}, err
	}
	queue := normalizeQueue(snapshot.MusicQueue)
	if strings.TrimSpace(track.Title) == "" {
		return contracts.MusicQueue{}, errors.New("track title is required")
	}
	for idx, existing := range queue.Tracks {
		if sameTrack(existing, track) {
			queue.CurrentIndex = idx
			now := time.Now().UTC().Format(time.RFC3339)
			queue.UpdatedAt = now
			snapshot.MusicQueue = queue
			snapshot.UpdatedAt = now
			return queue, s.saveUnlocked(snapshot)
		}
	}
	insertAt := queue.CurrentIndex
	if insertAt < 0 || insertAt > len(queue.Tracks) {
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
	return queue, s.saveUnlocked(snapshot)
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

func sameTrack(left contracts.StaticTrack, right contracts.StaticTrack) bool {
	return strings.EqualFold(strings.TrimSpace(left.Title), strings.TrimSpace(right.Title)) &&
		strings.EqualFold(strings.TrimSpace(left.Artist), strings.TrimSpace(right.Artist))
}
```

Add `strings` to the imports:

```go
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
```

- [ ] **Step 4: Run state tests**

Run:

```bash
go test ./server/internal/state -count=1
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add server/internal/state/store.go server/internal/state/store_test.go
git commit -m "feat: persist music queue state"
```

---

### Task 3: Add Brain Queue Recommendation Client

**Files:**
- Modify: `server/internal/brain/openai.go`
- Modify: `server/internal/brain/openai_test.go`

- [ ] **Step 1: Write failing Brain queue planner test**

Add this test to `server/internal/brain/openai_test.go`:

```go
func TestOpenAIPlannerPlansMusicQueueFromLocalCandidates(t *testing.T) {
	var captured struct {
		Model    string `json:"model"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
		ResponseFormat map[string]any `json:"response_format"`
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"message": {
					"role": "assistant",
					"content": "{\"reason\":\"soft reset\",\"tracks\":[{\"title\":\"一程山路\",\"artist\":\"毛不易\"},{\"title\":\"世界赠予我的\",\"artist\":\"王菲\"}]}"
				}
			}]
		}`))
	}))
	defer server.Close()

	client := NewOpenAIPlanner(OpenAIConfig{
		APIKey:  "test-key",
		BaseURL: server.URL + "/v1",
		Model:   "gpt-5.5",
		Client:  server.Client(),
	})

	queue, err := client.PlanMusicQueue(context.Background(), contracts.Profile{
		Summary:   "Quiet electronic.",
		Routines:  "Afternoon reset should clear mental noise.",
		MoodRules: "Focus means lyric-light songs.",
		Playlists: []contracts.Playlist{{
			Name: "喜欢",
			Tracks: []contracts.StaticTrack{
				{Title: "一程山路", Artist: "毛不易"},
				{Title: "世界赠予我的", Artist: "王菲"},
			},
		}},
	}, contracts.MemoryContext{}, "afternoon", 10, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("PlanMusicQueue returned error: %v", err)
	}

	if captured.Model != "gpt-5.5" {
		t.Fatalf("Model = %q", captured.Model)
	}
	if !strings.Contains(captured.Messages[0].Content, "local playlist candidates") {
		t.Fatalf("System prompt = %q", captured.Messages[0].Content)
	}
	if !strings.Contains(captured.Messages[1].Content, `"slot": "afternoon"`) {
		t.Fatalf("User prompt = %q", captured.Messages[1].Content)
	}
	if !strings.Contains(captured.Messages[1].Content, "一程山路 - 毛不易") {
		t.Fatalf("User prompt missing candidates: %q", captured.Messages[1].Content)
	}
	if captured.ResponseFormat["type"] != "json_schema" {
		t.Fatalf("ResponseFormat = %#v", captured.ResponseFormat)
	}
	if queue.Reason != "soft reset" {
		t.Fatalf("Reason = %q", queue.Reason)
	}
	if len(queue.Tracks) != 2 || queue.Tracks[0].Title != "一程山路" {
		t.Fatalf("Tracks = %#v", queue.Tracks)
	}
}
```

- [ ] **Step 2: Run test to verify failure**

Run:

```bash
go test ./server/internal/brain -run TestOpenAIPlannerPlansMusicQueueFromLocalCandidates -count=1
```

Expected: FAIL because `PlanMusicQueue` is undefined.

- [ ] **Step 3: Implement queue planner interface and method**

Add this interface near `ChatPlanner`:

```go
type QueuePlanner interface {
	PlanMusicQueue(ctx context.Context, profile contracts.Profile, memory contracts.MemoryContext, slot string, count int, now time.Time) (contracts.MusicQueue, error)
}
```

Add this method to `OpenAIPlanner`:

```go
func (p *OpenAIPlanner) PlanMusicQueue(ctx context.Context, profile contracts.Profile, memory contracts.MemoryContext, slot string, count int, now time.Time) (contracts.MusicQueue, error) {
	if strings.TrimSpace(p.apiKey) == "" {
		return contracts.MusicQueue{}, errors.New("brain api key is empty")
	}
	if count <= 0 {
		count = 10
	}
	payload := chatRequest{
		Model:       p.model,
		MaxTokens:   1200,
		Temperature: 0.55,
		ResponseFormat: map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{
				"name":   "brain_music_queue",
				"strict": true,
				"schema": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []string{"reason", "tracks"},
					"properties": map[string]any{
						"reason": map[string]any{"type": "string"},
						"tracks": map[string]any{
							"type": "array",
							"items": map[string]any{
								"type":                 "object",
								"additionalProperties": false,
								"required":             []string{"title", "artist"},
								"properties": map[string]any{
									"title":  map[string]any{"type": "string"},
									"artist": map[string]any{"type": "string"},
								},
							},
						},
					},
				},
			},
		},
		Messages: []chatMessage{
			{Role: "system", Content: musicQueueSystemPrompt()},
			{Role: "user", Content: musicQueueUserPrompt(profile, memory, slot, count, now)},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return contracts.MusicQueue{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return contracts.MusicQueue{}, err
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		return contracts.MusicQueue{}, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return contracts.MusicQueue{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return contracts.MusicQueue{}, fmt.Errorf("brain request failed: %s: %s", resp.Status, strings.TrimSpace(string(respBody)))
	}
	var chat chatResponse
	if err := json.Unmarshal(respBody, &chat); err != nil {
		return contracts.MusicQueue{}, err
	}
	if len(chat.Choices) == 0 {
		return contracts.MusicQueue{}, errors.New("brain response has no choices")
	}
	return parseMusicQueue(chat.Choices[0].Message.Content, slot)
}
```

Add helpers near the prompt helpers:

```go
func parseMusicQueue(content string, slot string) (contracts.MusicQueue, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)
	var raw struct {
		Reason string                  `json:"reason"`
		Tracks []contracts.StaticTrack `json:"tracks"`
	}
	if err := json.Unmarshal([]byte(content), &raw); err != nil {
		return contracts.MusicQueue{}, err
	}
	if len(raw.Tracks) == 0 {
		return contracts.MusicQueue{}, errors.New("brain music queue has no tracks")
	}
	return contracts.MusicQueue{Slot: slot, Tracks: raw.Tracks, Reason: raw.Reason}, nil
}

func musicQueueSystemPrompt() string {
	return strings.Join([]string{
		"You are Brain, Claudio FM's private DJ.",
		"Recommend a fixed-slot music queue only from the provided local playlist candidates.",
		"Return only JSON matching the schema. No markdown.",
		"Never invent tracks, artists, or external recommendations.",
	}, "\n")
}

func musicQueueUserPrompt(profile contracts.Profile, memory contracts.MemoryContext, slot string, count int, now time.Time) string {
	data := map[string]any{
		"now":             now.Format(time.RFC3339),
		"slot":            slot,
		"desiredCount":    count,
		"profileSummary":  profile.Summary,
		"routines":        profile.Routines,
		"moodRules":       profile.MoodRules,
		"recent24h":       memory.Today,
		"preferences":     memory.Preferences,
		"candidateTracks": formatPlaylists(profile.Playlists),
		"selectionRules": []string{
			"choose only exact title and artist pairs from candidateTracks",
			"shape the queue for the slot and current routines",
			"return a stable order suitable for looping playback",
		},
	}
	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return slot
	}
	return string(encoded)
}
```

- [ ] **Step 4: Run brain tests**

Run:

```bash
go test ./server/internal/brain -count=1
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add server/internal/brain/openai.go server/internal/brain/openai_test.go
git commit -m "feat: ask brain for music queues"
```

---

### Task 4: Build Planner Queue Recommendation with Sanitization and Fallback

**Files:**
- Modify: `server/internal/planner/planner.go`
- Modify: `server/internal/planner/planner_test.go`

- [ ] **Step 1: Write failing planner queue tests**

Add these tests to `server/internal/planner/planner_test.go`:

```go
func TestMusicSlotForTime(t *testing.T) {
	cases := []struct {
		hour int
		want string
	}{
		{6, "default"},
		{7, "morning"},
		{14, "afternoon"},
		{21, "night"},
	}
	for _, tc := range cases {
		got := MusicSlotForTime(time.Date(2026, 5, 8, tc.hour, 0, 0, 0, time.UTC))
		if got != tc.want {
			t.Fatalf("hour %d slot = %q", tc.hour, got)
		}
	}
}

func TestServiceBuildMusicQueueUsesBrainAndSanitizesCandidates(t *testing.T) {
	profile := contracts.Profile{
		Playlists: []contracts.Playlist{{
			Name: "喜欢",
			Tracks: []contracts.StaticTrack{
				{Title: "一程山路", Artist: "毛不易"},
				{Title: "世界赠予我的", Artist: "王菲"},
				{Title: "Anchor", Artist: "Novo Amor"},
			},
		}},
	}
	service := NewServiceWithOptions(ServiceOptions{
		Brain: fakeBrain{
			queue: contracts.MusicQueue{
				Reason: "soft reset",
				Tracks: []contracts.StaticTrack{
					{Title: "不存在", Artist: "Nobody"},
					{Title: "一程山路", Artist: "毛不易"},
					{Title: "世界赠予我的", Artist: "王菲"},
				},
			},
		},
	})

	queue := service.BuildMusicQueue(context.Background(), profile, contracts.MemoryContext{}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC), 3)

	if queue.Slot != "afternoon" {
		t.Fatalf("Slot = %q", queue.Slot)
	}
	if queue.Reason != "soft reset" {
		t.Fatalf("Reason = %q", queue.Reason)
	}
	if len(queue.Tracks) != 3 {
		t.Fatalf("Tracks = %#v", queue.Tracks)
	}
	if queue.Tracks[0].Title != "一程山路" || queue.Tracks[2].Title != "Anchor" {
		t.Fatalf("Tracks = %#v", queue.Tracks)
	}
}

func TestServiceBuildMusicQueueFallsBackWhenBrainFails(t *testing.T) {
	profile := contracts.Profile{
		Playlists: []contracts.Playlist{{
			Name: "喜欢",
			Tracks: []contracts.StaticTrack{
				{Title: "A", Artist: "One"},
				{Title: "B", Artist: "Two"},
			},
		}},
	}
	service := NewServiceWithOptions(ServiceOptions{
		Brain: fakeBrain{queueErr: context.DeadlineExceeded},
	})

	queue := service.BuildMusicQueue(context.Background(), profile, contracts.MemoryContext{}, time.Date(2026, 5, 8, 21, 0, 0, 0, time.UTC), 4)

	if queue.Slot != "night" {
		t.Fatalf("Slot = %q", queue.Slot)
	}
	if len(queue.Tracks) != 4 {
		t.Fatalf("Tracks = %#v", queue.Tracks)
	}
	if queue.Tracks[0].Title != "A" || queue.Tracks[2].Title != "A" {
		t.Fatalf("Fallback tracks = %#v", queue.Tracks)
	}
	if !strings.Contains(queue.Reason, "fallback") {
		t.Fatalf("Reason = %q", queue.Reason)
	}
}
```

Extend `fakeBrain`:

```go
	queue    contracts.MusicQueue
	queueErr error
```

Add method:

```go
func (f fakeBrain) PlanMusicQueue(context.Context, contracts.Profile, contracts.MemoryContext, string, int, time.Time) (contracts.MusicQueue, error) {
	return f.queue, f.queueErr
}
```

- [ ] **Step 2: Run test to verify failure**

Run:

```bash
go test ./server/internal/planner -run 'MusicQueue|MusicSlot' -count=1
```

Expected: FAIL because `MusicSlotForTime` and `BuildMusicQueue` are undefined.

- [ ] **Step 3: Implement planner queue logic**

Add methods and helpers:

```go
func (s Service) BuildMusicQueue(ctx context.Context, profile contracts.Profile, memory contracts.MemoryContext, now time.Time, count int) contracts.MusicQueue {
	slot := MusicSlotForTime(now)
	if count <= 0 {
		count = 10
	}
	candidates := queueCandidates(profile.Playlists)
	if queuePlanner, ok := s.brain.(brain.QueuePlanner); ok {
		if planned, err := queuePlanner.PlanMusicQueue(ctx, profile, memory, slot, count, now); err == nil {
			queue := sanitizeMusicQueue(planned, candidates, slot, count)
			if len(queue.Tracks) > 0 {
				return queue
			}
		}
	}
	return fallbackMusicQueue(candidates, slot, count)
}

func MusicSlotForTime(now time.Time) string {
	hour := now.Hour()
	switch {
	case hour >= 7 && hour < 12:
		return "morning"
	case hour >= 12 && hour < 18:
		return "afternoon"
	case hour >= 18 && hour < 24:
		return "night"
	default:
		return "default"
	}
}

func queueCandidates(playlists []contracts.Playlist) []contracts.StaticTrack {
	candidates := []contracts.StaticTrack{}
	seen := map[string]bool{}
	for _, playlist := range playlists {
		for _, track := range playlist.Tracks {
			if strings.TrimSpace(track.Title) == "" {
				continue
			}
			key := trackKey(track)
			if seen[key] {
				continue
			}
			seen[key] = true
			candidates = append(candidates, track)
		}
	}
	return candidates
}

func sanitizeMusicQueue(queue contracts.MusicQueue, candidates []contracts.StaticTrack, slot string, count int) contracts.MusicQueue {
	byKey := map[string]contracts.StaticTrack{}
	for _, candidate := range candidates {
		byKey[trackKey(candidate)] = candidate
	}
	tracks := []contracts.StaticTrack{}
	seen := map[string]bool{}
	for _, track := range queue.Tracks {
		key := trackKey(track)
		candidate, ok := byKey[key]
		if !ok || seen[key] {
			continue
		}
		seen[key] = true
		tracks = append(tracks, candidate)
		if len(tracks) == count {
			break
		}
	}
	for len(tracks) < count && len(candidates) > 0 {
		tracks = append(tracks, candidates[len(tracks)%len(candidates)])
	}
	if len(tracks) > count {
		tracks = tracks[:count]
	}
	queue.Slot = slot
	queue.CurrentIndex = 0
	queue.Tracks = tracks
	if queue.Reason == "" {
		queue.Reason = "Brain-curated " + slot + " queue."
	}
	return queue
}

func fallbackMusicQueue(candidates []contracts.StaticTrack, slot string, count int) contracts.MusicQueue {
	tracks := []contracts.StaticTrack{}
	for len(tracks) < count && len(candidates) > 0 {
		tracks = append(tracks, candidates[len(tracks)%len(candidates)])
	}
	return contracts.MusicQueue{
		Slot:         slot,
		CurrentIndex: 0,
		Tracks:       tracks,
		Reason:       "fallback local " + slot + " queue",
	}
}

func trackKey(track contracts.StaticTrack) string {
	return strings.ToLower(strings.TrimSpace(track.Title)) + "\x00" + strings.ToLower(strings.TrimSpace(track.Artist))
}
```

- [ ] **Step 4: Run planner tests**

Run:

```bash
go test ./server/internal/planner -count=1
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add server/internal/planner/planner.go server/internal/planner/planner_test.go
git commit -m "feat: build brain music queues"
```

---

### Task 5: Add Planner HTTP Endpoint for Queue Recommendation

**Files:**
- Modify: `server/cmd/planner-service/main.go`

- [ ] **Step 1: Add endpoint**

Add this handler in `server/cmd/planner-service/main.go` after `/chat`:

```go
	mux.HandleFunc("/music/queue/recommend", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Profile contracts.Profile       `json:"profile"`
			Memory  contracts.MemoryContext `json:"memory"`
			Count   int                     `json:"count"`
		}
		if err := httpx.ReadJSON(r, &req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, plannerService.BuildMusicQueue(r.Context(), req.Profile, req.Memory, time.Now(), req.Count))
	})
```

- [ ] **Step 2: Run planner service compile check**

Run:

```bash
go test ./server/cmd/planner-service
```

Expected: PASS or `[no test files]`.

- [ ] **Step 3: Commit**

```bash
git add server/cmd/planner-service/main.go
git commit -m "feat: expose planner music queue recommendation"
```

---

### Task 6: Add State Service Queue Endpoints

**Files:**
- Modify: `server/cmd/state-service/main.go`
- Test indirectly through `server/internal/state` from Task 2.

- [ ] **Step 1: Add state service handlers**

Add these handlers before `/memory/context` in `server/cmd/state-service/main.go`:

```go
	mux.HandleFunc("/music/queue", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			queue, ok, err := store.MusicQueue()
			if err != nil {
				httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			if !ok {
				httpx.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "music queue not found"})
				return
			}
			httpx.WriteJSON(w, http.StatusOK, queue)
		case http.MethodPost:
			var req contracts.MusicQueueRequest
			if err := httpx.ReadJSON(r, &req); err != nil {
				httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if err := store.SaveMusicQueue(req.Queue); err != nil {
				httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			httpx.WriteJSON(w, http.StatusOK, req.Queue)
		default:
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	})
	mux.HandleFunc("/music/queue/next", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		queue, err := store.AdvanceMusicQueue()
		if err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, queue)
	})
	mux.HandleFunc("/music/queue/request", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var req contracts.MusicQueueTrackRequest
		if err := httpx.ReadJSON(r, &req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		queue, err := store.InsertMusicQueueTrack(req.Track)
		if err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, queue)
	})
```

- [ ] **Step 2: Run state service compile check**

Run:

```bash
go test ./server/cmd/state-service ./server/internal/state -count=1
```

Expected: PASS.

- [ ] **Step 3: Commit**

```bash
git add server/cmd/state-service/main.go
git commit -m "feat: expose persisted music queue state"
```

---

### Task 7: Add Gateway Queue Endpoints

**Files:**
- Modify: `server/cmd/gateway-service/main.go`
- Modify: `server/cmd/gateway-service/main_test.go`

- [ ] **Step 1: Write failing helper tests**

Add these tests to `server/cmd/gateway-service/main_test.go`:

```go
func TestCurrentTrackFromQueueClampsIndex(t *testing.T) {
	queue := contracts.MusicQueue{
		CurrentIndex: 99,
		Tracks: []contracts.StaticTrack{
			{Title: "A", Artist: "One"},
			{Title: "B", Artist: "Two"},
		},
	}

	track := currentQueueTrack(queue)

	if track.Title != "A" {
		t.Fatalf("track = %#v", track)
	}
}

func TestRewriteQueueCurrentPreviewUsesGatewayStream(t *testing.T) {
	response := contracts.MusicQueueResponse{
		Queue: contracts.MusicQueue{
			CurrentIndex: 0,
			Tracks: []contracts.StaticTrack{{
				Title:      "Anchor",
				Artist:     "Novo Amor",
				SongMid:    "001h8nyY1MeB2V",
				MediaMid:   "003jX2YZ0Hjk11",
				PreviewURL: "https://ws.stream.qqmusic.qq.com/C400003jX2YZ0Hjk11.m4a?vkey=test",
			}},
		},
	}
	req := httptest.NewRequest(http.MethodGet, "http://gateway.test/api/music/queue", nil)

	rewriteQueuePreview(req, &response)

	if !strings.HasPrefix(response.CurrentTrack.PreviewURL, "http://gateway.test/api/music/stream?") {
		t.Fatalf("CurrentTrack PreviewURL = %q", response.CurrentTrack.PreviewURL)
	}
	if response.Queue.Tracks[0].PreviewURL != response.CurrentTrack.PreviewURL {
		t.Fatalf("queue track preview was not rewritten: %#v", response.Queue.Tracks[0])
	}
}
```

- [ ] **Step 2: Run test to verify failure**

Run:

```bash
go test ./server/cmd/gateway-service -run 'Queue|CurrentTrack' -count=1
```

Expected: FAIL because helpers are undefined.

- [ ] **Step 3: Implement gateway helpers**

Add helper functions near `rewriteEpisodeMusicPreview`:

```go
func currentQueueTrack(queue contracts.MusicQueue) contracts.StaticTrack {
	if len(queue.Tracks) == 0 {
		return contracts.StaticTrack{}
	}
	idx := queue.CurrentIndex
	if idx < 0 || idx >= len(queue.Tracks) {
		idx = 0
	}
	return queue.Tracks[idx]
}

func queueResponse(queue contracts.MusicQueue) contracts.MusicQueueResponse {
	return contracts.MusicQueueResponse{Queue: queue, CurrentTrack: currentQueueTrack(queue)}
}

func rewriteQueuePreview(r *http.Request, response *contracts.MusicQueueResponse) {
	if response == nil {
		return
	}
	track := response.CurrentTrack
	if track.SongMid != "" {
		values := url.Values{"songmid": {track.SongMid}}
		if track.MediaMid != "" {
			values.Set("mediaMid", track.MediaMid)
		}
		track.PreviewURL = publicBaseURL(r) + "/api/music/stream?" + values.Encode()
		response.CurrentTrack = track
		if response.Queue.CurrentIndex >= 0 && response.Queue.CurrentIndex < len(response.Queue.Tracks) {
			response.Queue.Tracks[response.Queue.CurrentIndex] = track
		}
	}
}
```

- [ ] **Step 4: Add public gateway handlers**

Add these handlers after `/api/music/stream`:

```go
	mux.HandleFunc("/api/music/queue", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		location, err := time.LoadLocation(getenv("APP_TIMEZONE", "Asia/Shanghai"))
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		now := time.Now().In(location)
		currentSlot := plannerSlot(now)
		var queue contracts.MusicQueue
		stateErr := stateClient.get("/music/queue", &queue)
		if stateErr != nil || queue.Slot != currentSlot || len(queue.Tracks) == 0 {
			profile, err := profileClient.profile()
			if err != nil {
				httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
				return
			}
			var memory contracts.MemoryContext
			_ = stateClient.get("/memory/context?days=7", &memory)
			if err := plannerClient.post("/music/queue/recommend", map[string]any{"profile": profile, "memory": memory, "count": 10}, &queue); err != nil {
				httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
				return
			}
			queue.Slot = currentSlot
			if err := stateClient.post("/music/queue", contracts.MusicQueueRequest{Queue: queue}, &queue); err != nil {
				httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
				return
			}
		}
		response := queueResponse(queue)
		rewriteQueuePreview(r, &response)
		httpx.WriteJSON(w, http.StatusOK, response)
	})
	mux.HandleFunc("/api/music/queue/next", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var queue contracts.MusicQueue
		if err := stateClient.post("/music/queue/next", map[string]string{}, &queue); err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		response := queueResponse(queue)
		rewriteQueuePreview(r, &response)
		httpx.WriteJSON(w, http.StatusOK, response)
	})
	mux.HandleFunc("/api/music/queue/request", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var req contracts.MusicQueueTrackRequest
		if err := httpx.ReadJSON(r, &req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		var queue contracts.MusicQueue
		if err := stateClient.post("/music/queue/request", req, &queue); err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		response := queueResponse(queue)
		rewriteQueuePreview(r, &response)
		httpx.WriteJSON(w, http.StatusOK, response)
	})
```

Add this helper near `conversationMessage`:

```go
func plannerSlot(now time.Time) string {
	hour := now.Hour()
	switch {
	case hour >= 7 && hour < 12:
		return "morning"
	case hour >= 12 && hour < 18:
		return "afternoon"
	case hour >= 18 && hour < 24:
		return "night"
	default:
		return "default"
	}
}
```

- [ ] **Step 5: Run gateway tests**

Run:

```bash
go test ./server/cmd/gateway-service -count=1
```

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add server/cmd/gateway-service/main.go server/cmd/gateway-service/main_test.go
git commit -m "feat: expose music queue gateway endpoints"
```

---

### Task 8: Add Frontend Music Queue Service

**Files:**
- Create: `frontend/src/services/musicQueue.js`
- Create: `frontend/tests/musicQueue.test.js`

- [ ] **Step 1: Write failing frontend service tests**

Create `frontend/tests/musicQueue.test.js`:

```js
import test from 'node:test';
import assert from 'node:assert/strict';
import {
  loadMusicQueue,
  nextMusicQueueTrack,
  persistRequestedTrack,
  normalizeMusicQueueResponse,
} from '../src/services/musicQueue.js';

test('normalizeMusicQueueResponse returns queue and current track', () => {
  const result = normalizeMusicQueueResponse({
    queue: {
      slot: 'afternoon',
      currentIndex: 1,
      tracks: [
        { title: 'A', artist: 'One' },
        { title: 'B', artist: 'Two' },
      ],
    },
  });

  assert.equal(result.currentTrack.title, 'B');
  assert.equal(result.queue.tracks.length, 2);
});

test('loadMusicQueue fetches gateway queue', async () => {
  const urls = [];
  const result = await loadMusicQueue({
    gatewayUrl: 'http://gateway.test',
    fetchImpl: async (url) => {
      urls.push(url);
      return {
        ok: true,
        json: async () => ({
          queue: { slot: 'night', currentIndex: 0, tracks: [{ title: 'Anchor', artist: 'Novo Amor' }] },
          currentTrack: { title: 'Anchor', artist: 'Novo Amor' },
        }),
      };
    },
  });

  assert.deepEqual(urls, ['http://gateway.test/api/music/queue']);
  assert.equal(result.currentTrack.title, 'Anchor');
});

test('nextMusicQueueTrack posts to next endpoint', async () => {
  const calls = [];
  const result = await nextMusicQueueTrack({
    gatewayUrl: 'http://gateway.test',
    fetchImpl: async (url, options) => {
      calls.push([url, options.method]);
      return {
        ok: true,
        json: async () => ({
          queue: { slot: 'night', currentIndex: 0, tracks: [{ title: '十年', artist: '陈奕迅' }] },
        }),
      };
    },
  });

  assert.deepEqual(calls, [['http://gateway.test/api/music/queue/next', 'POST']]);
  assert.equal(result.currentTrack.title, '十年');
});

test('persistRequestedTrack posts resolved track to request endpoint', async () => {
  const bodies = [];
  const result = await persistRequestedTrack({
    track: { title: '七里香', artist: '周杰伦', previewUrl: 'https://stream.example/q.m4a' },
    gatewayUrl: 'http://gateway.test',
    fetchImpl: async (url, options) => {
      bodies.push(JSON.parse(options.body));
      return {
        ok: true,
        json: async () => ({
          queue: { slot: 'afternoon', currentIndex: 0, tracks: [{ title: '七里香', artist: '周杰伦' }] },
        }),
      };
    },
  });

  assert.equal(bodies[0].track.title, '七里香');
  assert.equal(result.currentTrack.title, '七里香');
});
```

- [ ] **Step 2: Run test to verify failure**

Run:

```bash
cd frontend && npm test -- tests/musicQueue.test.js
```

Expected: FAIL because `src/services/musicQueue.js` does not exist.

- [ ] **Step 3: Implement service**

Create `frontend/src/services/musicQueue.js`:

```js
const DEFAULT_GATEWAY = 'http://localhost:8080';

function normalizeTrack(track = {}) {
  return {
    ...track,
    title: track.title || 'Untitled signal',
    artist: track.artist || 'Unknown artist',
    previewUrl: track.previewUrl || '',
    sourceUrl: track.sourceUrl || '',
  };
}

export function normalizeMusicQueueResponse(value = {}) {
  const queue = value.queue || {};
  const tracks = Array.isArray(queue.tracks) ? queue.tracks.map(normalizeTrack) : [];
  const currentIndex = Number.isInteger(queue.currentIndex) && queue.currentIndex >= 0 && queue.currentIndex < tracks.length
    ? queue.currentIndex
    : 0;
  const currentTrack = normalizeTrack(value.currentTrack || tracks[currentIndex] || {});
  return {
    queue: {
      ...queue,
      currentIndex,
      tracks,
    },
    currentTrack,
  };
}

async function readQueueResponse(response) {
  if (!response.ok) return null;
  return normalizeMusicQueueResponse(await response.json());
}

export async function loadMusicQueue({
  gatewayUrl = DEFAULT_GATEWAY,
  fetchImpl = globalThis.fetch,
} = {}) {
  if (typeof fetchImpl !== 'function') return null;
  try {
    return await readQueueResponse(await fetchImpl(`${gatewayUrl}/api/music/queue`, {
      headers: { Accept: 'application/json' },
    }));
  } catch {
    return null;
  }
}

export async function nextMusicQueueTrack({
  gatewayUrl = DEFAULT_GATEWAY,
  fetchImpl = globalThis.fetch,
} = {}) {
  if (typeof fetchImpl !== 'function') return null;
  try {
    return await readQueueResponse(await fetchImpl(`${gatewayUrl}/api/music/queue/next`, {
      method: 'POST',
      headers: { Accept: 'application/json' },
    }));
  } catch {
    return null;
  }
}

export async function persistRequestedTrack({
  track,
  gatewayUrl = DEFAULT_GATEWAY,
  fetchImpl = globalThis.fetch,
} = {}) {
  if (typeof fetchImpl !== 'function' || !track?.title) return null;
  try {
    return await readQueueResponse(await fetchImpl(`${gatewayUrl}/api/music/queue/request`, {
      method: 'POST',
      headers: {
        Accept: 'application/json',
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ track }),
    }));
  } catch {
    return null;
  }
}
```

- [ ] **Step 4: Run music queue service tests**

Run:

```bash
cd frontend && npm test -- tests/musicQueue.test.js
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/services/musicQueue.js frontend/tests/musicQueue.test.js
git commit -m "feat: add frontend music queue service"
```

---

### Task 9: Render Queue in Music List

**Files:**
- Modify: `frontend/src/components/musicList.js`
- Modify: `frontend/tests/musicList.test.js`

- [ ] **Step 1: Write failing queue render test**

Add this test to `frontend/tests/musicList.test.js`:

```js
test('createMusicList renders queue when provided', () => {
  const container = document.createElement('div');

  createMusicList({
    container,
    queue: {
      slot: 'afternoon',
      tracks: [
        { title: 'A', artist: 'One' },
        { title: 'B', artist: 'Two' },
      ],
    },
    currentTrack: { title: 'A', artist: 'One' },
  });

  assert.equal(container.querySelector('.music-list-title').textContent, 'Afternoon queue');
  assert.equal(container.querySelector('.music-list-count').textContent, '2 tracks');
  assert.deepEqual(
    container.querySelectorAll('.music-track-title').map((node) => node.textContent),
    ['A', 'B'],
  );
});
```

- [ ] **Step 2: Run test to verify failure**

Run:

```bash
cd frontend && npm test -- tests/musicList.test.js
```

Expected: FAIL because `createMusicList` ignores `queue`.

- [ ] **Step 3: Update music list component**

Change `createMusicList` signature and playlist selection:

```js
function queueTitle(slot = '', t = createTranslator('en')) {
  const labels = {
    morning: 'Morning queue',
    afternoon: 'Afternoon queue',
    night: 'Night queue',
    default: t('currentSignal'),
  };
  return labels[slot] || t('currentSignal');
}

function selectPlaylist(playlists = [], currentTrack = {}, t = createTranslator('en'), queue = null) {
  if (queue && Array.isArray(queue.tracks) && queue.tracks.length) {
    return {
      name: queueTitle(queue.slot, t),
      tracks: queue.tracks,
    };
  }
  const usable = playlists.find((playlist) => Array.isArray(playlist.tracks) && playlist.tracks.length > 0);
  if (usable) return usable;

  return {
    name: t('currentSignal'),
    tracks: currentTrack?.title ? [currentTrack] : [],
  };
}

export function createMusicList({ container, playlists = [], queue = null, currentTrack = {}, language = 'en' }) {
  if (!container) return;

  const t = createTranslator(language);
  const playlist = selectPlaylist(playlists, currentTrack, t, queue);
```

- [ ] **Step 4: Run music list tests**

Run:

```bash
cd frontend && npm test -- tests/musicList.test.js
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/components/musicList.js frontend/tests/musicList.test.js
git commit -m "feat: render music queue list"
```

---

### Task 10: Persist Requested Songs from Brain Actions

**Files:**
- Modify: `frontend/src/services/brainActions.js`
- Modify: `frontend/tests/brainActions.test.js`

- [ ] **Step 1: Write failing requested-song persistence test**

Add this test to `frontend/tests/brainActions.test.js`:

```js
test('recommend_song with requested query persists the requested track in queue', async () => {
  const calls = [];
  const executor = createBrainActionExecutor({
    player: {
      loadTrack: async (track, options) => calls.push(['loadTrack', track.title, options]),
    },
    setContentMode: (mode) => calls.push(['mode', mode]),
    appendBrainMessage: (message) => calls.push(['message', message.kind, message.text]),
    resolveRequestedTrack: async () => ({
      title: '七里香',
      artist: '周杰伦',
      previewUrl: 'https://stream.example/q.m4a',
    }),
    persistRequestedTrack: async (track) => {
      calls.push(['persist', track.title]);
      return { currentTrack: { ...track, previewUrl: 'https://gateway.example/q.m4a' } };
    },
    onTrackChange: (track) => calls.push(['trackChange', track.previewUrl]),
  });

  await executor([{ type: 'recommend_song', params: { query: '七里香 周杰伦' } }]);

  assert.deepEqual(calls, [
    ['mode', 'music'],
    ['persist', '七里香'],
    ['loadTrack', '七里香', { autoplay: true }],
    ['trackChange', 'https://gateway.example/q.m4a'],
    ['message', 'song', '找到 七里香 - 周杰伦 了，开始放。'],
  ]);
});
```

- [ ] **Step 2: Run test to verify failure**

Run:

```bash
cd frontend && npm test -- tests/brainActions.test.js
```

Expected: FAIL because `persistRequestedTrack` is not accepted or called.

- [ ] **Step 3: Update action executor**

In `createBrainActionExecutor` parameters, add:

```js
  persistRequestedTrack = async (track) => ({ currentTrack: track }),
```

In the requested track branch, replace:

```js
          if (requestedTrack?.previewUrl && typeof player?.loadTrack === 'function') {
            await player.loadTrack(requestedTrack, { autoplay: true });
            onTrackChange(requestedTrack);
```

with:

```js
          if (requestedTrack?.previewUrl && typeof player?.loadTrack === 'function') {
            const persisted = await persistRequestedTrack(requestedTrack);
            const playableTrack = persisted?.currentTrack || requestedTrack;
            await player.loadTrack(playableTrack, { autoplay: true });
            onTrackChange(playableTrack, persisted?.queue);
```

- [ ] **Step 4: Run brain action tests**

Run:

```bash
cd frontend && npm test -- tests/brainActions.test.js
```

Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add frontend/src/services/brainActions.js frontend/tests/brainActions.test.js
git commit -m "feat: persist requested songs in queue"
```

---

### Task 11: Wire Frontend Queue Playback

**Files:**
- Modify: `frontend/src/main.js`

- [ ] **Step 1: Update imports and state**

Add import:

```js
import { loadMusicQueue, nextMusicQueueTrack, persistRequestedTrack } from './services/musicQueue.js';
```

Add state near `let playlists = [];`:

```js
let musicQueue = null;
let advancingQueue = false;
```

- [ ] **Step 2: Update music list rendering**

Change `renderMusicList`:

```js
function renderMusicList() {
  createMusicList({
    container: musicList,
    playlists,
    queue: musicQueue,
    currentTrack: track || episode.music?.static,
    language,
  });
}
```

- [ ] **Step 3: Let track changes update queue**

Change `applyTrackChange` signature:

```js
async function applyTrackChange(nextTrack, nextQueue = null) {
  if (nextQueue) musicQueue = nextQueue;
```

Keep the existing body after that line.

- [ ] **Step 4: Load queue before initial render**

Replace:

```js
track = episode.music?.static || null;
playlists = profilePlaylists.length ? profilePlaylists : episode.music?.playlists || [];

renderMusicList();
applyLanguage(language);
```

with:

```js
track = episode.music?.static || null;
playlists = profilePlaylists.length ? profilePlaylists : episode.music?.playlists || [];
const initialQueue = await loadMusicQueue();
if (initialQueue?.queue?.tracks?.length) {
  musicQueue = initialQueue.queue;
  track = initialQueue.currentTrack || musicQueue.tracks[musicQueue.currentIndex] || track;
  trackTitle.textContent = track.title || t('unknown');
  trackArtist.textContent = track.artist || t('unknown');
}

renderMusicList();
applyLanguage(language);
```

- [ ] **Step 5: Pass queue persistence into Brain actions**

In `createBrainActionExecutor`, add:

```js
  persistRequestedTrack,
```

Change `onTrackChange` to:

```js
  onTrackChange: (nextTrack, nextQueue = null) => {
    applyTrackChange(nextTrack, nextQueue);
  },
```

- [ ] **Step 6: Advance queue on player ended**

Replace the `player:ended` listener with:

```js
player.events.addEventListener('player:ended', async () => {
  if (advancingQueue) return;
  advancingQueue = true;
  const next = await nextMusicQueueTrack();
  if (next?.currentTrack?.title) {
    musicQueue = next.queue;
    await player.loadTrack(next.currentTrack, { autoplay: true });
    await applyTrackChange(next.currentTrack, next.queue);
    advancingQueue = false;
    return;
  }
  advancingQueue = false;
  setPlaying(false);
  setStatus('offline');
  window.setTimeout(() => {
    setStatus('offline');
    setEnded(true);
  }, 1300);
});
```

- [ ] **Step 7: Avoid legacy episode resolution overriding queue current track**

Wrap the existing `resolveTrack(episode.music).then(...)` block:

```js
if (!musicQueue?.tracks?.length) {
  resolveTrack(episode.music).then(async (resolvedTrack) => {
    if (!resolvedTrack) return;
    await player.loadTrack(resolvedTrack, { autoplay: false });
    await applyTrackChange(resolvedTrack);
  }).catch(() => {});
}
```

- [ ] **Step 8: Run frontend tests**

Run:

```bash
cd frontend && npm test
```

Expected: PASS.

- [ ] **Step 9: Commit**

```bash
git add frontend/src/main.js
git commit -m "feat: drive player from persisted music queue"
```

---

### Task 12: Final Verification

**Files:**
- Verify all touched files.

- [ ] **Step 1: Run Go tests**

Run:

```bash
go test ./server/...
```

Expected: PASS for all packages.

- [ ] **Step 2: Run frontend tests**

Run:

```bash
cd frontend && npm test
```

Expected: PASS for all frontend tests.

- [ ] **Step 3: Start local services**

Run:

```bash
./scripts/start.sh
```

Expected: gateway, planner, state, and profile services start without fatal errors.

- [ ] **Step 4: Smoke test queue endpoint**

Run:

```bash
curl -s http://localhost:8080/api/music/queue
```

Expected: JSON containing `queue`, `currentTrack`, and up to ten tracks.

- [ ] **Step 5: Smoke test next endpoint**

Run:

```bash
curl -s -X POST http://localhost:8080/api/music/queue/next
```

Expected: JSON containing `queue.currentIndex` advanced by one, wrapping at the end.

- [ ] **Step 6: Stop local services**

Run:

```bash
./scripts/stop.sh
```

Expected: local services stop cleanly.

- [ ] **Step 7: Commit final fixes if any**

If any verification fixes were needed, stage the actual files changed by those fixes. For example, if final verification required small queue endpoint and frontend wiring fixes:

```bash
git add server/cmd/gateway-service/main.go frontend/src/main.js
git commit -m "fix: verify persisted music queue flow"
```

Expected: no uncommitted implementation changes remain except unrelated pre-existing files.
