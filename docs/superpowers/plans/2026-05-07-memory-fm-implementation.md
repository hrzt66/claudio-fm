# Memory FM Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the Memory FM static single-page radio experience from the Chinese design spec.

**Architecture:** Use a no-build static ES module app so it works in the current environment without npm. Keep core behavior in focused modules: episode data, tokenizer/timeline utilities, music resolution, transcript rendering, player state, waveform drawing, and app bootstrap.

**Tech Stack:** HTML, CSS, vanilla JavaScript ES modules, Node's built-in `node:test` runner for utility tests, browser Canvas.

---

## File Map

- `index.html`: Static app shell and module entry.
- `src/styles.css`: All layout, responsive styling, visual effects, entrance/end states.
- `src/data/episode.js`: Memory FM episode content and music fallback config.
- `src/utils/tokenize.js`: Multilingual-aware transcript tokenization.
- `src/utils/timeline.js`: Turn normalization and word timing helpers.
- `src/services/itunes.js`: JSONP iTunes Search API helper.
- `src/services/appleMusic.js`: Safe MusicKit wrapper that no-ops without a token/runtime.
- `src/services/music.js`: Apple Music -> iTunes -> static -> simulated timeline resolver.
- `src/components/transcript.js`: Transcript DOM rendering and timed highlighting.
- `src/components/player.js`: Unified playback state, audio/simulated timeline, events, seeking, ending/replay.
- `src/components/waveform.js`: Header Canvas waveform and bottom scrubber bars.
- `src/components/clock.js`: Local `HH:MM` clock.
- `src/main.js`: App composition and DOM wiring.
- `tests/tokenize.test.js`: Tokenizer behavior tests.
- `tests/timeline.test.js`: Timeline normalization and word-state tests.
- `tests/music.test.js`: Music fallback behavior tests.
- `package.json`: Scripts using direct `node`, without external dependencies.

## Task 1: Core Data And Tested Utilities

**Files:**
- Create: `package.json`
- Create: `src/data/episode.js`
- Create: `src/utils/tokenize.js`
- Create: `src/utils/timeline.js`
- Create: `tests/tokenize.test.js`
- Create: `tests/timeline.test.js`

- [ ] **Step 1: Write failing tokenizer tests**

```js
import test from 'node:test';
import assert from 'node:assert/strict';
import { tokenizeText } from '../src/utils/tokenize.js';

test('tokenizeText keeps English words and spaces as separate render tokens', () => {
  const tokens = tokenizeText('It is 2:17 in the morning.');
  assert.deepEqual(tokens.map((token) => token.text), ['It', ' ', 'is', ' ', '2:17', ' ', 'in', ' ', 'the', ' ', 'morning.']);
  assert.equal(tokens.filter((token) => !token.space).length, 6);
});

test('tokenizeText honors slash markers for manual mixed-language segmentation', () => {
  const tokens = tokenizeText('今晚的信号 / is for / you');
  assert.deepEqual(tokens.filter((token) => !token.space).map((token) => token.text), ['今晚的信号', 'is for', 'you']);
});
```

- [ ] **Step 2: Run tokenizer tests and verify RED**

Run: `/Users/hrzt/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin/node --test tests/tokenize.test.js`

Expected: FAIL because `src/utils/tokenize.js` does not exist.

- [ ] **Step 3: Implement tokenizer and package metadata**

```js
export function tokenizeText(text) {
  if (!text) return [];

  if (text.includes('/')) {
    return text
      .split('/')
      .map((part) => part.trim())
      .filter(Boolean)
      .flatMap((part, index) => (index === 0 ? [{ text: part, space: false }] : [{ text: ' ', space: true }, { text: part, space: false }]));
  }

  return text.split(/(\s+)/).filter((part) => part.length > 0).map((part) => ({
    text: part,
    space: part.trim().length === 0,
  }));
}
```

```json
{
  "name": "memory-fm",
  "version": "1.0.0",
  "type": "module",
  "private": true,
  "scripts": {
    "test": "node --test",
    "serve": "node ./scripts/serve.mjs"
  }
}
```

