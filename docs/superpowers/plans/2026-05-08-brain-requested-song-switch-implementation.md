# Brain Requested Song Switch Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Allow Brain to switch the active player to a user-requested song.

**Architecture:** Reuse `recommend_song` with optional `query/title/artist` params. The frontend action executor resolves those params through existing gateway music endpoints, then calls a new `player.loadTrack(track, { autoplay: true })` API and updates the visible track metadata.

**Tech Stack:** Browser JavaScript modules, Node test runner, Go planner/brain packages.

---

### Task 1: Player Track Replacement

**Files:**
- Modify: `frontend/src/components/player.js`
- Modify: `frontend/tests/player.test.js`

- [ ] Write a failing test proving `loadTrack` replaces the audio `src`, resets time, updates duration, and autoplays when requested.
- [ ] Implement `loadTrack(track, options)` in `createPlayer`.
- [ ] Run `node --test frontend/tests/player.test.js`.

### Task 2: Requested Song Resolver

**Files:**
- Modify: `frontend/src/services/music.js`
- Modify: `frontend/tests/music.test.js`

- [ ] Write a failing test for resolving a requested song through `/api/music/search` and `/api/music/play-url`.
- [ ] Implement `resolveRequestedTrack`.
- [ ] Run `node --test frontend/tests/music.test.js`.

### Task 3: Brain Action Execution

**Files:**
- Modify: `frontend/src/services/brainActions.js`
- Modify: `frontend/tests/brainActions.test.js`

- [ ] Write a failing async test proving `recommend_song` with `query` searches, switches to music, calls `player.loadTrack`, and announces the found song.
- [ ] Make `executeBrainActions` async-aware and handle requested-song params.
- [ ] Preserve existing mood fallback behavior.
- [ ] Run `node --test frontend/tests/brainActions.test.js`.

### Task 4: Wire UI Updates

**Files:**
- Modify: `frontend/src/main.js`

- [ ] Pass `resolveRequestedTrack` and an `onTrackChange` callback into the action executor.
- [ ] On track change, update `track`, title, artist, scrubber max, transcript turns, lyric peek turns, and music list current track.

### Task 5: Brain Prompt and Fallback Rules

**Files:**
- Modify: `server/internal/brain/openai.go`
- Modify: `server/internal/brain/openai_test.go`
- Modify: `server/internal/planner/planner.go`
- Modify: `server/internal/planner/planner_test.go`

- [ ] Add prompt guidance that named song requests should use `recommend_song` with `query/title/artist`.
- [ ] Add fallback parser support for simple requests like `播放七里香` and `我想听周杰伦的晴天`.
- [ ] Run focused Go tests.

### Task 6: Verification

- [ ] Run `npm test` in `frontend`.
- [ ] Run `go test ./... -count=1` in `server`.
