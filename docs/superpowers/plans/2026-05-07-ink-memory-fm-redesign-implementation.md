# Ink Memory FM Redesign Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Convert Memory FM from a neon late-night radio UI into a restrained ink-wash, paper-card private radio experience.

**Architecture:** Keep the existing vanilla JS component structure. Update markup in `index.html`, behavior hooks in `src/main.js` and `src/components/transcript.js`, canvas rendering in `src/components/waveform.js`, and the complete visual layer in `src/styles.css`. Add `public/assets/ink-landscape.png` as the full-screen background asset.

**Tech Stack:** Static HTML, CSS, ES modules, Canvas 2D, Node test runner.

---

### Task 1: Markup and State Wiring

**Files:**
- Modify: `index.html`
- Modify: `src/main.js`

- [ ] Update fonts to include `Cormorant Garamond` and `Noto Serif SC`.
- [ ] Move the frequency/time row inside the card top area.
- [ ] Replace the avatar console structure with a title inscription area: frequency, clock, `Memory FM`, and `Mira · <status>`.
- [ ] Change intro text from scanning to `FM 87.6 — listening...`.
- [ ] Render episode tagline in the episode meta block.
- [ ] Remove dependency on the removed `hostAvatar` element.
- [ ] Keep playback state labels as `Ready`, `Broadcasting`, `Paused`, and `Offline`.

### Task 2: Transcript Word Glow

**Files:**
- Modify: `src/components/transcript.js`
- Create: `tests/transcript.test.js`

- [ ] Add a `.word-glow` element inside the transcript panel or scroll container API.
- [ ] On each update, find `.word.current`, calculate its center relative to the transcript panel, and update `--x`, `--y`, and `--glow-width`.
- [ ] Hide the glow on reset, when no current word exists, and after ending.
- [ ] Add a DOM-capable Node test that stubs layout rectangles and verifies glow variables move to the current word.

### Task 3: Ink Waveforms

**Files:**
- Modify: `src/components/waveform.js`

- [ ] Redraw header wave as a low continuous ink mountain line instead of vertical bars.
- [ ] Keep paused motion nearly still and playing motion subtle.
- [ ] Restyle scrubber bars through classes and inline heights so CSS can make an ink progress strip.
- [ ] Preserve pointer and keyboard seeking behavior.

### Task 4: Ink-Paper Visual System

**Files:**
- Modify: `src/styles.css`

- [ ] Replace neon atmosphere with full-screen ink landscape background, dark fog, vignette, and subtle paper grain.
- [ ] Style the main card as a 420px宣纸电台笺 with warm paper, restrained border, and deep ink shadow.
- [ ] Restyle top title area, signal dots, episode meta, transcript panel, word states, word glow, ending message, replay button, and bottom player.
- [ ] Ensure mobile card width/height stay within viewport and text does not overflow.
- [ ] Remove blue/purple neon colors and strong terminal styling.

### Task 5: Background Asset and Verification

**Files:**
- Create: `public/assets/ink-landscape.png`

- [ ] Generate or create a restrained landscape PNG with dark ink mountains, fog, paper texture, and clean center space.
- [ ] Run `npm test`.
- [ ] Serve the app locally and inspect desktop and mobile viewports.
- [ ] Fix any visual issues: overflow, unreadable future transcript, missing glow, card framing, or blank asset.
