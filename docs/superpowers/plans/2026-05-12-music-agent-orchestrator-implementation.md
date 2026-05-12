# Music Agent Orchestrator Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the current prompt-first chat controller with a backend-orchestrated music agent that keeps its own music session state, runs tool-backed decisions, and still projects compatible `reply + actions + queue` results to the existing frontend.

**Architecture:** Add a new `server/internal/musicagent` package for intent interpretation, planning, execution, and narration. Persist `MusicSessionState` through the state service, then integrate the orchestrator into planner and gateway so `/api/chat` and existing queue endpoints become projections of the new backend agent.

**Tech Stack:** Go, `net/http/httptest`, standard `testing`, existing `contracts`, `state`, `planner`, `music`, `httpx` packages.

---

## File Structure

**Create:**
- `server/internal/musicagent/types.go`
- `server/internal/musicagent/interpreter.go`
- `server/internal/musicagent/interpreter_test.go`
- `server/internal/musicagent/planner.go`
- `server/internal/musicagent/planner_test.go`
- `server/internal/musicagent/narrator.go`
- `server/internal/musicagent/narrator_test.go`
- `server/internal/musicagent/executor.go`
- `server/internal/musicagent/executor_test.go`
- `server/internal/musicagent/orchestrator.go`
- `server/internal/musicagent/orchestrator_test.go`
- `server/internal/state/music_agent.go`
- `server/internal/state/music_agent_test.go`

**Modify:**
- `server/internal/contracts/contracts.go`
- `server/cmd/state-service/main.go`
- `server/internal/planner/planner.go`
- `server/internal/planner/planner_test.go`
- `server/cmd/planner-service/main.go`
- `server/cmd/planner-service/main_test.go`
- `server/cmd/gateway-service/main.go`
- `server/cmd/gateway-service/main_test.go`

**Why this split:**
- `musicagent` owns agent-specific semantics and avoids bloating `planner.go`.
- `state/music_agent.go` isolates durable music session storage from the older snapshot queue store.
- `contracts.go` exposes only the stable structs needed across services.
- Planner and gateway remain projection layers that adapt the agent result to existing HTTP contracts.

### Parallelization Note

The first two tasks below are intentionally independent and safe to run in parallel:

- Task 1: durable `MusicSessionState` contracts and state-service storage
- Task 2: pure in-process `musicagent` interpretation / planning / narration logic

Task 3 depends on both. Tasks 4 and 5 are integration and regression work.

### Task 1: Add Music Session Contracts And State Persistence

**Files:**
- Modify: `server/internal/contracts/contracts.go`
- Create: `server/internal/state/music_agent.go`
- Create: `server/internal/state/music_agent_test.go`
- Modify: `server/cmd/state-service/main.go`

- [ ] **Step 1: Write the failing state-store test**

```go
func TestMusicAgentStoreSaveThenLoadSession(t *testing.T) {
	store := NewMusicAgentStore(filepath.Join(t.TempDir(), "music_agent_state.json"))

	session := contracts.MusicSessionState{
		CurrentMission:   "keep a soft night queue",
		InteractionMode:  "radio",
		CurrentQueueID:   "night-2026-05-12T21",
		LastBehaviorMode: "continuation",
		CurrentTrack: contracts.StaticTrack{
			Title:  "Space Song",
			Artist: "Beach House",
		},
		OpenDecision: &contracts.PendingDecision{
			Kind:   "track_choice",
			Prompt: "选一个版本开始放。",
			Options: []contracts.StaticTrack{{
				Title:  "晴天",
				Artist: "周杰伦",
			}},
		},
	}

	if err := store.Save(session); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, ok, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !ok {
		t.Fatal("expected saved session to exist")
	}
	if got.CurrentMission != session.CurrentMission {
		t.Fatalf("CurrentMission = %q", got.CurrentMission)
	}
	if got.OpenDecision == nil || got.OpenDecision.Kind != "track_choice" {
		t.Fatalf("OpenDecision = %#v", got.OpenDecision)
	}
}
```

- [ ] **Step 2: Run the focused state test and verify it fails**

