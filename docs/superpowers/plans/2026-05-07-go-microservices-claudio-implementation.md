# Go Microservices Claudio Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a local Go microservices backend for Claudio and connect the existing Memory FM frontend to it without changing the current visual style.

**Architecture:** Add a `server/` Go module with shared packages plus four HTTP services: gateway, profile, planner, and state. The gateway exposes `/api/*` to the frontend and aggregates the internal services over localhost HTTP, while the frontend fetches `/api/now` and falls back to its existing static episode.

**Tech Stack:** Go standard library HTTP server, JSON file storage, Node built-in test runner, existing vanilla JS frontend.

---

## File Structure

- Create `server/go.mod`: Go module declaration for the backend.
- Create `server/internal/contracts/contracts.go`: shared JSON structs used by services and tests.
- Create `server/internal/profile/profile.go`: local profile file parser.
- Create `server/internal/profile/profile_test.go`: profile parser tests.
- Create `server/internal/state/store.go`: JSON file-backed state store.
- Create `server/internal/state/store_test.go`: state store tests.
- Create `server/internal/planner/planner.go`: deterministic episode and plan builder.
- Create `server/internal/planner/planner_test.go`: planner tests.
- Create `server/internal/httpx/httpx.go`: shared JSON and CORS helpers.
- Create `server/cmd/profile-service/main.go`: profile HTTP service on `:8081`.
- Create `server/cmd/state-service/main.go`: state HTTP service on `:8083`.
- Create `server/cmd/planner-service/main.go`: planner HTTP service on `:8082`.
- Create `server/cmd/gateway-service/main.go`: public gateway HTTP service on `:8080`.
- Create `user/taste.md`, `user/routines.md`, `user/mood-rules.md`, `user/playlists.json`: demo local profile inputs.
- Create `server/data/state.json`: demo persistent state.
- Create `scripts/dev-services.sh`: starts all Go services locally.
- Modify `package.json`: add `serve:frontend` alias if needed while preserving `npm run serve`.
- Modify `src/services/music.js`: allow API-provided static tracks without preview audio.
- Create `src/services/episodeApi.js`: frontend gateway fetch and validation.
- Modify `src/main.js`: load remote episode first, fallback to static episode.
- Create `tests/episodeApi.test.js`: frontend API fallback and validation tests.

## Task 1: Shared Contracts

**Files:**
- Create: `server/go.mod`
- Create: `server/internal/contracts/contracts.go`
- Test: none

- [ ] **Step 1: Create Go module**

Create `server/go.mod`:

```go
module claudio-fm/server

go 1.22
```

- [ ] **Step 2: Add shared contracts**

Create `server/internal/contracts/contracts.go`:

```go
package contracts

type Host struct {
	Name     string `json:"name"`
	Initials string `json:"initials"`
}

type StaticTrack struct {
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	PreviewURL string `json:"previewUrl"`
	SourceURL  string `json:"sourceUrl"`
}

type Music struct {
	Source string      `json:"source"`
	Static StaticTrack `json:"static"`
}

type Turn struct {
	Who   string  `json:"who"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Text  string  `json:"text"`
}

type PlanItem struct {
	Time   string `json:"time"`
	Title  string `json:"title"`
	Reason string `json:"reason"`
}

type Episode struct {
	Station   string     `json:"station"`
	Frequency string     `json:"frequency"`
	Title     string     `json:"title"`
	Tagline   string     `json:"tagline"`
	Host      Host       `json:"host"`
	Music     Music      `json:"music"`
	Duration  float64    `json:"duration"`
	Turns     []Turn     `json:"turns"`
	Plan      []PlanItem `json:"plan,omitempty"`
}

type Playlist struct {
	Name   string        `json:"name"`
	Source string        `json:"source"`
	Tracks []StaticTrack `json:"tracks"`
}

type Profile struct {
	Summary   string     `json:"summary"`
	Routines  string     `json:"routines"`
	MoodRules string     `json:"moodRules"`
	Playlists []Playlist `json:"playlists"`
}

