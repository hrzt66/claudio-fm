# AI Radio Music Agent Brain Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make Brain's OpenAI chat planner behave like Claudio FM's private AI radio music agent while preserving the existing JSON action contract.

**Architecture:** Keep all changes inside the brain planner. Tests assert the outgoing OpenAI request contains the new radio-agent identity, DJ/music-butler guidance, and structured agent behavior data.

**Tech Stack:** Go, `net/http/httptest`, standard `testing`, existing `contracts` package.

---

### Task 1: Lock Prompt Contract With Tests

**Files:**
- Modify: `server/internal/brain/openai_test.go`

- [ ] **Step 1: Write the failing test**

Add assertions to `TestOpenAIPlannerPlansChatReplyAndActions`:

```go
	if !strings.Contains(captured.Messages[0].Content, "AI radio music agent") {
		t.Fatalf("System prompt did not identify Brain as radio music agent: %q", captured.Messages[0].Content)
	}
	if !strings.Contains(captured.Messages[0].Content, "private DJ") {
		t.Fatalf("System prompt did not include private DJ guidance: %q", captured.Messages[0].Content)
	}
	if !strings.Contains(captured.Messages[0].Content, "music butler") {
		t.Fatalf("System prompt did not include music butler guidance: %q", captured.Messages[0].Content)
	}
	if !strings.Contains(captured.Messages[1].Content, `"agentBehavior"`) {
		t.Fatalf("User prompt did not include agent behavior data: %q", captured.Messages[1].Content)
	}
	if !strings.Contains(captured.Messages[1].Content, "recommend_song when the user describes mood") {
		t.Fatalf("User prompt did not include recommendation policy: %q", captured.Messages[1].Content)
	}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `go test ./internal/brain -run TestOpenAIPlannerPlansChatReplyAndActions -count=1`

Expected: FAIL because the current system prompt says `personal ChatGPT controller` and the user prompt has no `agentBehavior` object.

### Task 2: Implement Radio Agent Prompt

**Files:**
- Modify: `server/internal/brain/openai.go`

- [ ] **Step 1: Add speech style helper**

Add a helper near `chatControlSystemPrompt()`:

```go
func radioAgentSpeechStylePrompt() string {
	return strings.Join([]string{
		"Voice: private DJ plus music butler.",
		"Keep replies short, natural, and radio-like.",
		"Use light DJ transitions when recommending or changing music.",
		"Explain why a song fits this moment in one compact phrase.",
		"Use memory softly; do not say based on your data or according to history.",
		"Do not sound like a system assistant reporting command execution.",
	}, "\n")
}
```

- [ ] **Step 2: Replace system prompt identity and policy**

Change `chatControlSystemPrompt()` to identify Brain as Claudio FM's AI radio music agent, include `radioAgentSpeechStylePrompt()`, and preserve strict JSON/action schema guidance.

- [ ] **Step 3: Add structured user behavior data**

In `chatControlUserPrompt()`, add:

```go
		"agentBehavior": map[string]any{
			"identity": "Claudio FM personal AI radio music agent",
			"mode":     "private DJ plus music butler",
			"actionPolicy": []string{
				"use recommend_song when the user describes mood, time, energy, focus, restlessness, tiredness, or a listening scene",
				"use switch_mode=music when the user asks to hear music or move to the music surface",
				"use playback actions directly for play, pause, and replay requests",
				"use remember_preference when the user states a durable listening preference",
				"return an empty actions array for ordinary conversation",
			},
		},
```

- [ ] **Step 4: Run focused test to verify it passes**

Run: `go test ./internal/brain -run TestOpenAIPlannerPlansChatReplyAndActions -count=1`

Expected: PASS.

### Task 3: Regression Verification

**Files:**
- Verify: `server/internal/brain/openai.go`
- Verify: `server/internal/brain/openai_test.go`

- [ ] **Step 1: Run all brain package tests**

Run: `go test ./internal/brain -count=1`

Expected: PASS.

- [ ] **Step 2: Run wider server tests**

Run: `go test ./... -count=1`

Expected: PASS or report unrelated pre-existing failures with exact package and message.