Run: `go test ./internal/state -run TestMusicAgentStoreSaveThenLoadSession -count=1`

Expected: FAIL with undefined `NewMusicAgentStore` / `contracts.MusicSessionState`.

- [ ] **Step 3: Add shared contracts for agent session state**

```go
type MusicConstraint struct {
	Type      string `json:"type"`
	Value     string `json:"value"`
	Source    string `json:"source,omitempty"`
	ExpiresAt string `json:"expiresAt,omitempty"`
}

type PendingDecision struct {
	Kind      string        `json:"kind"`
	Prompt    string        `json:"prompt"`
	Options   []StaticTrack `json:"options,omitempty"`
	CreatedAt string        `json:"createdAt,omitempty"`
}

type TrackFeedback struct {
	Track   StaticTrack `json:"track"`
	Verdict string      `json:"verdict"`
	Reason  string      `json:"reason,omitempty"`
	At      string      `json:"at,omitempty"`
}

type MusicSessionState struct {
	CurrentMission    string            `json:"currentMission"`
	ActiveConstraints []MusicConstraint `json:"activeConstraints,omitempty"`
	InteractionMode   string            `json:"interactionMode,omitempty"`
	CurrentQueueID    string            `json:"currentQueueId,omitempty"`
	CurrentQueueSlot  string            `json:"currentQueueSlot,omitempty"`
	CurrentTrack      StaticTrack       `json:"currentTrack"`
	RecentAccepted    []TrackFeedback   `json:"recentAccepted,omitempty"`
	RecentRejected    []TrackFeedback   `json:"recentRejected,omitempty"`
	OpenDecision      *PendingDecision  `json:"openDecision,omitempty"`
	LastBehaviorMode  string            `json:"lastBehaviorMode,omitempty"`
	LastAgentTurnAt   string            `json:"lastAgentTurnAt,omitempty"`
	UpdatedAt         string            `json:"updatedAt,omitempty"`
}
```

- [ ] **Step 4: Implement the file-backed music agent state store**

```go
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
```

- [ ] **Step 5: Add state-service endpoints for music agent session**

```go
musicAgentStore := state.NewMusicAgentStore(getenv("STATE_MUSIC_AGENT_PATH", "server/data/music_agent_state.json"))

mux.HandleFunc("/music-agent/session", func(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		session, ok, err := musicAgentStore.Load()
		if err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if !ok {
			httpx.WriteJSON(w, http.StatusOK, contracts.MusicSessionState{})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, session)
	case http.MethodPost:
		var session contracts.MusicSessionState
		if err := httpx.ReadJSON(r, &session); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if session.UpdatedAt == "" {
			session.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
		}
		if err := musicAgentStore.Save(session); err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, session)
	default:
		httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
})
```

- [ ] **Step 6: Run state package tests**

Run: `go test ./internal/state -count=1`

Expected: PASS.

- [ ] **Step 7: Commit the storage slice**

```bash
git add server/internal/contracts/contracts.go server/internal/state/music_agent.go server/internal/state/music_agent_test.go server/cmd/state-service/main.go
git commit -m "feat: persist music agent session state"
```

### Task 2: Build Pure Music Agent Decision Logic

**Files:**
- Create: `server/internal/musicagent/types.go`
- Create: `server/internal/musicagent/interpreter.go`
- Create: `server/internal/musicagent/interpreter_test.go`
- Create: `server/internal/musicagent/planner.go`
- Create: `server/internal/musicagent/planner_test.go`
- Create: `server/internal/musicagent/narrator.go`
- Create: `server/internal/musicagent/narrator_test.go`

- [ ] **Step 1: Write failing interpreter tests for core intents**

```go
func TestInterpretRecognizesNamedSongAndChoiceFollowUp(t *testing.T) {
	tests := []struct {
		name    string
		message string
		session contracts.MusicSessionState
		want    string
	}{
		{
			name:    "named song",
			message: "放周杰伦的《晴天》",
			want:    "play_named_song",
		},
		{
			name:    "candidate follow-up",
			message: "第二个",
			session: contracts.MusicSessionState{OpenDecision: &contracts.PendingDecision{Kind: "track_choice"}},
			want:    "choose_candidate",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Interpret(tt.message, tt.session)
			if got.Intent != tt.want {
				t.Fatalf("Intent = %q, want %q", got.Intent, tt.want)
			}
		})
	}
}
```