type DailyPlan struct {
	Date  string     `json:"date"`
	Items []PlanItem `json:"items"`
}

type ChatRequest struct {
	Message string `json:"message"`
}

type ChatResponse struct {
	Reply   string  `json:"reply"`
	Episode Episode `json:"episode"`
}

type Health struct {
	Service string            `json:"service"`
	Status  string            `json:"status"`
	Checks  map[string]string `json:"checks,omitempty"`
}
```

- [ ] **Step 3: Format**

Run: `gofmt -w server/go.mod server/internal/contracts/contracts.go`

Expected: files are formatted.

## Task 2: Profile Parser

**Files:**
- Create: `server/internal/profile/profile.go`
- Test: `server/internal/profile/profile_test.go`

- [ ] **Step 1: Write failing profile parser test**

Create `server/internal/profile/profile_test.go`:

```go
package profile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReadsLocalProfileFiles(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "taste.md"), "Quiet electronic, folk texture.\n")
	mustWrite(t, filepath.Join(dir, "routines.md"), "07:00 morning focus.\n")
	mustWrite(t, filepath.Join(dir, "mood-rules.md"), "Tired means softer vocals.\n")
	mustWrite(t, filepath.Join(dir, "playlists.json"), `[{"name":"Focus","source":"local","tracks":[{"title":"Soft Static","artist":"Demo"}]}]`)

	got, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if got.Summary != "Quiet electronic, folk texture." {
		t.Fatalf("Summary = %q", got.Summary)
	}
	if got.Routines != "07:00 morning focus." {
		t.Fatalf("Routines = %q", got.Routines)
	}
	if got.MoodRules != "Tired means softer vocals." {
		t.Fatalf("MoodRules = %q", got.MoodRules)
	}
	if len(got.Playlists) != 1 || got.Playlists[0].Tracks[0].Title != "Soft Static" {
		t.Fatalf("Playlists = %#v", got.Playlists)
	}
}

func mustWrite(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./server/internal/profile`

Expected: FAIL because `Load` is undefined.

- [ ] **Step 3: Implement profile parser**

Create `server/internal/profile/profile.go`:

```go
package profile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"claudio-fm/server/internal/contracts"
)

func Load(root string) (contracts.Profile, error) {
	summary, err := readTrimmed(filepath.Join(root, "taste.md"))
	if err != nil {
		return contracts.Profile{}, err
	}
	routines, err := readTrimmed(filepath.Join(root, "routines.md"))
	if err != nil {
		return contracts.Profile{}, err
	}
	moodRules, err := readTrimmed(filepath.Join(root, "mood-rules.md"))
	if err != nil {
		return contracts.Profile{}, err
	}
	playlists, err := readPlaylists(filepath.Join(root, "playlists.json"))
	if err != nil {
		return contracts.Profile{}, err
	}

	return contracts.Profile{
		Summary:   summary,
		Routines:  routines,
		MoodRules: moodRules,
		Playlists: playlists,
	}, nil
}