- [ ] **Step 4: Run tokenizer tests and verify GREEN**

Run: `/Users/hrzt/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin/node --test tests/tokenize.test.js`

Expected: PASS.

- [ ] **Step 5: Write failing timeline tests**

```js
import test from 'node:test';
import assert from 'node:assert/strict';
import { buildTimedTurns, getPlaybackPosition } from '../src/utils/timeline.js';

const turns = [
  { who: 'Mira', start: 0, end: 4, text: 'It is 2:17 in the morning.' },
  { who: 'Mira', start: 4, end: 9, text: 'This is Memory FM.' },
];

test('buildTimedTurns assigns word timings inside each turn', () => {
  const timed = buildTimedTurns(turns, 12);
  assert.equal(timed[0].end, 4);
  assert.equal(timed[0].words.filter((word) => !word.space).length, 6);
  assert.equal(timed[0].words.find((word) => word.text === 'It').start, 0);
  assert.ok(timed[0].words.find((word) => word.text === 'morning.').end <= 4);
});

test('getPlaybackPosition returns current turn and word indexes', () => {
  const timed = buildTimedTurns(turns, 12);
  assert.deepEqual(getPlaybackPosition(timed, 4.5), { turnIndex: 1, wordIndex: 0 });
});
```

- [ ] **Step 6: Run timeline tests and verify RED**

Run: `/Users/hrzt/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin/node --test tests/timeline.test.js`

Expected: FAIL because `src/utils/timeline.js` does not exist.

- [ ] **Step 7: Implement timeline helpers and episode data**

```js
import { tokenizeText } from './tokenize.js';

export function buildTimedTurns(turns, duration) {
  return turns.map((turn, index) => {
    const end = Math.min(turn.end ?? turns[index + 1]?.start ?? duration, duration);
    const tokens = tokenizeText(turn.text);
    const wordCount = tokens.filter((token) => !token.space).length || 1;
    const perWord = Math.max(0.01, (end - turn.start) / wordCount);
    let wordIndex = 0;
    const words = tokens.map((token) => {
      if (token.space) return token;
      const start = turn.start + wordIndex * perWord;
      wordIndex += 1;
      return { ...token, start, end: Math.min(start + perWord, end) };
    });
    return { ...turn, end, words };
  });
}

export function getPlaybackPosition(timedTurns, currentTime) {
  const turnIndex = timedTurns.findIndex((turn) => currentTime >= turn.start && currentTime < turn.end);
  if (turnIndex === -1) return { turnIndex: -1, wordIndex: -1 };
  const wordIndex = timedTurns[turnIndex].words.filter((word) => !word.space).findIndex((word) => currentTime >= word.start && currentTime < word.end);
  return { turnIndex, wordIndex };
}

export function clampTime(value, duration) {
  return Math.max(0, Math.min(duration, value));
}
```

Create `src/data/episode.js` with the Memory FM content from the spec.

- [ ] **Step 8: Run utility tests**

Run: `/Users/hrzt/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin/node --test tests/tokenize.test.js tests/timeline.test.js`

Expected: PASS.

## Task 2: Music Fallback Services

**Files:**
- Create: `src/services/itunes.js`
- Create: `src/services/appleMusic.js`
- Create: `src/services/music.js`
- Create: `tests/music.test.js`

- [ ] **Step 1: Write failing music tests**

```js
import test from 'node:test';
import assert from 'node:assert/strict';
import { resolveTrack } from '../src/services/music.js';

test('resolveTrack returns static track when no API source succeeds', async () => {
  const track = await resolveTrack({
    source: 'static',
    static: {
      title: 'Soft Static',
      artist: 'Demo Preview',
      previewUrl: 'https://example.com/preview.m4a',
      sourceUrl: 'https://example.com',
    },
  });
  assert.equal(track.previewUrl, 'https://example.com/preview.m4a');
  assert.equal(track.mode, 'audio');
});

test('resolveTrack returns null when no preview URL is available', async () => {
  const track = await resolveTrack({ source: 'static', static: { title: 'Soft Static', artist: 'Demo Preview', previewUrl: '' } });
  assert.equal(track, null);
});
```

