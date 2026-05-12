# QQ Music Lyrics Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Load a public QQ Music playlist track, fetch its timed lyrics, and drive the existing Memory FM transcript UI from that lyric timeline.

**Architecture:** Add a focused QQ Music service for JSONP network calls and pure data parsing helpers. Extend the existing music resolver to add a `qqMusic` source that returns metadata, optional iTunes preview audio, lyrics, and lyric-derived duration while preserving current static fallback behavior.

**Tech Stack:** Static ES modules, browser JSONP, Node `node:test`, existing iTunes JSONP helper, existing player/transcript/scrubber components.

---

## File Structure

- Create `src/services/qqMusic.js`: QQ Music JSONP helpers, playlist normalization, track selection, LRC parsing, and high-level QQ track resolver.
- Modify `src/services/music.js`: Add the QQ Music source before Apple Music/iTunes/static fallback.
- Modify `src/services/itunes.js`: Allow callers to pass a direct `searchTerm` built from QQ metadata.
- Modify `src/data/episode.js`: Configure the public QQ Music playlist as the primary source.
- Modify `src/main.js`: Use resolved lyric turns and duration when available.
- Modify `tests/music.test.js`: Add resolver fallback coverage for failed QQ Music source.
- Create `tests/qqMusic.test.js`: Cover pure QQ playlist and lyric parsing helpers.

## Task 1: QQ Music Pure Helpers

**Files:**
- Create: `src/services/qqMusic.js`
- Create: `tests/qqMusic.test.js`

- [ ] **Step 1: Write failing tests for playlist normalization and LRC parsing**

```js
import test from 'node:test';
import assert from 'node:assert/strict';
import {
  normalizeQqTrack,
  parseLrc,
  selectQqTrack,
} from '../src/services/qqMusic.js';

const playlist = {
  cdlist: [
    {
      songlist: [
        {
          songname: '没了你，ta会更快乐。',
          songmid: '000Ocojf0Th77h',
          albumname: '走心短句 | 不想哭 眼泪却藏不住',
          albummid: '002HT9uo0Oub4R',
          singer: [{ name: '胡姗姗' }],
        },
      ],
    },
  ],
};

test('normalizeQqTrack extracts display metadata and source links', () => {
  const track = normalizeQqTrack(playlist.cdlist[0].songlist[0]);

  assert.equal(track.title, '没了你，ta会更快乐。');
  assert.equal(track.artist, '胡姗姗');
  assert.equal(track.songmid, '000Ocojf0Th77h');
  assert.equal(track.album, '走心短句 | 不想哭 眼泪却藏不住');
  assert.equal(track.coverUrl, 'https://y.gtimg.cn/music/photo_new/T002R300x300M000002HT9uo0Oub4R.jpg');
  assert.equal(track.sourceUrl, 'https://y.qq.com/n/ryqq/songDetail/000Ocojf0Th77h');
});

test('selectQqTrack falls back to the first song for invalid indexes', () => {
  const track = selectQqTrack(playlist, { trackIndex: 99 });

  assert.equal(track.title, '没了你，ta会更快乐。');
});

test('parseLrc ignores metadata and calculates lyric line timings', () => {
  const turns = parseLrc('[ti:demo]\\n[00:03.98]我想了一晚上\\n[00:06.76]可能真的是我做错了\\n[00:10.27]');

  assert.deepEqual(turns, [
    { start: 3.98, end: 6.76, text: '我想了一晚上' },
    { start: 6.76, end: 10.27, text: '可能真的是我做错了' },
  ]);
});
```

- [ ] **Step 2: Run tests to verify RED**

Run: `node --test tests/qqMusic.test.js`

Expected: FAIL with module not found or missing exports from `src/services/qqMusic.js`.

- [ ] **Step 3: Implement pure helpers**

Implement `normalizeQqTrack(song)`, `selectQqTrack(playlist, config)`, `parseLrc(lrcText)`, and an internal timestamp parser in `src/services/qqMusic.js`.

