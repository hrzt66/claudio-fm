# Paper Broadcast Slip Redesign Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Restyle the Memory FM card middle section so it reads as a quiet paper broadcast slip instead of a modern UI panel, while preserving transcript playback behavior and adding an optional low-contrast paper texture asset.

**Architecture:** Keep the existing HTML structure mostly intact, with small markup additions for a paper texture layer and lighter metadata rhythm. Move the visual change into `src/styles.css`, keep transcript behavior in `src/components/transcript.js`, and protect the redesign with targeted style and transcript tests.

**Tech Stack:** Vanilla HTML, CSS, ES modules, Node test runner

---

### Task 1: Protect the redesign with failing tests

**Files:**
- Modify: `tests/styles.test.js`
- Modify: `tests/transcript.test.js`
- Test: `tests/styles.test.js`
- Test: `tests/transcript.test.js`

- [ ] **Step 1: Write the failing style assertions**

```js
test('transcript panel uses paper texture instead of glassmorphism', () => {
  assert.match(styles, /\.transcript-panel\s*\{/);
  assert.doesNotMatch(styles, /backdrop-filter:\s*blur\(10px\)/);
  assert.match(styles, /background:\s*linear-gradient\(180deg,\s*rgba\(255,\s*252,\s*245,\s*0\.88\)/);
  assert.match(styles, /border-radius:\s*12px/);
});

test('styles include the quiet paper texture layer', () => {
  assert.match(styles, /paper-quiet-wash\.png/);
  assert.match(styles, /\.transcript-paper/);
});
```

- [ ] **Step 2: Run the style tests to verify they fail**

Run: `node --test tests/styles.test.js`
Expected: FAIL because the current CSS still contains the old glassmorphism rules and has no paper texture selector.

- [ ] **Step 3: Write the failing transcript assertion**

```js
test('createTranscript hides the glow when no current word is active', () => {
  const panel = document.createElement('div');
  panel.className = 'transcript-panel';
  panel.rect = { left: 0, top: 0, width: 320, height: 220 };

  const container = document.createElement('div');
  container.className = 'transcript-scroll';
  panel.appendChild(container);

  const transcript = createTranscript({
    container,
    turns: [{ who: 'Mira', start: 0, end: 1, text: 'ink' }],
    duration: 1,
  });

  transcript.update(1.2);

  const glow = panel.querySelector('.word-glow');
  assert.equal(glow.classList.contains('is-visible'), false);
});
```

- [ ] **Step 4: Run the transcript tests to verify they fail**

Run: `node --test tests/transcript.test.js`
Expected: FAIL if the glow stays visible after playback leaves the active word window.

- [ ] **Step 5: Commit**

```bash
git add tests/styles.test.js tests/transcript.test.js
git commit -m "test: cover paper broadcast slip redesign"
```

### Task 2: Add the paper texture asset and card markup hook

**Files:**
- Create: `public/assets/paper-quiet-wash.png`
- Modify: `index.html`
- Test: `tests/styles.test.js`

- [ ] **Step 1: Generate the paper texture asset**

Run:

```bash
python3 ~/.codex/skills/gpt-image-2-generator/scripts/generate_gpt_image_2.py \
  --prompt "极淡宣纸纹理背景，浅米色纸面，细微纤维，几乎看不见的淡墨晕染，留白充足，低对比度，没有文字，没有印章，没有图案，没有边框，适合网页 UI 背景，高清" \
  --size 1024x1024 \
  --output-dir /Users/hrzt/code/vibe\ coding/codex/claudio-fm/public/assets
```

Expected: A PNG saved in `public/assets/` that can be renamed to `paper-quiet-wash.png` if the script chooses a different default filename.

- [ ] **Step 2: Add a transcript paper layer hook in the markup**

```html
<div class="transcript-panel" id="transcriptPanel" tabindex="0" aria-label="Timed transcript">
  <div class="transcript-paper" aria-hidden="true"></div>
  <div class="transcript-scroll" id="transcriptScroll"></div>
  <div class="transcript-fade"></div>
</div>
```

- [ ] **Step 3: Run the style tests to verify the new selector still fails before CSS is updated**

Run: `node --test tests/styles.test.js`
Expected: FAIL because the CSS has not been updated yet, but the markup hook is in place.

- [ ] **Step 4: Commit**

```bash
git add index.html public/assets/paper-quiet-wash.png tests/styles.test.js
git commit -m "feat: add paper texture hook for transcript panel"
```

### Task 3: Restyle the middle section as a paper broadcast slip

**Files:**
- Modify: `src/styles.css`
- Modify: `index.html`
- Test: `tests/styles.test.js`