- [ ] **Step 2: Run music tests and verify RED**

Run: `/Users/hrzt/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin/node --test tests/music.test.js`

Expected: FAIL because services do not exist.

- [ ] **Step 3: Implement service modules**

Implement `fetchFromItunes(config)`, `fetchFromAppleMusic(config)`, and `resolveTrack(config)` with safe browser guards. `fetchFromAppleMusic` returns `null` when `window.MusicKit` or a developer token is missing. `resolveTrack` returns static track metadata when configured, otherwise `null`.

- [ ] **Step 4: Run music tests and all utility tests**

Run: `/Users/hrzt/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin/node --test tests/*.test.js`

Expected: PASS.

## Task 3: Static App Shell And Visual Layout

**Files:**
- Create: `index.html`
- Create: `src/styles.css`
- Create: `src/main.js`
- Create: `src/components/clock.js`

- [ ] **Step 1: Create app shell**

Build the Memory FM DOM: stage, scanning intro, top signal bar, player card, header, meta area, transcript container, bottom controls, ending overlay, and replay button.

- [ ] **Step 2: Add full visual styling**

Implement the dark stage, animated gradient atmosphere, card sizing, header console, warm body, responsive breakpoints, reduced-motion handling, and focus states.

- [ ] **Step 3: Implement local clock**

Create `createClock(element)` that writes local `HH:MM` immediately and every 30 seconds.

- [ ] **Step 4: Smoke test static page**

Run: `/Users/hrzt/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin/node --check src/main.js`

Expected: PASS with no syntax errors.

## Task 4: Transcript, Player, And Waveforms

**Files:**
- Create: `src/components/transcript.js`
- Create: `src/components/player.js`
- Create: `src/components/waveform.js`
- Modify: `src/main.js`
- Modify: `src/styles.css`

- [ ] **Step 1: Implement transcript component**

Render timed turns, update word classes on time updates, and auto-scroll active turns.

- [ ] **Step 2: Implement player component**

Create a unified playback controller that supports audio mode and simulated mode, emits `player:play`, `player:pause`, `player:timeupdate`, `player:ended`, clamps seeking, supports replay, and handles rapid clicks.

- [ ] **Step 3: Implement waveforms**

Render bottom scrubber bars with click/drag seeking and draw the header Canvas waveform with device-pixel-ratio scaling.

- [ ] **Step 4: Wire app together**

Load `episode`, resolve track, initialize transcript/player/waveforms/clock, bind play/pause, replay, keyboard shortcuts, and status text.

- [ ] **Step 5: Run tests and syntax checks**

Run: `/Users/hrzt/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin/node --test tests/*.test.js`

Run: `/Users/hrzt/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin/node --check src/main.js`

Expected: PASS.

## Task 5: Local Preview And Browser Verification

**Files:**
- Create: `scripts/serve.mjs`
- Modify: any UI files needed from verification findings.

- [ ] **Step 1: Implement no-dependency static server**

Create a small Node HTTP server serving files from the project root with correct MIME types and an available port.

- [ ] **Step 2: Start preview server**

Run: `/Users/hrzt/.cache/codex-runtimes/codex-primary-runtime/dependencies/node/bin/node scripts/serve.mjs 4173`

Expected: Server prints `http://localhost:4173`.

- [ ] **Step 3: Verify in browser**

Open `http://localhost:4173`, inspect desktop screenshot, click play, confirm transcript highlight/progress/waveform move, click replay after end if practical.

- [ ] **Step 4: Verify mobile viewport**

Use browser screenshot or responsive sizing to confirm card fits mobile width/height and text does not overlap.

- [ ] **Step 5: Final verification**

Run all tests and syntax checks again. Expected: all PASS.