- [ ] **Step 4: Run tests to verify GREEN**

Run: `node --test tests/qqMusic.test.js`

Expected: PASS.

## Task 2: QQ Music Browser JSONP and Resolver

**Files:**
- Modify: `src/services/qqMusic.js`
- Modify: `tests/qqMusic.test.js`

- [ ] **Step 1: Write failing tests for QQ track resolution from injected loaders**

Add tests showing `resolveQqMusicTrack(config, loaders)` combines selected metadata and parsed lyrics, and returns `null` when playlist loading fails.

- [ ] **Step 2: Run tests to verify RED**

Run: `node --test tests/qqMusic.test.js`

Expected: FAIL because `resolveQqMusicTrack` is not implemented.

- [ ] **Step 3: Implement JSONP helpers and high-level resolver**

Add `jsonp(url, callbackParam)`, `fetchQqPlaylist(config)`, `fetchQqLyrics(songmid)`, and `resolveQqMusicTrack(config, loaders)` to `src/services/qqMusic.js`. Keep DOM-dependent JSONP guarded so Node tests can inject loaders.

- [ ] **Step 4: Run tests to verify GREEN**

Run: `node --test tests/qqMusic.test.js`

Expected: PASS.

## Task 3: Music Resolver Integration

**Files:**
- Modify: `src/services/music.js`
- Modify: `src/services/itunes.js`
- Modify: `tests/music.test.js`

- [ ] **Step 1: Write failing music resolver test**

Add a test that `resolveTrack({ source: 'qqMusic', qqMusic: { playlistId: '' }, static: { ... } })` falls back to static when QQ returns no usable track. Existing static behavior should keep passing.

- [ ] **Step 2: Run tests to verify RED**

Run: `node --test tests/music.test.js`

Expected: FAIL until the QQ branch is wired, or pass only if fallback remains unchanged. If it passes immediately, add a direct injectable resolver seam test before implementing production behavior.

- [ ] **Step 3: Implement QQ branch**

Import `resolveQqMusicTrack` in `src/services/music.js`. When `config.source === 'qqMusic'`, resolve QQ metadata and lyrics, optionally call `fetchFromItunes` using `title artist`, and return QQ metadata with `previewUrl` from iTunes when available.

- [ ] **Step 4: Run tests to verify GREEN**

Run: `node --test tests/music.test.js tests/qqMusic.test.js`

Expected: PASS.

## Task 4: App Data and Runtime Wiring

**Files:**
- Modify: `src/data/episode.js`
- Modify: `src/main.js`

- [ ] **Step 1: Update episode config**

Set `episode.music.source` to `qqMusic` and configure `playlistId: '8689053633'`, `trackIndex: 0`, and `matchWithItunes: true`.

- [ ] **Step 2: Wire resolved lyrics and duration into app bootstrap**

In `src/main.js`, compute `turns` and `duration` after `resolveTrack`. Use `track.lyrics` when present and use `track.duration` for player/scrubber max.

- [ ] **Step 3: Run full automated tests**

Run: `npm test`

Expected: PASS.

## Task 5: Manual Browser Verification

**Files:**
- No source edits expected.

- [ ] **Step 1: Start local server**

Run: `npm run serve`

Expected: server prints a localhost URL.

- [ ] **Step 2: Open the app and inspect behavior**

Open the URL in a browser. Confirm that the page loads, the track title changes to the QQ Music selected track, and the transcript shows Chinese lyric lines instead of the original English episode when QQ Music is reachable.

- [ ] **Step 3: Stop the local server**

Terminate the server session after verification.

## Self-Review

- Spec coverage: The plan covers QQ playlist loading, lyric loading, transcript replacement, duration replacement, iTunes preview fallback, static fallback, and tests for pure parsing helpers.
- Placeholder scan: No placeholder implementation steps remain.
- Type consistency: The plan uses `lyrics` as an array of transcript turns, `duration` as seconds, `playlistId`, `trackIndex`, and `matchWithItunes` consistently.