- [ ] **Step 1: Write the minimal markup adjustment for the metadata rhythm**

```html
<div class="episode-meta">
  <p class="meta-kicker">Private broadcast</p>
  <h1 id="episodeTitle">Pilot Episode: 02:17</h1>
  <p class="track-line">
    <span id="trackTitle">Soft Static</span>
    <span class="track-separator" aria-hidden="true">·</span>
    <span id="trackArtist">Demo Preview</span>
  </p>
  <p id="tagline" class="track-tagline">For the person who stayed awake a little longer than planned.</p>
</div>
```

- [ ] **Step 2: Update the CSS to remove the control-panel feel**

```css
.episode-meta {
  gap: 10px;
  padding: 2px 6px 14px;
}

.meta-kicker {
  color: rgba(82, 74, 61, 0.72);
  font-family: "Space Mono", ui-monospace, monospace;
  font-size: 10px;
  letter-spacing: 0.14em;
  text-transform: uppercase;
}

.track-line {
  margin: 2px 0 0;
  color: rgba(72, 64, 53, 0.76);
  font-size: 12px;
}

.transcript-panel {
  border-radius: 12px;
  border: 1px solid rgba(110, 95, 72, 0.14);
  background: linear-gradient(180deg, rgba(255, 252, 245, 0.88), rgba(245, 236, 220, 0.76));
  box-shadow: inset 0 1px 0 rgba(255, 255, 255, 0.38), inset 0 -14px 20px rgba(43, 41, 34, 0.035);
}

.transcript-paper {
  position: absolute;
  inset: 0;
  background:
    linear-gradient(180deg, rgba(255, 255, 255, 0.18), rgba(255, 255, 255, 0)),
    url("/public/assets/paper-quiet-wash.png") center / cover no-repeat;
  opacity: 0.14;
  pointer-events: none;
}
```

- [ ] **Step 3: Run the focused style tests to verify they pass**

Run: `node --test tests/styles.test.js`
Expected: PASS with the new paper treatment and selector coverage.

- [ ] **Step 4: Refine the rest of the player bar styling while keeping tests green**

```css
.player-bar {
  gap: 10px;
  padding-top: 12px;
}

.scrubber {
  height: 28px;
}

.play-btn {
  width: 38px;
  height: 38px;
  box-shadow: 0 5px 14px rgba(43, 41, 34, 0.18);
}
```

- [ ] **Step 5: Commit**

```bash
git add index.html src/styles.css tests/styles.test.js
git commit -m "feat: restyle middle section as paper broadcast slip"
```

### Task 4: Tune transcript glow behavior to stay quiet and correct

**Files:**
- Modify: `src/components/transcript.js`
- Modify: `src/styles.css`
- Test: `tests/transcript.test.js`

- [ ] **Step 1: Implement the minimal glow reset behavior**

```js
if (!current) {
  glow.classList.remove('is-visible');
  glow.style.setProperty('--glow-width', '0px');
  return;
}
```

- [ ] **Step 2: Reduce the glow styling to match the paper treatment**

```css
.word-glow {
  height: 22px;
  background: radial-gradient(
    ellipse,
    rgba(144, 183, 152, 0.26),
    rgba(201, 168, 106, 0.14) 48%,
    transparent 72%
  );
  filter: blur(5px);
}

.word-glow.is-visible {
  opacity: 0.68;
}
```

- [ ] **Step 3: Run the transcript tests to verify they pass**

Run: `node --test tests/transcript.test.js`
Expected: PASS with both positioning and hide-after-playback behavior covered.

- [ ] **Step 4: Commit**

```bash
git add src/components/transcript.js src/styles.css tests/transcript.test.js
git commit -m "fix: soften transcript glow behavior"
```

### Task 5: Verify the full redesign

**Files:**
- Modify: `src/styles.css`
- Modify: `index.html`
- Modify: `src/components/transcript.js`
- Modify: `tests/styles.test.js`
- Modify: `tests/transcript.test.js`

- [ ] **Step 1: Run the full test suite**

Run: `npm test`
Expected: PASS with all project tests green.

- [ ] **Step 2: Run the local preview server**

Run: `npm run serve`
Expected: A local URL printed for manual inspection of the redesigned middle section.

- [ ] **Step 3: Check mobile-safe layout manually**

Verify:

```txt
- episode title stays readable
- track line does not wrap awkwardly over the player controls
- transcript panel still reads like paper instead of a boxed widget
```

- [ ] **Step 4: Commit**

```bash
git add index.html src/styles.css src/components/transcript.js tests/styles.test.js tests/transcript.test.js public/assets/paper-quiet-wash.png
git commit -m "feat: complete paper broadcast slip redesign"
```
