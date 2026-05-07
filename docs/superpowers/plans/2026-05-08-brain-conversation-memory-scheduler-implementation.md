# Brain Conversation Memory and Scheduler Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a persistent, day-based Brain conversation system that proactively writes weather and song messages and makes chat feel continuous and human.

**Architecture:** State service owns daily conversation files, memory context, slot idempotency, and the scheduler. Gateway remains the frontend API and persists both user and Brain chat turns. Frontend loads and polls history instead of relying on in-memory-only Brain messages.

**Tech Stack:** Go 1.24 services and `node:test` frontend tests. Storage uses JSON files under `server/data/conversations`. Frontend uses vanilla ES modules.

---

## File Ownership for Parallel Work

- State core worker owns `server/internal/contracts/contracts.go`, `server/internal/state/conversation.go`, and `server/internal/state/conversation_test.go`.
- State service worker owns `server/cmd/state-service/main.go`, `server/internal/state/scheduler.go`, and `server/internal/state/scheduler_test.go`.
- Gateway/planner worker owns `server/cmd/gateway-service/main.go`, `server/internal/planner/planner.go`, and related Go tests. It may use contract types added by the state core worker, but must not edit `server/internal/contracts/contracts.go`.
- Frontend worker owns `frontend/src/services/chatApi.js`, `frontend/src/main.js`, `frontend/tests/chatApi.test.js`, and any new frontend tests.

Workers must not edit files outside their ownership without stopping and reporting the need.

## Shared Contracts

Use these Go contracts consistently:

```go
type ConversationMessage struct {
	ID   string            `json:"id"`
	Date string            `json:"date"`
	Time string            `json:"time"`
	Role string            `json:"role"`
	Kind string            `json:"kind"`
	Text string            `json:"text"`
	Meta map[string]string `json:"meta,omitempty"`
}

type ConversationDay struct {
	Date      string                `json:"date"`
	Messages []ConversationMessage `json:"messages"`
	Summaries []string              `json:"summaries,omitempty"`
	Slots     map[string]string    `json:"slots,omitempty"`
	UpdatedAt string                `json:"updatedAt"`
}

type MemoryContext struct {
	Today       []ConversationMessage `json:"today"`
	Recent      []DaySummary          `json:"recent"`
	Preferences []string              `json:"preferences"`
}

type DaySummary struct {
	Date    string   `json:"date"`
	Summary string   `json:"summary"`
	Signals []string `json:"signals,omitempty"`
}
```

Use these JavaScript message fields:

```js
{
  id: '2026-05-08T07:00:00+08:00-weather-today',
  date: '2026-05-08',
  time: '2026-05-08T07:00:00+08:00',
  role: 'brain',
  kind: 'weather_today',
  text: '早上好。今天上海多云，出门带伞会安心一点。',
  meta: { slot: '07:00', status: 'sent' },
}
```

## Task 1: State Daily Conversation Store

**Files:**
- Create: `server/internal/state/conversation.go`
- Create: `server/internal/state/conversation_test.go`
- Modify: `server/internal/contracts/contracts.go`

- [ ] **Step 1: Write failing store tests**

Add tests covering append, read, memory context, and slot idempotency:

```go
func TestConversationStoreAppendsMessagesByLocalDay(t *testing.T) {
	dir := t.TempDir()
	store := state.NewConversationStore(dir, time.FixedZone("CST", 8*60*60), nil)
	msg := contracts.ConversationMessage{
		ID: "m1", Date: "2026-05-08", Time: "2026-05-08T09:00:00+08:00",
		Role: "user", Kind: "chat", Text: "今天下午有点散。",
	}
	if err := store.AppendMessage(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
	day, err := store.Day(context.Background(), "2026-05-08")
	if err != nil {
		t.Fatal(err)
	}
	if len(day.Messages) != 1 || day.Messages[0].Text != "今天下午有点散。" {
		t.Fatalf("messages = %#v", day.Messages)
	}
}

func TestConversationStoreMemoryContextIncludesTodayAndRecentPreferences(t *testing.T) {
	dir := t.TempDir()
	prefs := []string{"Quiet electronic.", "Focus means lyric-light songs."}
	store := state.NewConversationStore(dir, time.FixedZone("CST", 8*60*60), prefs)
	_ = store.AppendMessage(context.Background(), contracts.ConversationMessage{
		ID: "today-1", Date: "2026-05-08", Time: "2026-05-08T10:00:00+08:00",
		Role: "user", Kind: "chat", Text: "下午容易散。",
	})
	_ = store.AppendMessage(context.Background(), contracts.ConversationMessage{
		ID: "old-1", Date: "2026-05-07", Time: "2026-05-07T14:00:00+08:00",
		Role: "brain", Kind: "song", Text: "下午放轻一点。",
	})
	ctx, err := store.MemoryContext(context.Background(), time.Date(2026, 5, 8, 12, 0, 0, 0, time.FixedZone("CST", 8*60*60)), 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(ctx.Today) != 1 || ctx.Today[0].Text != "下午容易散。" {
		t.Fatalf("today = %#v", ctx.Today)
	}
	if len(ctx.Recent) != 1 || ctx.Recent[0].Date != "2026-05-07" {
		t.Fatalf("recent = %#v", ctx.Recent)
	}
	if len(ctx.Preferences) != 2 {
		t.Fatalf("preferences = %#v", ctx.Preferences)
	}
}

func TestConversationStoreClaimSlotIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	store := state.NewConversationStore(dir, time.FixedZone("CST", 8*60*60), nil)
	claimed, err := store.ClaimSlot(context.Background(), "2026-05-08", "2026-05-08:song:14:00")
	if err != nil || !claimed {
		t.Fatalf("first claim = %v %v", claimed, err)
	}
	claimed, err = store.ClaimSlot(context.Background(), "2026-05-08", "2026-05-08:song:14:00")
	if err != nil || claimed {
		t.Fatalf("second claim = %v %v", claimed, err)
	}
}
```

- [ ] **Step 2: Run tests to verify red**

Run: `GOTOOLCHAIN=local /Users/hrzt/code/golang/go1.24.0/bin/go test ./server/internal/state`

Expected: FAIL because `NewConversationStore`, `ConversationMessage`, `MemoryContext`, and `ClaimSlot` are undefined.

- [ ] **Step 3: Add shared contract types**

Add the shared contract types from this plan to `server/internal/contracts/contracts.go`.

- [ ] **Step 4: Implement conversation store**

Create `server/internal/state/conversation.go` with:

- `NewConversationStore(root string, loc *time.Location, preferences []string) *ConversationStore`
- `AppendMessage(ctx context.Context, msg contracts.ConversationMessage) error`
- `AppendMessages(ctx context.Context, messages []contracts.ConversationMessage) error`
- `Day(ctx context.Context, date string) (contracts.ConversationDay, error)`
- `Today(ctx context.Context, now time.Time) (contracts.ConversationDay, error)`
- `MemoryContext(ctx context.Context, now time.Time, days int) (contracts.MemoryContext, error)`
- `ClaimSlot(ctx context.Context, date string, key string) (bool, error)`

Implementation rules:

- Use one JSON file per local date.
- Use `os.ReadFile`, `os.WriteFile`, and `json.MarshalIndent`.
- Protect all file operations with a mutex.
- Do not silently replace malformed JSON.
- Sort returned messages by `time`.
- Recent summaries can be lightweight: join visible non-system messages from each previous day into a trimmed summary string.

- [ ] **Step 5: Run tests to verify green**

Run: `GOTOOLCHAIN=local /Users/hrzt/code/golang/go1.24.0/bin/go test ./server/internal/state`

Expected: PASS.

## Task 2: State HTTP API and Scheduler

**Files:**
- Modify: `server/cmd/state-service/main.go`
- Create: `server/internal/state/scheduler.go`
- Create: `server/internal/state/scheduler_test.go`

- [ ] **Step 1: Write failing scheduler tests**

Add tests for due slot generation and duplicate prevention:

```go
func TestSchedulerGeneratesDueMorningMessagesOnce(t *testing.T) {
	dir := t.TempDir()
	loc := time.FixedZone("CST", 8*60*60)
	store := state.NewConversationStore(dir, loc, []string{"Quiet electronic."})
	generator := state.StaticGenerator{}
	scheduler := state.NewScheduler(store, generator, loc)
	now := time.Date(2026, 5, 8, 7, 3, 0, 0, loc)
	if err := scheduler.Tick(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if err := scheduler.Tick(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	day, err := store.Day(context.Background(), "2026-05-08")
	if err != nil {
		t.Fatal(err)
	}
	if len(day.Messages) != 2 {
		t.Fatalf("expected weather and song once, got %#v", day.Messages)
	}
}

func TestSchedulerGeneratesTomorrowWeatherAtNinePM(t *testing.T) {
	dir := t.TempDir()
	loc := time.FixedZone("CST", 8*60*60)
	store := state.NewConversationStore(dir, loc, nil)
	scheduler := state.NewScheduler(store, state.StaticGenerator{}, loc)
	if err := scheduler.Tick(context.Background(), time.Date(2026, 5, 8, 21, 1, 0, 0, loc)); err != nil {
		t.Fatal(err)
	}
	day, _ := store.Day(context.Background(), "2026-05-08")
	if len(day.Messages) != 1 || day.Messages[0].Kind != "weather_tomorrow" {
		t.Fatalf("messages = %#v", day.Messages)
	}
}
```

- [ ] **Step 2: Run tests to verify red**

Run: `GOTOOLCHAIN=local /Users/hrzt/code/golang/go1.24.0/bin/go test ./server/internal/state`

Expected: FAIL because scheduler types are undefined.

- [ ] **Step 3: Implement scheduler**

Create scheduler with:

- `type MessageGenerator interface { Generate(ctx context.Context, kind string, slot string, now time.Time) (contracts.ConversationMessage, error) }`
- `type StaticGenerator struct{}`
- `func (StaticGenerator) Generate(...)` returning conversational fallback text.
- `func NewScheduler(store *ConversationStore, generator MessageGenerator, loc *time.Location) Scheduler`
- `func (s Scheduler) Tick(ctx context.Context, now time.Time) error`
- `func (s Scheduler) Start(ctx context.Context, interval time.Duration)`

Slots:

- `07:00`: `weather_today` and `song`
- `11:30`: `song`
- `14:00`: `song`
- `18:30`: `song`
- `21:00`: `weather_tomorrow`
- `21:30`: `song`

- [ ] **Step 4: Add state HTTP endpoints**

Modify `server/cmd/state-service/main.go`:

- Create `ConversationStore` with `STATE_CONVERSATION_DIR`, default `server/data/conversations`.
- Keep old `Store` for compatibility, but route new conversation endpoints to `ConversationStore`.
- Add `GET /conversations/today`.
- Add `GET /conversations/day?date=YYYY-MM-DD`.
- Add `POST /conversations/messages`.
- Add `POST /conversations/messages/batch`.
- Add `GET /memory/context?days=7`.
- Start scheduler unless `STATE_SCHEDULER_ENABLED=false`.

- [ ] **Step 5: Run state tests**

Run: `GOTOOLCHAIN=local /Users/hrzt/code/golang/go1.24.0/bin/go test ./server/internal/state`

Expected: PASS.

## Task 3: Gateway Chat Persistence and Memory Context

**Files:**
- Modify: `server/cmd/gateway-service/main.go`
- Modify: `server/internal/planner/planner.go`
- Modify: `server/internal/planner/planner_test.go`

- [ ] **Step 1: Write failing planner test for human memory context**

Add:

```go
func TestBuildChatResponseUsesMemoryContextForHumanReply(t *testing.T) {
	profile := contracts.Profile{Summary: "Quiet electronic."}
	memory := contracts.MemoryContext{
		Today: []contracts.ConversationMessage{{Role: "user", Kind: "chat", Text: "下午容易散。"}},
		Preferences: []string{"Focus means lyric-light songs."},
	}
	response := BuildChatResponseWithMemory(profile, "那现在听什么？", memory, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))
	if response.Reply == "" {
		t.Fatal("expected reply")
	}
	if !strings.Contains(response.Reply, "下午") {
		t.Fatalf("reply should refer to memory, got %q", response.Reply)
	}
}
```

- [ ] **Step 2: Run planner test to verify red**

Run: `GOTOOLCHAIN=local /Users/hrzt/code/golang/go1.24.0/bin/go test ./server/internal/planner`

Expected: FAIL because `BuildChatResponseWithMemory` does not exist.

- [ ] **Step 3: Implement planner memory-aware fallback**