- [ ] **Step 2: Run the focused interpreter test and verify it fails**

Run: `go test ./internal/musicagent -run TestInterpretRecognizesNamedSongAndChoiceFollowUp -count=1`

Expected: FAIL because package and `Interpret` do not exist.

- [ ] **Step 3: Define agent result and decision types**

```go
type Interpretation struct {
	Intent          string
	BehaviorMode    string
	RequiresSearch  bool
	NeedsChoice     bool
	Query           string
	RequestedTitle  string
	RequestedArtist string
	ConstraintDelta []contracts.MusicConstraint
}

type ToolStep string

const (
	StepReadSession          ToolStep = "read_session_state"
	StepReadCurrentQueue     ToolStep = "read_current_queue"
	StepSearchTracks         ToolStep = "search_tracks"
	StepResolvePlayURL       ToolStep = "resolve_play_url"
	StepInsertTrack          ToolStep = "insert_track"
	StepRefreshQueue         ToolStep = "refresh_queue"
	StepUpdateConstraints    ToolStep = "update_constraints"
	StepOpenCandidateDecision ToolStep = "open_candidate_decision"
	StepClearOpenDecision    ToolStep = "clear_open_decision"
)

type Decision struct {
	Intent           string
	BehaviorMode     string
	Mission          string
	Constraints      []contracts.MusicConstraint
	ToolPlan         []ToolStep
	NeedsChoice      bool
	FallbackStrategy string
}
```

- [ ] **Step 4: Implement interpreter heuristics and planner transitions**

```go
func Interpret(message string, session contracts.MusicSessionState) Interpretation {
	text := strings.TrimSpace(strings.ToLower(message))
	if session.OpenDecision != nil && (containsChoiceIndex(text) || text == "这个" || text == "this one") {
		return Interpretation{Intent: "choose_candidate", BehaviorMode: "candidate_negotiation", NeedsChoice: false}
	}
	if query, title, artist, ok := plannerRequestedSong(message); ok {
		return Interpretation{
			Intent:          "play_named_song",
			BehaviorMode:    "named_song_fulfillment",
			RequiresSearch:  true,
			Query:           query,
			RequestedTitle:  title,
			RequestedArtist: artist,
		}
	}
	if containsAny(text, "太吵", "太飘", "不要中文", "更清醒") {
		return Interpretation{
			Intent:          "refine_current_music",
			BehaviorMode:    "corrective_feedback",
			ConstraintDelta: extractConstraintDelta(message),
		}
	}
	if containsAny(text, "继续", "顺着放", "再来一首") {
		return Interpretation{Intent: "continue_current_flow", BehaviorMode: "continuation"}
	}
	return Interpretation{Intent: "ordinary_chat", BehaviorMode: "chat_only"}
}

func BuildDecision(interp Interpretation, session contracts.MusicSessionState) Decision {
	switch interp.Intent {
	case "play_named_song":
		return Decision{
			Intent:           interp.Intent,
			BehaviorMode:     interp.BehaviorMode,
			Mission:          "fulfill requested song",
			ToolPlan:         []ToolStep{StepSearchTracks, StepResolvePlayURL, StepInsertTrack},
			FallbackStrategy: "offer_nearest_match",
		}
	case "refine_current_music":
		return Decision{
			Intent:           interp.Intent,
			BehaviorMode:     interp.BehaviorMode,
			Mission:          firstNonEmpty(session.CurrentMission, "refine current listening direction"),
			Constraints:      append(session.ActiveConstraints, interp.ConstraintDelta...),
			ToolPlan:         []ToolStep{StepUpdateConstraints, StepRefreshQueue},
			FallbackStrategy: "keep_current_track",
		}
	case "continue_current_flow":
		return Decision{
			Intent:           interp.Intent,
			BehaviorMode:     interp.BehaviorMode,
			Mission:          firstNonEmpty(session.CurrentMission, "continue current queue"),
			ToolPlan:         []ToolStep{StepReadCurrentQueue, StepRefreshQueue},
			FallbackStrategy: "fallback_local_queue",
		}
	default:
		return Decision{Intent: interp.Intent, BehaviorMode: interp.BehaviorMode}
	}
}
```