func readTrimmed(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func readPlaylists(path string) ([]contracts.Playlist, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var playlists []contracts.Playlist
	if err := json.Unmarshal(data, &playlists); err != nil {
		return nil, err
	}
	return playlists, nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./server/internal/profile`

Expected: PASS.

## Task 3: State Store

**Files:**
- Create: `server/internal/state/store.go`
- Test: `server/internal/state/store_test.go`

- [ ] **Step 1: Write failing state store test**

Create `server/internal/state/store_test.go`:

```go
package state

import (
	"path/filepath"
	"testing"
)

func TestStoreAppendsMessages(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store := NewStore(path)

	if err := store.AppendMessage("hello"); err != nil {
		t.Fatalf("AppendMessage first: %v", err)
	}
	if err := store.AppendMessage("world"); err != nil {
		t.Fatalf("AppendMessage second: %v", err)
	}

	snapshot, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(snapshot.Messages) != 2 {
		t.Fatalf("Messages length = %d", len(snapshot.Messages))
	}
	if snapshot.Messages[1] != "world" {
		t.Fatalf("Messages[1] = %q", snapshot.Messages[1])
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./server/internal/state`

Expected: FAIL because `NewStore` is undefined.

- [ ] **Step 3: Implement JSON-backed state store**

Create `server/internal/state/store.go`:

```go
package state

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"claudio-fm/server/internal/contracts"
)

type Snapshot struct {
	Messages  []string             `json:"messages"`
	Recent    []contracts.PlanItem `json:"recent"`
	UpdatedAt string               `json:"updatedAt"`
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
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./server/internal/state`

Expected: PASS.

## Task 4: Planner

**Files:**
- Create: `server/internal/planner/planner.go`
- Test: `server/internal/planner/planner_test.go`

- [ ] **Step 1: Write failing planner test**

Create `server/internal/planner/planner_test.go`:

```go
package planner

import (
	"testing"
	"time"

	"claudio-fm/server/internal/contracts"
)

func TestBuildEpisodeUsesProfileAndPlaylist(t *testing.T) {
	profile := contracts.Profile{
		Summary: "Quiet electronic, folk texture.",
		Playlists: []contracts.Playlist{{
			Name: "Focus",
			Tracks: []contracts.StaticTrack{{
				Title:  "Soft Static",
				Artist: "Local Adapter",
			}},
		}},
	}

	episode := BuildEpisode(profile, time.Date(2026, 5, 7, 9, 0, 0, 0, time.UTC))
	if episode.Title != "Morning Signal" {
		t.Fatalf("Title = %q", episode.Title)
	}
	if episode.Music.Static.Title != "Soft Static" {
		t.Fatalf("Track title = %q", episode.Music.Static.Title)
	}
	if len(episode.Turns) < 3 {
		t.Fatalf("Turns length = %d", len(episode.Turns))
	}
}

func TestBuildDailyPlanReturnsThreeSlots(t *testing.T) {
	plan := BuildDailyPlan(time.Date(2026, 5, 7, 9, 0, 0, 0, time.UTC))
	if plan.Date != "2026-05-07" {
		t.Fatalf("Date = %q", plan.Date)
	}
	if len(plan.Items) != 3 {
		t.Fatalf("Items length = %d", len(plan.Items))
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./server/internal/planner`

Expected: FAIL because `BuildEpisode` is undefined.

- [ ] **Step 3: Implement deterministic planner**

Create `server/internal/planner/planner.go`:

```go
package planner

import (
	"strings"
	"time"

	"claudio-fm/server/internal/contracts"
)

func BuildEpisode(profile contracts.Profile, now time.Time) contracts.Episode {
	title := "Late Signal"
	tagline := "A small broadcast for the part of you still awake."
	if now.Hour() >= 5 && now.Hour() < 12 {
		title = "Morning Signal"
		tagline = "A small broadcast for focused work."
	} else if now.Hour() >= 12 && now.Hour() < 18 {
		title = "Afternoon Signal"
		tagline = "A steady signal for the middle of the day."
	}

	track := contracts.StaticTrack{
		Title:     "Soft Static",
		Artist:    "Local Adapter",
		SourceURL: "",
	}
	if len(profile.Playlists) > 0 && len(profile.Playlists[0].Tracks) > 0 {
		track = profile.Playlists[0].Tracks[0]
	}

	preference := firstSentence(profile.Summary)
	turns := []contracts.Turn{
		{Who: "Mira", Start: 0, End: 5, Text: "This is Memory FM, tuned through your local Claudio signal."},
		{Who: "Mira", Start: 5, End: 12, Text: "I found a track that fits the shape of your listening habits."},
		{Who: "Mira", Start: 12, End: 21, Text: "Today we are keeping close to " + preference},
		{Who: "Mira", Start: 21, End: 30, Text: "No rush. Let the next few minutes arrive one line at a time."},
	}

	plan := BuildDailyPlan(now).Items
	return contracts.Episode{
		Station:   "Memory FM",
		Frequency: "FM 87.6",
		Title:     title,
		Tagline:   tagline,
		Host:      contracts.Host{Name: "Mira", Initials: "M"},
		Music:     contracts.Music{Source: "local", Static: track},
		Duration:  38,
		Turns:     turns,
		Plan:      plan,
	}
}

func BuildDailyPlan(now time.Time) contracts.DailyPlan {
	return contracts.DailyPlan{
		Date: now.Format("2006-01-02"),
		Items: []contracts.PlanItem{
			{Time: "07:00", Title: "Morning Signal", Reason: "Start focused and low-friction."},
			{Time: "14:00", Title: "Afternoon Reset", Reason: "Keep momentum without adding noise."},
			{Time: "21:30", Title: "Night Exhale", Reason: "Wind down with softer edges."},
		},
	}
}

func BuildChatResponse(profile contracts.Profile, message string, now time.Time) contracts.ChatResponse {
	episode := BuildEpisode(profile, now)
	reply := "I will keep the next signal quiet and personal."
	if strings.TrimSpace(message) != "" {
		reply = "I heard: " + strings.TrimSpace(message) + ". I will shape the next signal around that."
	}
	return contracts.ChatResponse{Reply: reply, Episode: episode}
}

func firstSentence(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "quiet focus."
	}
	for _, sep := range []string{".", "\n"} {
		if idx := strings.Index(value, sep); idx >= 0 {
			return strings.TrimSpace(value[:idx]) + "."
		}
	}
	return value + "."
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `go test ./server/internal/planner`

Expected: PASS.

## Task 5: HTTP Helpers and Services

**Files:**
- Create: `server/internal/httpx/httpx.go`
- Create: `server/cmd/profile-service/main.go`
- Create: `server/cmd/state-service/main.go`
- Create: `server/cmd/planner-service/main.go`
- Create: `server/cmd/gateway-service/main.go`

- [ ] **Step 1: Add HTTP helper**

Create `server/internal/httpx/httpx.go`:

```go
package httpx

import (
	"encoding/json"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func ReadJSON(r *http.Request, value any) error {
	return json.NewDecoder(r.Body).Decode(value)
}

func WithCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
```

- [ ] **Step 2: Add profile service**

Create `server/cmd/profile-service/main.go`:

```go
package main

import (
	"log"
	"net/http"
	"os"

	"claudio-fm/server/internal/contracts"
	"claudio-fm/server/internal/httpx"
	"claudio-fm/server/internal/profile"
)

func main() {
	root := getenv("PROFILE_ROOT", "user")
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, contracts.Health{Service: "profile", Status: "ok"})
	})
	mux.HandleFunc("/profile", func(w http.ResponseWriter, r *http.Request) {
		result, err := profile.Load(root)
		if err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, result)
	})
	log.Fatal(http.ListenAndServe(getenv("ADDR", ":8081"), httpx.WithCORS(mux)))
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
```

- [ ] **Step 3: Add state service**

Create `server/cmd/state-service/main.go`:

```go
package main

import (
	"log"
	"net/http"
	"os"

	"claudio-fm/server/internal/contracts"
	"claudio-fm/server/internal/httpx"
	"claudio-fm/server/internal/state"
)

func main() {
	store := state.NewStore(getenv("STATE_PATH", "server/data/state.json"))
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, contracts.Health{Service: "state", Status: "ok"})
	})
	mux.HandleFunc("/state", func(w http.ResponseWriter, r *http.Request) {
		snapshot, err := store.Load()
		if err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, snapshot)
	})
	mux.HandleFunc("/messages", func(w http.ResponseWriter, r *http.Request) {
		var req contracts.ChatRequest
		if err := httpx.ReadJSON(r, &req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if err := store.AppendMessage(req.Message); err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, map[string]string{"status": "stored"})
	})
	log.Fatal(http.ListenAndServe(getenv("ADDR", ":8083"), httpx.WithCORS(mux)))
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
```

- [ ] **Step 4: Add planner service**

Create `server/cmd/planner-service/main.go`:

```go
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"claudio-fm/server/internal/contracts"
	"claudio-fm/server/internal/httpx"
	"claudio-fm/server/internal/planner"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, contracts.Health{Service: "planner", Status: "ok"})
	})
	mux.HandleFunc("/episode", func(w http.ResponseWriter, r *http.Request) {
		var profile contracts.Profile
		if err := httpx.ReadJSON(r, &profile); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, planner.BuildEpisode(profile, time.Now()))
	})
	mux.HandleFunc("/plan/today", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, planner.BuildDailyPlan(time.Now()))
	})
	mux.HandleFunc("/chat", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Profile contracts.Profile `json:"profile"`
			Message string            `json:"message"`
		}
		if err := httpx.ReadJSON(r, &req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, planner.BuildChatResponse(req.Profile, req.Message, time.Now()))
	})
	log.Fatal(http.ListenAndServe(getenv("ADDR", ":8082"), httpx.WithCORS(mux)))
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
```

- [ ] **Step 5: Add gateway service**

Create `server/cmd/gateway-service/main.go`:

```go
package main

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"claudio-fm/server/internal/contracts"
	"claudio-fm/server/internal/httpx"
)

type client struct {
	base string
	http *http.Client
}

func main() {
	profileClient := client{base: getenv("PROFILE_URL", "http://localhost:8081"), http: &http.Client{Timeout: 2 * time.Second}}
	plannerClient := client{base: getenv("PLANNER_URL", "http://localhost:8082"), http: &http.Client{Timeout: 2 * time.Second}}
	stateClient := client{base: getenv("STATE_URL", "http://localhost:8083"), http: &http.Client{Timeout: 2 * time.Second}}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		checks := map[string]string{
			"profile": profileClient.health(),
			"planner": plannerClient.health(),
			"state":   stateClient.health(),
		}
		httpx.WriteJSON(w, http.StatusOK, contracts.Health{Service: "gateway", Status: "ok", Checks: checks})
	})
	mux.HandleFunc("/api/taste", func(w http.ResponseWriter, r *http.Request) {
		profile, err := profileClient.profile()
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, profile)
	})
	mux.HandleFunc("/api/now", func(w http.ResponseWriter, r *http.Request) {
		profile, err := profileClient.profile()
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		episode, err := plannerClient.episode(profile)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, episode)
	})
	mux.HandleFunc("/api/plan/today", func(w http.ResponseWriter, r *http.Request) {
		plan, err := plannerClient.dailyPlan()
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, plan)
	})
	mux.HandleFunc("/api/chat", func(w http.ResponseWriter, r *http.Request) {
		var req contracts.ChatRequest
		if err := httpx.ReadJSON(r, &req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		_ = stateClient.post("/messages", req, nil)
		profile, err := profileClient.profile()
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		var response contracts.ChatResponse
		if err := plannerClient.post("/chat", map[string]any{"profile": profile, "message": req.Message}, &response); err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, response)
	})

	log.Fatal(http.ListenAndServe(getenv("ADDR", ":8080"), httpx.WithCORS(mux)))
}

func (c client) health() string {
	resp, err := c.http.Get(c.base + "/health")
	if err != nil {
		return "down"
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return "ok"
	}
	return "down"
}

func (c client) profile() (contracts.Profile, error) {
	var profile contracts.Profile
	err := c.get("/profile", &profile)
	return profile, err
}

func (c client) episode(profile contracts.Profile) (contracts.Episode, error) {
	var episode contracts.Episode
	err := c.post("/episode", profile, &episode)
	return episode, err
}

func (c client) dailyPlan() (contracts.DailyPlan, error) {
	var plan contracts.DailyPlan
	err := c.get("/plan/today", &plan)
	return plan, err
}

func (c client) get(path string, out any) error {
	resp, err := c.http.Get(c.base + path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c client) post(path string, in any, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	resp, err := c.http.Post(c.base+path, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
```

- [ ] **Step 6: Run Go tests**

Run: `go test ./server/...`

Expected: PASS.

## Task 6: Local Demo Data and Service Script

**Files:**
- Create: `user/taste.md`
- Create: `user/routines.md`
- Create: `user/mood-rules.md`
- Create: `user/playlists.json`
- Create: `server/data/state.json`
- Create: `scripts/dev-services.sh`

- [ ] **Step 1: Add local profile files**

Create `user/taste.md`:

```markdown
Quiet electronic, folk texture, late-night radio, and gentle songs that do not fight the room.
```

Create `user/routines.md`:

```markdown
07:00 morning focus. 14:00 reset between work blocks. 21:30 wind-down with fewer sharp transients.
```

Create `user/mood-rules.md`:

```markdown
Tired means softer vocals and slower starts. Focus means lyric-light songs and steady texture. Restless means a warm voice first, then music.
```

Create `user/playlists.json`:

```json
[
  {
    "name": "Focus",
    "source": "local",
    "tracks": [
      {
        "title": "Soft Static",
        "artist": "Local Adapter",
        "previewUrl": "",
        "sourceUrl": ""
      }
    ]
  }
]
```

- [ ] **Step 2: Add initial state file**

Create `server/data/state.json`:

```json
{
  "messages": [],
  "recent": [],
  "updatedAt": "2026-05-07T00:00:00Z"
}
```

- [ ] **Step 3: Add development service runner**

Create `scripts/dev-services.sh`:

```bash
#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

pids=()
cleanup() {
  for pid in "${pids[@]}"; do
    kill "$pid" 2>/dev/null || true
  done
}
trap cleanup EXIT

go run ./server/cmd/profile-service &
pids+=("$!")
go run ./server/cmd/planner-service &
pids+=("$!")
go run ./server/cmd/state-service &
pids+=("$!")
go run ./server/cmd/gateway-service &
pids+=("$!")

printf 'Claudio services are starting:\\n'
printf '  gateway  http://localhost:8080/api/health\\n'
printf '  profile  http://localhost:8081/health\\n'
printf '  planner  http://localhost:8082/health\\n'
printf '  state    http://localhost:8083/health\\n'
wait
```

- [ ] **Step 4: Make script executable**

Run: `chmod +x scripts/dev-services.sh`

Expected: script is executable.

## Task 7: Frontend API Client

**Files:**
- Create: `src/services/episodeApi.js`
- Test: `tests/episodeApi.test.js`

- [ ] **Step 1: Write failing frontend API tests**

Create `tests/episodeApi.test.js`:

```js
import test from 'node:test';
import assert from 'node:assert/strict';
import { loadRemoteEpisode, isValidEpisode } from '../src/services/episodeApi.js';

test('isValidEpisode accepts playable gateway episode shape', () => {
  assert.equal(isValidEpisode({
    station: 'Memory FM',
    frequency: 'FM 87.6',
    title: 'Morning Signal',
    tagline: 'A small broadcast.',
    host: { name: 'Mira', initials: 'M' },
    music: { source: 'local', static: { title: 'Soft Static', artist: 'Local Adapter' } },
    duration: 38,
    turns: [{ who: 'Mira', start: 0, end: 5, text: 'Hello.' }],
  }), true);
});

test('isValidEpisode rejects missing turns', () => {
  assert.equal(isValidEpisode({
    station: 'Memory FM',
    title: 'Morning Signal',
    duration: 38,
    turns: [],
  }), false);
});

test('loadRemoteEpisode returns null when fetch fails', async () => {
  const result = await loadRemoteEpisode({
    fetchImpl: async () => {
      throw new Error('offline');
    },
  });
  assert.equal(result, null);
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `npm test -- tests/episodeApi.test.js`

Expected: FAIL because `src/services/episodeApi.js` does not exist.

- [ ] **Step 3: Implement frontend API client**

Create `src/services/episodeApi.js`:

```js
const DEFAULT_GATEWAY = 'http://localhost:8080';

export function isValidEpisode(value) {
  return Boolean(
    value
      && typeof value.station === 'string'
      && typeof value.title === 'string'
      && Number(value.duration) > 0
      && Array.isArray(value.turns)
      && value.turns.length > 0
      && value.turns.every((turn) => (
        typeof turn.who === 'string'
        && Number.isFinite(Number(turn.start))
        && Number.isFinite(Number(turn.end))
        && typeof turn.text === 'string'
      )),
  );
}

export async function loadRemoteEpisode({
  gatewayUrl = DEFAULT_GATEWAY,
  fetchImpl = globalThis.fetch,
} = {}) {
  if (typeof fetchImpl !== 'function') return null;

  try {
    const response = await fetchImpl(`${gatewayUrl}/api/now`, {
      headers: { Accept: 'application/json' },
    });
    if (!response.ok) return null;
    const episode = await response.json();
    return isValidEpisode(episode) ? episode : null;
  } catch {
    return null;
  }
}
```

- [ ] **Step 4: Run frontend API tests**

Run: `npm test -- tests/episodeApi.test.js`

Expected: PASS.

## Task 8: Frontend Episode Integration

**Files:**
- Modify: `src/main.js`
- Modify: `src/services/music.js`
- Test: `tests/music.test.js`, `tests/episodeApi.test.js`

- [ ] **Step 1: Write failing music fallback test**

Add this test to `tests/music.test.js`:

```js
test('resolveTrack returns static metadata even without previewUrl for local gateway tracks', async () => {
  const track = await resolveTrack({
    source: 'local',
    static: {
      title: 'Soft Static',
      artist: 'Local Adapter',
      previewUrl: '',
      sourceUrl: '',
    },
  });

  assert.equal(track.title, 'Soft Static');
  assert.equal(track.artist, 'Local Adapter');
  assert.equal(track.previewUrl, '');
});
```

- [ ] **Step 2: Run test to verify it fails**

Run: `npm test -- tests/music.test.js`

Expected: FAIL because static tracks without preview URL currently return null.

- [ ] **Step 3: Update static track handling**

Modify `src/services/music.js`:

```js
function staticTrack(config = {}) {
  if (!config.title && !config.artist && !config.previewUrl) return null;
  return {
    mode: config.previewUrl ? 'audio' : 'metadata',
    title: config.title || 'Soft Static',
    artist: config.artist || 'Demo Preview',
    previewUrl: config.previewUrl || '',
    sourceUrl: config.sourceUrl || '',
  };
}
```

- [ ] **Step 4: Wire remote episode into main**

Modify the top of `src/main.js`:

```js
import { episode as fallbackEpisode } from './data/episode.js';
import { createClock } from './components/clock.js';
import { createPlayer } from './components/player.js';
import { createTranscript } from './components/transcript.js';
import { createHeaderWave, createScrubber } from './components/waveform.js';
import { resolveTrack } from './services/music.js';
import { loadRemoteEpisode } from './services/episodeApi.js';

const remoteEpisode = await loadRemoteEpisode();
const episode = remoteEpisode || fallbackEpisode;
```

Remove the old line:

```js
import { episode } from './data/episode.js';
```

- [ ] **Step 5: Run frontend tests**

Run: `npm test`

Expected: PASS.

## Task 9: Full Verification

**Files:**
- none

- [ ] **Step 1: Run Go tests**

Run: `go test ./server/...`

Expected: PASS.

- [ ] **Step 2: Run Node tests**

Run: `npm test`

Expected: PASS.

- [ ] **Step 3: Start services**

Run: `./scripts/dev-services.sh`

Expected: logs show gateway, profile, planner, and state services started.

- [ ] **Step 4: Verify gateway**

Run in another terminal:

```bash
curl -s http://localhost:8080/api/health
curl -s http://localhost:8080/api/now
curl -s http://localhost:8080/api/taste
curl -s http://localhost:8080/api/plan/today
```

Expected: valid JSON responses. `/api/health` reports `profile`, `planner`, and `state` as `ok`.

- [ ] **Step 5: Start frontend**

Run: `npm run serve`

Expected: frontend starts, renders the existing Memory FM visual style, and uses the gateway episode when services are running.

## Self-Review

- Spec coverage: The plan covers Go microservices, local files, gateway API, frontend fallback, local scripts, and tests.
- Placeholder scan: No placeholders such as TBD or TODO remain in implementation steps.
- Type consistency: Shared contracts define the JSON shapes used by profile, planner, gateway, and frontend tests.