Add `BuildChatResponseWithMemory(profile, message, memory, now)` and `Service.BuildChatResponseWithMemory(...)`. Keep existing `BuildChatResponse` as a wrapper using an empty memory context.

Fallback reply rules:

- If current message is empty, say one warm compact line.
- If today's memory has user language, refer to the latest user message softly.
- Avoid "I heard:" template.
- Include one short next action or music-shaping sentence.

- [ ] **Step 4: Update gateway chat flow**

Modify `/api/chat`:

- Read memory context from state via `GET /memory/context?days=7`.
- Persist user message to state as `role=user`, `kind=chat`.
- Ask planner with `profile`, `message`, and `memory`.
- Persist Brain reply as `role=brain`, `kind=chat`.
- Return `contracts.ChatResponse`.

Add gateway route:

- `GET /api/chat/today` proxies `GET /conversations/today`.

- [ ] **Step 5: Run Go tests**

Run: `GOTOOLCHAIN=local /Users/hrzt/code/golang/go1.24.0/bin/go test ./server/...`

Expected: PASS.

## Task 4: Frontend Persistent Brain Thread

**Files:**
- Modify: `frontend/src/services/chatApi.js`
- Modify: `frontend/src/main.js`
- Modify: `frontend/tests/chatApi.test.js`

- [ ] **Step 1: Write failing chat API tests**

Add tests:

```js
test('loadBrainChatHistory reads today conversation from gateway', async () => {
  const result = await loadBrainChatHistory({
    fetchImpl: async (url) => {
      assert.equal(url, 'http://localhost:8080/api/chat/today');
      return {
        ok: true,
        json: async () => ({ messages: [{ id: 'm1', role: 'brain', kind: 'song', text: '放一首轻的。' }] }),
      };
    },
  });
  assert.equal(result.messages[0].text, '放一首轻的。');
});

test('normalizeBrainMessage maps roles to existing speaker labels', () => {
  assert.deepEqual(normalizeBrainMessage({ role: 'user', text: 'hi' }).who, 'You');
  assert.deepEqual(normalizeBrainMessage({ role: 'brain', text: 'hi' }).who, 'Brain');
});
```

- [ ] **Step 2: Run frontend tests to verify red**

Run: `npm --prefix frontend test`

Expected: FAIL because `loadBrainChatHistory` and `normalizeBrainMessage` are undefined.

- [ ] **Step 3: Implement chat API helpers**

In `frontend/src/services/chatApi.js`, add:

- `loadBrainChatHistory({ gatewayUrl, fetchImpl })`
- `normalizeBrainMessage(message)`
- Keep `loadBrainChat` existing behavior.

`loadBrainChatHistory` returns `{ messages: [] }` on failure.

- [ ] **Step 4: Update Brain panel loading and polling**

In `frontend/src/main.js`:

- Import `loadBrainChatHistory` and `normalizeBrainMessage`.
- Replace initial hardcoded Brain messages with `refreshBrainHistory()`.
- If server history is empty, use the existing `createBrainMessages` as local unsaved welcome.
- Start `setInterval(refreshBrainHistory, 30000)`.
- Keep optimistic sending, then call `refreshBrainHistory()` after `/api/chat` returns.
- Render message `kind` as a class, for example `brain-message kind-song`.

- [ ] **Step 5: Run frontend tests**

Run: `npm --prefix frontend test`

Expected: PASS.

## Task 5: Integration Verification

**Files:**
- No new files unless a worker reports a necessary test-only fixture.

- [ ] **Step 1: Run all tests**

Run:

```bash
GOTOOLCHAIN=local /Users/hrzt/code/golang/go1.24.0/bin/go test ./server/...
npm --prefix frontend test
```

Expected: PASS for both.

- [ ] **Step 2: Start services**

Run:

```bash
./scripts/dev-services.sh
```

Expected: gateway, profile, planner, and state services start. If required API keys are absent, fallback messages still work.

- [ ] **Step 3: Smoke test APIs**

Run:

```bash
curl -s http://localhost:8080/api/chat/today
curl -s -X POST http://localhost:8080/api/chat -H 'Content-Type: application/json' -d '{"message":"今天下午有点散，帮我轻一点。"}'
curl -s http://localhost:8080/api/chat/today
```

Expected: first response has a `messages` array, POST returns a Brain reply, final response contains both user and Brain messages.