- [ ] **Step 5: Implement narration from confirmed outcomes only**

```go
func Narrate(decision Decision, outcome Outcome) string {
	switch decision.BehaviorMode {
	case "named_song_fulfillment":
		if outcome.SelectedTrack.Title != "" {
			return "找到 " + outcome.SelectedTrack.Title + " - " + firstNonEmpty(outcome.SelectedTrack.Artist, "Unknown artist") + "，现在接上。"
		}
		return "这首我没接到可播放版本，我给你留在当前这首上。"
	case "candidate_negotiation":
		return "我找到了几个版本，你挑一个开始。"
	case "corrective_feedback":
		return "收到，我把刺耳的边缘收掉一点，顺着现在这条线往下调。"
	case "continuation":
		return "好，我顺着这股气质往下接，不打断你。"
	default:
		return "收到，我来接这段。"
	}
}
```

- [ ] **Step 6: Run the package tests**

Run: `go test ./internal/musicagent -count=1`

Expected: PASS.

- [ ] **Step 7: Commit the pure decision layer**

```bash
git add server/internal/musicagent/types.go server/internal/musicagent/interpreter.go server/internal/musicagent/interpreter_test.go server/internal/musicagent/planner.go server/internal/musicagent/planner_test.go server/internal/musicagent/narrator.go server/internal/musicagent/narrator_test.go
git commit -m "feat: add music agent decision layer"
```

### Task 3: Implement Tool Execution And Orchestrator

**Files:**
- Create: `server/internal/musicagent/executor.go`
- Create: `server/internal/musicagent/executor_test.go`
- Create: `server/internal/musicagent/orchestrator.go`
- Create: `server/internal/musicagent/orchestrator_test.go`

- [ ] **Step 1: Write the failing orchestrator test for named-song fulfillment**

```go
func TestRunUsesSearchResolveInsertAndClearsOpenDecision(t *testing.T) {
	exec := fakeExecutor{
		searchTracks: []music.Track{{
			Title:    "晴天",
			Artist:   "周杰伦",
			SongMid:  "song123",
			MediaMid: "media456",
		}},
		playURL: "https://stream.example/qingtian.m4a",
	}

	result, err := Run(context.Background(), Dependencies{
		Executor: exec,
		Clock:    fixedClock(time.Date(2026, 5, 12, 21, 0, 0, 0, time.UTC)),
	}, Request{
		Message: "放《晴天》",
		Profile: contracts.Profile{},
		Session: contracts.MusicSessionState{OpenDecision: &contracts.PendingDecision{Kind: "track_choice"}},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if result.Response.CurrentTrack == nil || result.Response.CurrentTrack.Title != "晴天" {
		t.Fatalf("CurrentTrack = %#v", result.Response.CurrentTrack)
	}
	if result.SessionState.OpenDecision != nil {
		t.Fatalf("OpenDecision = %#v", result.SessionState.OpenDecision)
	}
	if len(result.Response.Actions) == 0 || result.Response.Actions[0].Type != "switch_mode" {
		t.Fatalf("Actions = %#v", result.Response.Actions)
	}
}
```

- [ ] **Step 2: Run the focused orchestrator test and verify it fails**

Run: `go test ./internal/musicagent -run TestRunUsesSearchResolveInsertAndClearsOpenDecision -count=1`

Expected: FAIL because `Run`, `Dependencies`, and executor types are not implemented.

- [ ] **Step 3: Implement the executor interface and concrete outcome model**

```go
type ToolExecutor interface {
	SearchTracks(ctx context.Context, query string, limit int) ([]music.Track, error)
	ResolvePlayURL(ctx context.Context, track music.Track) (string, error)
	InsertQueueTrack(ctx context.Context, track contracts.StaticTrack) (contracts.MusicQueue, error)
	ReadQueue(ctx context.Context) (contracts.MusicQueue, bool, error)
	WriteSession(ctx context.Context, session contracts.MusicSessionState) error
}

type Outcome struct {
	SelectedTrack contracts.StaticTrack
	Queue         *contracts.MusicQueue
	Options       []contracts.StaticTrack
}
```

- [ ] **Step 4: Implement the orchestrator pipeline**

```go
func Run(ctx context.Context, deps Dependencies, req Request) (Result, error) {
	interp := Interpret(req.Message, req.Session)
	decision := BuildDecision(interp, req.Session)
	outcome, nextSession, err := deps.Executor.Execute(ctx, decision, req)
	if err != nil {
		return Result{}, err
	}
	reply := Narrate(decision, outcome)

	actions := projectActions(decision, outcome)
	response := MusicAgentResponse{
		Reply:         reply,
		Actions:       actions,
		Options:       outcome.Options,
		Queue:         outcome.Queue,
		BehaviorMode:  decision.BehaviorMode,
		CurrentTrack:  trackPtr(outcome.SelectedTrack),
	}

	return Result{
		Decision:     decision,
		SessionState: nextSession,
		Response:     response,
	}, nil
}
```

- [ ] **Step 5: Project candidate negotiation into existing frontend-friendly messages**

```go
func projectActions(decision Decision, outcome Outcome) []contracts.ChatAction {
	actions := []contracts.ChatAction{}
	if decision.BehaviorMode == "named_song_fulfillment" && outcome.SelectedTrack.Title != "" {
		actions = append(actions, contracts.ChatAction{Type: "switch_mode", Params: map[string]string{"mode": "music"}})
		actions = append(actions, contracts.ChatAction{
			Type: "recommend_song",
			Params: map[string]string{
				"query":  strings.TrimSpace(outcome.SelectedTrack.Artist + " " + outcome.SelectedTrack.Title),
				"title":  outcome.SelectedTrack.Title,
				"artist": outcome.SelectedTrack.Artist,
			},
		})
	}
	return actions
}
```

- [ ] **Step 6: Run musicagent tests**

Run: `go test ./internal/musicagent -count=1`

Expected: PASS.

- [ ] **Step 7: Commit the orchestrator slice**

```bash
git add server/internal/musicagent/executor.go server/internal/musicagent/executor_test.go server/internal/musicagent/orchestrator.go server/internal/musicagent/orchestrator_test.go
git commit -m "feat: add music agent orchestrator"
```

### Task 4: Integrate Planner And Gateway With Agent Projections

**Files:**
- Modify: `server/internal/planner/planner.go`
- Modify: `server/internal/planner/planner_test.go`
- Modify: `server/cmd/planner-service/main.go`
- Modify: `server/cmd/planner-service/main_test.go`
- Modify: `server/cmd/gateway-service/main.go`
- Modify: `server/cmd/gateway-service/main_test.go`

- [ ] **Step 1: Write the failing planner test for session-aware orchestration**

```go
func TestServiceBuildChatResponseUsesMusicAgentProjection(t *testing.T) {
	service := NewServiceWithOptions(ServiceOptions{
		MusicAgent: fakeMusicAgent{
			result: musicagent.Result{
				Response: musicagent.MusicAgentResponse{
					Reply: "我顺着这条线给你接一首更轻的。",
					Actions: []contracts.ChatAction{{
						Type: "recommend_song",
						Params: map[string]string{"query": "王菲 世界赠予我的"},
					}},
				},
			},
		},
	})

	response := service.BuildChatResponseWithMemory(context.Background(), contracts.Profile{}, "来首轻一点的", contracts.MemoryContext{}, time.Now())
	if response.Reply != "我顺着这条线给你接一首更轻的。" {
		t.Fatalf("Reply = %q", response.Reply)
	}
	if len(response.Actions) != 1 || response.Actions[0].Type != "recommend_song" {
		t.Fatalf("Actions = %#v", response.Actions)
	}
}
```

- [ ] **Step 2: Run the focused planner test and verify it fails**

Run: `go test ./internal/planner -run TestServiceBuildChatResponseUsesMusicAgentProjection -count=1`

Expected: FAIL because `MusicAgent` integration does not exist yet.

- [ ] **Step 3: Wire the agent into planner service**

```go
type MusicAgent interface {
	Run(ctx context.Context, req musicagent.Request) (musicagent.Result, error)
}

type ServiceOptions struct {
	Brain      brain.Planner
	Music      MusicResolver
	MusicAgent MusicAgent
}

func (s Service) BuildChatResponseWithMemory(ctx context.Context, profile contracts.Profile, message string, memory contracts.MemoryContext, now time.Time) contracts.ChatResponse {
	if s.musicAgent != nil {
		result, err := s.musicAgent.Run(ctx, musicagent.Request{
			Profile: profile,
			Message: message,
			Memory:  memory,
			Now:     now,
		})
		if err == nil {
			response := contracts.ChatResponse{
				Reply:   result.Response.Reply,
				Actions: result.Response.Actions,
				Episode: s.resolveMusic(ctx, BuildEpisode(profile, now)),
			}
			return response
		}
	}
	return s.buildLegacyChatResponse(ctx, profile, message, memory, now)
}
```

- [ ] **Step 4: Teach gateway and planner HTTP layers to read/write music session state**

```go
var session contracts.MusicSessionState
_ = stateClient.get("/music-agent/session", &session)

result := plannerClient.chatWithSession(map[string]any{
	"profile": profile,
	"message": req.Message,
	"memory":  memory,
	"session": session,
})

if err := stateClient.post("/music-agent/session", result.SessionState, nil); err != nil {
	log.Printf("state music agent persistence unavailable: %v", err)
}
```

- [ ] **Step 5: Run service and command tests**

Run: `go test ./internal/planner ./cmd/planner-service ./cmd/gateway-service -count=1`

Expected: PASS.

- [ ] **Step 6: Commit the integration slice**

```bash
git add server/internal/planner/planner.go server/internal/planner/planner_test.go server/cmd/planner-service/main.go server/cmd/planner-service/main_test.go server/cmd/gateway-service/main.go server/cmd/gateway-service/main_test.go
git commit -m "feat: project music agent through planner and gateway"
```

### Task 5: Regression Verification And Cleanup

**Files:**
- Verify: `server/internal/musicagent/...`
- Verify: `server/internal/state/...`
- Verify: `server/internal/planner/...`
- Verify: `server/cmd/planner-service/...`
- Verify: `server/cmd/gateway-service/...`

- [ ] **Step 1: Run focused backend suites**

Run: `go test ./internal/musicagent ./internal/state ./internal/planner ./cmd/planner-service ./cmd/gateway-service -count=1`

Expected: PASS.

- [ ] **Step 2: Run the full server test suite**

Run: `go test ./... -count=1`

Expected: PASS, or capture exact pre-existing failures with package names.

- [ ] **Step 3: Inspect the final diff**

Run: `git diff --stat HEAD~4..HEAD`

Expected: shows contracts, state store, musicagent package, planner integration, and tests only.

- [ ] **Step 4: Commit any final polish**

```bash
git add server
git commit -m "test: verify music agent orchestrator regression coverage"
```

## Self-Review

- Spec coverage: state store, pure agent logic, orchestrator, planner/gateway projection, backend-only compatibility, and regression verification each map to a dedicated task.
- Placeholder scan: no `TODO`, `TBD`, or “similar to previous task” shortcuts are left in the plan.
- Type consistency: `MusicSessionState`, `PendingDecision`, `Decision`, `Result`, and `MusicAgentResponse` names are used consistently across tasks.

## Execution Handoff

Plan complete and saved to `docs/superpowers/plans/2026-05-12-music-agent-orchestrator-implementation.md`.

The user has already chosen the equivalent of **Subagent-Driven (recommended)** by asking to “开始多进程”, so execution should proceed with fresh parallel workers on independent slices once workspace isolation is resolved.
