# Memory FM Design Spec

## Overview

Memory FM is a static single-page web experience inspired by `https://mmguo.dev/claudio-fm/`.

The project should feel like a private AI radio station rather than a normal music player. A visitor opens the page and sees an AI DJ broadcasting a short, intimate episode. The AI host introduces a mood, a memory, or a late-night scene, then a preview track plays while the transcript highlights word by word.

The first version is a polished static demo. It should run entirely in the browser and be deployable as a static site.

## Product Concept

**Memory FM: a private AI radio station for one listener.**

The v1 episode theme is:

> 02:17, for the person who stayed awake a little longer than planned.

The page should communicate that the listener has tuned into a small, private broadcast. The AI DJ is not a generic assistant. It is a host with taste, timing, and a quiet personality.

### Mira

Mira is Memory FM's first host. She is not a voice assistant like Siri, nor an enthusiastic podcast host. She is more like a friend who is still awake at 2 AM, sitting across the room, not in a hurry to say anything — but when she speaks, you know she is there.

**Voice quality**: Low, steady, not artificially deep but naturally slow. Like speaking in a quiet room at 2 AM — no need to raise your voice because nothing else is competing for attention.

**Language style**: Short, concrete, full of silence. She would never say "I hope you have a wonderful night." She would say "Tonight's signal is for the part of you that stayed awake a little longer than planned." She speaks in images, not adjectives.

**Sense of rhythm**: She knows when to pause. After finishing a sentence, she leaves a beat before the next one, giving the listener time to follow along internally. These silences are not awkward — they are breathing.

**Relationship with the listener**: She doesn't know you, but she understands your current state. She doesn't try to heal you, educate you, or make you better. She is just here, keeping you company for a while. This is "companionship without the obligation to respond."

**Core principle**: Mira never preaches, never gives motivational platitudes, never pretends to know your whole story. She just says a few right things at the right time, then gives the quiet back to you.

## Reference Relationship

The project should borrow the interaction model and overall page silhouette from Claudio FM:

- Full-screen animated atmospheric background.
- Centered mobile-player style card.
- Dark header with AI host identity, live status, time, and waveform.
- Light body section with episode metadata.
- Transcript panel with timed word highlighting.
- Bottom player controls with waveform-like scrubber.
- Browser-only audio and transcript logic.

The project should not copy Claudio FM's brand, exact wording, or exact visual identity. It should become its own concept: Memory FM.

## Visual Direction

The recommended visual direction is **late-night private room plus subtle future radio interface**.

The screen should feel quiet, intimate, and slightly technological. It should avoid looking like a generic SaaS dashboard, landing page, or music app clone.

### Layout

- A fixed full-screen stage fills the viewport.
- Minimal top navigation sits above the main card.
- The main card is centered both horizontally and vertically.
- The card uses a mobile aspect ratio and a strong rounded silhouette.
- The card has a dark radio-console header and a warm light content body.
- The bottom player remains attached to the card body.

### Top Navigation

The navigation bar stays minimal, never competing with the card for visual focus.

- Left: A station frequency label, formatted as `FM 87.6` (monospace font, small size, low opacity). This is not a real frequency — it is a fictional station number that adds the ritual feeling of "tuning into a channel."
- Center: Empty.
- Right: A tiny signal icon or `LIVE` label (lit when playing, dimmed when paused).

The navigation bar contains no clickable page links. Its purpose is to establish the context of "you are listening to a radio station," not to provide website navigation.

### Radio Identity Visual Language

Memory FM's visual identity must balance the intimacy of a "late-night room" with the ritual of "radio." These are not contradictory — it is like finding a small station at 2 AM: both private and possessing its own channel presence.

**Required radio elements**:

- Frequency number (`FM 87.6`): Monospace font, placed in the navigation bar or card header, like a real radio display.
- Live status indicator: A small dot + `Broadcasting` text. The dot pulses while playing, goes still and dims when paused. This is the core signal that "this is a live broadcast."
- Waveform: The Canvas header waveform is not just decoration — it is a visual metaphor for "signal in transmission."

**Elements to avoid**:

- Tuning knobs or dials — too retro, too deliberate.
- Antenna icons — too cartoonish.
- Large station logos or brand watermarks — breaks the sense of privacy.

**Overall tone**: Technology comes from clean lines and subtle light effects, not from metallic textures or neon colors. Atmosphere comes from gradients and blur, not from noise or film grain.

### Color

Suggested palette:

- Background: near-black, `#08090d`.
- Card body: warm off-white, `#f8f6f0`.
- Primary ink: almost black, `#111113`.
- Muted text: gray, `#8c8d93`.
- Live/highlight accent: mint green, `#31f0b0`.
- Secondary atmosphere: electric blue, cyan, and low-saturation warm amber.

The background should use several large blurred gradients that drift slowly. The result should feel like signal, light leakage, or a soft audio spectrum. Avoid decorative orb clutter.

### Typography

- Use a clean sans-serif for most UI text.
- Use a mono or display-style font only for the station name or signal labels.
- Keep text compact inside the card.
- Avoid oversized marketing hero type.

## Content Model

The static page is driven by one local episode configuration.

### Episode Identity

Recommended v1 content:

```txt
Station: Memory FM
Episode: Pilot Episode: 02:17
Host: Mira
Track: Soft Static — Demo Preview
```

### Transcript Sample

The first episode can use this script:

```txt
Mira · 0:00
It is 2:17 in the morning.

Mira · 0:04
This is Memory FM, broadcasting to one listener only.

Mira · 0:09
Tonight's signal is for the part of you that stayed awake a little longer than planned.

Mira · 0:17
I found something soft enough to leave the room unchanged.

Mira · 0:24
So stay with me for a minute. We do not have to explain the whole day yet.
```

The exact copy can change during implementation, but the tone should stay intimate, restrained, and radio-like.

### Script Emotional Arc

A 30-second broadcast needs emotional movement. Without it, the narration feels like a flat voiceover with no breathing room.

**0:00 – 0:04　【Anchor】**
The first line pulls the listener into a specific moment — 2:17 AM. No need to explain why this time. The time itself is the image. Tone is calm, like stating a fact.

**0:04 – 0:09　【Bridge】**
"Memory FM, broadcasting to one listener only." This breaks the fourth wall, making the listener realize "this station is broadcasting only to me." This is the source of intimacy. Tone warms slightly, but remains restrained.

**0:09 – 0:17　【Empathy】**
"Tonight's signal is for the part of you that stayed awake a little longer than planned." This is the heart of the entire monologue. It doesn't ask "why are you still awake?" — it simply says "I know you're still awake." This unspoken understanding is quieter than any comfort. Tone can slow down here, leaving a beat of silence.

**0:17 – 0:24　【Offer】**
"I found something soft enough to leave the room unchanged." This hints at the music about to play — it won't disturb you, won't change the room's atmosphere, it just comes in to keep you company. Tone returns to steady.

**0:24 – 0:32　【Let go】**
"So stay with me for a minute. We do not have to explain the whole day yet." The final line gives control back to the listener — you don't need to do anything, don't need to reflect, don't need to summarize. Just be here. After this line, leave silence. Let the music naturally become part of the room.

**Overall rhythm**: Like a complete breath — inhale (anchor), hold (empathy), exhale (let go). Don't fill every second with words. The pauses are content.

### Music & Monologue Relationship

Music is not background to the monologue, nor is it the monologue's soundtrack. Music is the third presence in the room — Mira is speaking, you are listening, and the music is also there.

**Volume relationship**:

- During monologue: Music volume drops to ~20%–30%, acting as ambient sound. It should feel like a radio playing in the distance — you know it's there, but it doesn't distract.
- Between monologue segments (before 0:00, after 0:32): Music volume returns to 100%, becoming the main presence.
- Transitions: Use 1–2 second fade in/out for volume changes. No abrupt shifts.

**Music selection principles**:

- Style: Ambient, lo-fi, light electronic, solo piano — all work. The key is "music you wouldn't tap your foot to" — low-presence music.
- Tempo: BPM 60–80, close to resting heart rate, naturally slowing the listener down.
- Mood: Not sad, not happy, not tense. Like the streetlight outside your window at 3 AM — it's just there.

**Audio format notes**:

- v1 preview audio should be 30–40 seconds, covering the full episode duration.
- If using iTunes previews, note that the first few seconds may have a fade-in that needs trimming or replacement.

## Interaction Design

The v1 site is static, but it should still feel alive.

### Entry Experience

The first moment a user opens the page should not be a fully-formed player screen. That feels too "tool-like." Memory FM should have a brief "tuning in" sequence, simulating the feeling of turning a radio dial until you find a channel.

**Suggested entry sequence (total ~1.5–2 seconds)**:

1. **0s**: The page background appears first — a near-black screen with only a few blurred gradient lights drifting slowly. No card, no text.
2. **0.3s**: A line of small text appears at the center, monospace font, low opacity, like an old radio's frequency display: `FM 87.6 — scanning...`. The text has a slight flicker.
3. **0.8s**: The frequency number stabilizes, `scanning...` fades out, replaced by `Memory FM`.
4. **1.2s**: The card transitions from blurred to sharp, from slightly scaled-down to normal size — like a radio coming into focus.
5. **1.5s**: The card is fully in place, the header waveform begins breathing, and the live status shows `Ready`. The play button waits for the user to click.

**No sound plays during the entry sequence.** The first sound comes from the user actively clicking the play button. This respects the user's attention — you've tuned into a channel, but the channel doesn't start speaking on its own. It waits until you're ready.

**Entry animation performance**: The entry effects can use a CSS `opacity` + `transform` + `filter: blur()` combination animation, no Canvas needed. This ensures smooth performance even on low-end devices.

### Ending Experience

The episode should not abruptly stop at a blank screen when it finishes. The ending is part of the experience — it determines what feeling the listener carries away.

**Suggested ending sequence**:

1. **Last line delivered**: The transcript area stays on the last turn, not disappearing. Text remains readable.
2. **Music continues for 3–5 seconds**: Let the resonance of the last line linger. The waveform gradually slows from its active "playing" state, like a radio signal slowly fading.
3. **Music fades out**: Volume drops to 0 over 2 seconds.
4. **Status change**: The live indicator changes from `Broadcasting` to `Signal fading...`, then to `Offline`. The dot stops pulsing and dims.
5. **Closing text**: A line of small, warm-gray text appears centered in the card body:

   ```txt
   Thanks for tuning in.
   Memory FM will be back when you need it.
   ```

6. **Replay entry**: Below the closing text, a small replay button appears (a circular arrow icon) labeled `Listen again`. Clicking it returns to the entry state and restarts the entire sequence.
7. **If the user does nothing**: The page stays in the ending state. Background gradients continue drifting, waveform is still. The page remains beautiful — like a quiet room where the station has simply gone off the air.

**Replay behavior**: If the user clicks replay, the entry animation can be shortened to 0.5 seconds (skip the `scanning...` phase), since the user already knows what this is.

### Playback

- A main play/pause button controls the episode.
- The current time updates while playing.
- The player can run from either a real preview audio URL or a simulated timeline.
- If audio is unavailable, the UI timeline should still animate so the demo remains useful.

### Transcript

- Transcript turns are rendered from structured data.
- Each turn has a speaker, start time, and text.
- Text is tokenized into words.
- Words before the current playback time are marked as said.
- The current word receives a highlighted style.
- Future words are muted.
- The transcript scrolls toward the active turn.

### Multilingual & Tokenization

v1 defaults to English scripts, but the code should be ready for multilingual support.

- **English**: Split by space into words, each word highlighted independently.
- **Chinese**: No natural word boundaries. v1 should support manual tokenization markers in the data layer (e.g., `"It is / 2:17 / in the / morning."`), splitting on those markers at render time. v2 can introduce `Intl.Segmenter` for automatic segmentation.
- **Mixed scripts**: If a script mixes Chinese and English, the tokenizer should prioritize custom markers first, then split remaining English fragments by space.

The tokenizer function should be a standalone module (`src/utils/tokenize.js`) so the strategy can be swapped later.

### Waveforms

There are two waveform-like surfaces:

- Header waveform: a Canvas animation that continuously breathes, with more intensity while playing.
- Bottom scrubber: a row of bars whose filled state follows playback progress.

The bottom scrubber should support click-to-seek. Drag-to-seek is desirable if it is not too costly.

### Time And Status

- Header time displays the user's local clock in `HH:MM`.
- Live status reads `Broadcasting` or `Paused`.
- The live dot pulses while playing.

### Optional Tweaks Panel

The original Claudio FM includes a small tuning panel. Memory FM may include a similar hidden panel in v1 if time allows.

Useful controls:

- Background hue.
- Blur intensity.
- Waveform intensity.
- Header tone.

This is optional and should not block the core page.

### State Management

The player involves multiple linked components and needs a unified time source and state synchronization mechanism.

**Core State**

```js
const state = {
  playing: false,
  currentTime: 0,
  duration: 32,
  currentTurnIndex: 0,
  currentWordIndex: 0,
};
```

**Time Source**

All time-dependent components (transcript, progress bar, waveform) read `currentTime` from a single source. The source can be:

- `<audio>.currentTime` (when using real audio)
- Simulated timeline computed value (see "Simulated Timeline" section)

Each component should NOT maintain its own time counter.

**Sync Mechanism**

v1 uses simple `CustomEvent` dispatches for inter-component communication:

- `player:play` — playback started
- `player:pause` — paused
- `player:timeupdate` — time updated (fired every frame, carries `currentTime`)
- `player:ended` — playback ended

Each component (transcript, waveform, clock, scrubber) listens to these events and updates itself. No state management library is needed.

**Page Visibility**

When the page becomes hidden (`document.visibilitychange`):

- Pause the `requestAnimationFrame` loop.
- If audio is playing, audio continues (browser behavior), but Canvas animations pause to save resources.
- When the page becomes visible again, re-sync all component state from `<audio>.currentTime` or the simulated timeline to avoid accumulated drift.

## Technical Architecture

Build as a static frontend project.

Recommended stack:

- Vite.
- Vanilla JavaScript.
- Plain CSS.
- MusicKit JS (loaded via CDN, no npm install needed).
- No backend.
- No database.

The page should work as a static build hosted on any static platform.

### Build & Deployment

**Vite Config**

- Default Vite config is sufficient; no special plugins needed.
- If deploying to a subdirectory (e.g., `https://example.com/memory-fm/`), set `base: '/memory-fm/'` in `vite.config.js`.
- If deploying to root (e.g., `https://memoryfm.example.com/`), keep `base` as the default `'/'`.

**Static Assets**

- All static assets (images, fonts, audio) go in the `public/` directory.
- Use absolute paths for assets (e.g., `/assets/mira.png`); Vite handles the base prefix automatically.
- If using a CDN, inject the CDN URL via environment variables at build time.

**Recommended Platforms**

- Vercel, Netlify, Cloudflare Pages, and GitHub Pages all work with zero config.
- Build command: `npm run build`, output directory: `dist/`.

### Performance & Animation Constraints

The page runs multiple continuous animations; performance boundaries must be defined.

**Target Frame Rate**

- Desktop: 60fps.
- Mobile: Allow dropping to 30fps, auto-adapted via `requestAnimationFrame`.
- Do not use CSS `animation` to drive Canvas rendering; control timing uniformly with `requestAnimationFrame`.

**Canvas & Retina**

- Multiply Canvas dimensions by `window.devicePixelRatio`, then scale back via CSS to avoid blurriness on Retina displays.
- Recalculate Canvas size on every `resize` event.

**Background Gradient Performance**

- Maximum 4 gradients.
- Blur radius (`filter: blur()`) should be between 80px–150px; exceeding 200px may cause frame drops on low-end devices.
- Prefer CSS `filter: blur()` over Canvas Gaussian blur — the former has GPU acceleration.

**Low-End Device Fallback**

- Check `navigator.hardwareConcurrency`; if ≤ 2 cores, reduce gradients to 2 and lower waveform particle count.
- Check `navigator.deviceMemory` (Chrome only); if ≤ 2GB, disable header waveform Canvas animation and use a static gradient instead.
- When `prefers-reduced-motion: reduce`: background gradients stop drifting, header waveform stops breathing animation and shows a static line, bottom progress bar continues normally (functional, not decorative).

**Memory Management**

- Canvas draw loops should not create new objects each frame; reuse existing coordinate and color variables.
- On `document.visibilitychange` (page hidden), pause the `requestAnimationFrame` loop to avoid pointless rendering.

### Suggested File Structure

```txt
src/
  main.js
  styles.css
  data/
    episode.js
  services/
    music.js          # Music fetching service (Apple Music → iTunes → static → simulated fallback chain)
    appleMusic.js     # Apple Music API wrapper (MusicKit JS config, playlist queries)
    itunes.js         # iTunes Search API wrapper (JSONP calls)
  utils/
    tokenize.js       # Transcript tokenizer
  components/
    player.js
    transcript.js
    waveform.js
    clock.js
```

For a small v1, modules can be merged where appropriate, but these separation principles should be followed:
- Episode data separated from rendering logic.
- Music fetching logic separated from playback control (`services/` fetches URLs, `components/player.js` handles playback).
- Each music source encapsulated separately, unified through `music.js` with automatic fallback.

### Episode Data Shape

```js
export const episode = {
  station: "Memory FM",
  title: "Pilot Episode: 02:17",
  host: {
    name: "Mira",
    avatar: "/assets/mira.png"
  },
  // Music source: Apple Music playlist first, fallback to iTunes, then static URL
  music: {
    source: "appleMusic",       // "appleMusic" | "itunes" | "static"
    appleMusic: {
      playlistId: "pl.xxxxx",   // Apple Music playlist ID
      storefront: "us",         // Regional store (us/cn/jp etc.)
      trackIndex: 0,            // Which track from the playlist (0 = first)
    },
    itunes: {
      searchTerm: "lo-fi ambient piano",  // iTunes search keywords
      limit: 5,                            // Number of results, use first
    },
    static: {
      previewUrl: "",           // Direct audio URL
      title: "Soft Static",
      artist: "Demo Preview",
      sourceUrl: "",            // Original link (Apple Music / Spotify page etc.)
    }
  },
  duration: 32,
  turns: [
    {
      who: "Mira",
      start: 0,
      end: 4,
      text: "It is 2:17 in the morning."
    },
    {
      who: "Mira",
      start: 4,
      end: 9,
      text: "This is Memory FM, broadcasting to one listener only."
    },
    {
      who: "Mira",
      start: 9,
      end: 17,
      text: "Tonight's signal is for the part of you that stayed awake a little longer than planned."
    },
    {
      who: "Mira",
      start: 17,
      end: 24,
      text: "I found something soft enough to leave the room unchanged."
    },
    {
      who: "Mira",
      start: 24,
      end: 32,
      text: "So stay with me for a minute. We do not have to explain the whole day yet."
    }
  ]
};
```

Each `turn` field:

- `who`: Speaker identifier.
- `start`: Start time in seconds, used to trigger highlighting.
- `end`: End time in seconds. If omitted, falls back to the next turn's `start`; the last turn falls back to `duration`. Used to determine when a turn fades out or is marked as read.
- `text`: Full text for the turn, tokenized into words at render time (split by space for English; see "Multilingual & Tokenization" section).

The `music` field defines the priority chain for music fetching. On page load, the system tries the source specified by `source`, and automatically falls back to the next source on failure. Fallback order: `appleMusic` → `itunes` → `static` → simulated timeline.

### Music Fetching Approach

The page does not need a backend server, but does need a pre-generated Apple Music developer token. Music fetching follows an automatic fallback chain.

#### Priority 1: Apple Music API (MusicKit JS)

**Prerequisites**: Apple Developer account ($99/year). Create a MusicKit key from the Apple Developer Portal to get a `.p8` private key file and Key ID.

**Token generation**:

- Generate an ES256-signed JWT using Team ID (issuer), Key ID (kid header), and expiration (max 6 months).
- The token can be generated offline and hardcoded in frontend code, or injected via environment variables at build time with a simple build script.
- After expiration, the token needs regeneration and redeployment. A 6-month shelf life is long enough for a demo.

**MusicKit JS integration**:

```html
<script src="https://js-cdn.music.apple.com/musickit/v3/musickit.js"></script>
<script>
  const music = await MusicKit.configure({
    developerToken: '<YOUR_JWT>',
    app: { name: 'Memory FM', build: '1.0.0' }
  });
</script>
```

**Fetching playlist tracks**:

```js
// Get tracks from a playlist (no user login needed)
const tracks = await music.api.playlist(playlistId, { storefront: 'us' });
const firstTrack = tracks.relationships.tracks.data[trackIndex];
const previewUrl = firstTrack.attributes.previews[0].url;  // 30s m4a
const title = firstTrack.attributes.name;
const artist = firstTrack.attributes.artistName;
```

**Notes**:

- `api.music.apple.com` supports CORS — call directly from the browser with an Authorization header.
- Preview URLs are public CDN links that play without a token.
- Playlists must be public (Apple Music editorial picks or publicly shared user playlists).
- No user login or Apple Music subscription needed — only the developer token to fetch track info and preview URLs.
- Rate limit is ~20–30 req/sec. A single page load makes one request, well within limits.

#### Priority 2: iTunes Search API (JSONP)

When MusicKit JS is unavailable (missing or expired token), automatically falls back to iTunes Search API.

**Calling method**:

```js
// iTunes API doesn't support CORS, use JSONP
function searchItunes(term, limit = 5) {
  return new Promise((resolve) => {
    const callbackName = `_itunes_${Date.now()}`;
    window[callbackName] = (data) => {
      delete window[callbackName];
      document.body.removeChild(script);
      resolve(data);
    };
    const script = document.createElement('script');
    script.src = `https://itunes.apple.com/search?term=${encodeURIComponent(term)}&limit=${limit}&media=music&callback=${callbackName}`;
    document.body.appendChild(script);
  });
}

const data = await searchItunes('lo-fi ambient piano');
const track = data.results[0];
const previewUrl = track.previewUrl;  // 30s m4a
```

**Notes**:

- iTunes API returns 30-second m4a previews, same format as Apple Music.
- Search results may be imprecise; choose `searchTerm` carefully (include genre + mood keywords).
- JSONP still works in modern browsers but is less elegant than fetch. If the project later adds a build-tool proxy, switch to fetch + proxy.
- If search returns no results, continue falling back to static URL.

#### Priority 3: Static URL

Configure a known audio URL directly in `episode.music.static.previewUrl`. This is the most stable fallback, depending on no external API.

Options:
- Self-hosted audio file (place in `public/` directory).
- Any publicly accessible m4a/mp3 URL.
- Empty string → go directly to simulated timeline.

#### Priority 4: Simulated Timeline

When all music sources are unavailable, use a pure frontend simulated timeline:

- Driven by `requestAnimationFrame`, each frame computes `elapsed = (performance.now() - startTime) / 1000`.
- `elapsed` is the current playback time, driving transcript highlighting, progress bar, header waveform, and all time-dependent components.
- On pause, record `pausedAt = elapsed`. On resume, reset `startTime = performance.now() - pausedAt * 1000`.
- When `elapsed >= duration`, stop playback and trigger the ended state.

#### Fallback Strategy Implementation

The music service should be a standalone module (`src/services/music.js`) exposing a unified interface:

```js
// src/services/music.js
export async function resolveTrack(config) {
  // 1. Try Apple Music
  if (config.source === 'appleMusic') {
    try {
      return await fetchFromAppleMusic(config.appleMusic);
    } catch (e) {
      console.warn('Apple Music failed, falling back to iTunes:', e);
    }
  }
  // 2. Try iTunes
  if (config.itunes?.searchTerm) {
    try {
      return await fetchFromItunes(config.itunes);
    } catch (e) {
      console.warn('iTunes failed, falling back to static:', e);
    }
  }
  // 3. Static URL
  if (config.static?.previewUrl) {
    return { previewUrl: config.static.previewUrl, ...config.static };
  }
  // 4. Simulated timeline
  return null;  // null = use simulated timeline
}
```

Caller usage:

```js
const track = await resolveTrack(episode.music);
if (track) {
  audio.src = track.previewUrl;
} else {
  // Enter simulated timeline mode
}
```

#### Additional Audio Load Failure Fallback

Even when `resolveTrack` returns a URL, actual loading may fail (network issues, CDN 404, etc.). Listen for the `error` event on the `<audio>` element — if loading fails, automatically switch to simulated timeline mode. The UI should show no error messages.

## Scope

### In Scope For V1

- Full-screen animated background.
- Entry "tuning in" animation sequence.
- Centered Memory FM player card.
- Top navigation (with fictional frequency label).
- AI host header.
- Local clock.
- Animated live status.
- Canvas header waveform.
- Episode metadata.
- Timed transcript rendering.
- Word-level transcript highlighting.
- Transcript auto-scroll.
- Bottom progress waveform.
- Play/pause.
- Click-to-seek.
- Apple Music playlist track fetching (MusicKit JS).
- iTunes Search API fallback (JSONP).
- Automatic fallback to simulated timeline on music fetch failure.
- Ending experience (fade-out, closing text, replay button).
- Responsive desktop and mobile layout.

### Out Of Scope For V1

- Real user accounts.
- Backend API.
- Database.
- AI text generation.
- Uploading custom songs.
- Multiple episode archive.
- Full-song streaming.
- Authentication.

## Responsive Behavior

### Breakpoint Definitions

- **Desktop**: `≥ 1024px`. Card fixed at `380px` wide, max `720px` tall, centered, with generous atmospheric background around it.
- **Tablet**: `768px – 1023px`. Card width `min(380px, 80vw)`, height auto, centered.
- **Mobile**: `< 768px`. Card width `calc(100vw - 32px)` (16px safe margin each side), height `min(720px, calc(100vh - 32px))`.

### Font Size & Spacing

- Desktop: title `14px`, body `13px`, secondary text `11px`.
- Mobile: title unchanged, body can shrink to `12px`.
- Card padding: desktop `24px`, mobile `16px`.
- Transcript line height stays at `1.6` across all breakpoints.

### Other

- Text must never overflow buttons, card, or transcript containers. Use `overflow: hidden` and `text-overflow: ellipsis` as a safety net.
- The page avoids body scrolling; only the transcript area scrolls internally (`overflow-y: auto`).
- The bottom player controls remain fixed to the card bottom, unaffected by transcript scrolling.

## Accessibility And Reliability

### Basic Accessibility

- All buttons need clear `aria-label` values (play, pause, progress bar).
- Playback should not depend on autoplay succeeding.
- The first user click should be enough to start audio if autoplay is blocked.
- If audio fails, the demo should still show a usable simulated playback state.
- Respect `prefers-reduced-motion` by slowing or reducing background and waveform motion.

### Keyboard Interaction

- Spacebar: Play/pause (when the player area or page has focus).
- Arrow left/right: When the progress bar has focus, seek 5 seconds per press.
- Tab: Cycle focus between play button, progress bar, and transcript area.
- Transcript area should be focusable (`tabindex="0"`) and support keyboard scrolling.

### Edge Case Handling

- **Transcript time vs audio duration mismatch**: If a turn's `end` exceeds `duration`, clamp it to `duration`. If there's a gap between turns, keep the previous turn displayed until the next one starts.
- **Page goes to background**: `requestAnimationFrame` auto-pauses; see "State Management > Page Visibility". On restore, re-sync from the actual time source.
- **Mobile Safari audio restriction**: iOS Safari requires a user gesture to play audio. Call `<audio>.play()` directly inside the play button's click handler — not in a `setTimeout` or async callback.
- **Rapid consecutive clicks**: Debounce the play button to avoid triggering play/pause repeatedly in quick succession.
- **Audio seek out of range**: When clicking the progress bar, clamp the time value to `[0, duration]`.
- **Empty transcript**: If `turns` is empty, show placeholder text (e.g., "No transcript available") in the transcript area without throwing errors.

## Success Criteria

The v1 implementation is successful if:

- The entry animation makes the user feel they've "tuned into a channel," not opened a webpage.
- Mira's monologue sounds like a person speaking in the early morning, not an AI-generated voiceover.
- The volume relationship between music and monologue feels natural — music doesn't overpower the monologue, and after the monologue ends, music has presence.
- After the episode ends, the user wants to click replay, not close the tab.
- It clearly evokes the Claudio FM interaction style without copying the brand.
- It feels like a complete web artwork, not a rough wireframe.
- It runs as a static site.
- The transcript and player feel synchronized.
- The first screen immediately communicates Memory FM's concept.
- The code can later support real AI-generated episodes or a backend API.

## Recommended Implementation Path

### Phase 1: Skeleton

1. Scaffold a Vite static app. Confirm dev server and build work.
2. Create the episode data model (`src/data/episode.js`) with full turns data and music config.
3. Build the card layout: dark header + warm body + bottom controls, no animations yet.
4. Implement the responsive stage: card sizing and spacing across three breakpoints.

### Phase 2: Core Interaction

5. Implement playback state management: play/pause state, custom event dispatching.
6. Implement the simulated timeline (`requestAnimationFrame` driven), outputting `currentTime`.
7. Implement the transcript tokenizer (`src/utils/tokenize.js`), supporting space-based splitting for English.
8. Implement transcript rendering with word-level highlighting: mark past/current/future words based on `currentTime`.
9. Implement transcript auto-scrolling.
10. Implement the bottom progress bar: click-to-seek, progress following.

### Phase 3: Music Service

11. Implement iTunes Search API wrapper (`src/services/itunes.js`), JSONP calling method.
12. Implement Apple Music API wrapper (`src/services/appleMusic.js`), MusicKit JS configuration and playlist queries.
13. Implement unified music service (`src/services/music.js`), fallback chain: Apple Music → iTunes → static URL → simulated timeline.
14. Wire music service into the player: call `resolveTrack()` on page load, set `<audio>` src on success, fall back to simulated timeline on failure.
15. Generate or configure Apple Music developer token (offline JWT generation, hardcoded or build-time injection).

### Phase 4: Visual Richness

16. Implement the entry "tuning in" animation sequence (frequency scan → card focus → Ready state).
17. Add animated background: drifting gradients, supporting `prefers-reduced-motion`.
18. Implement Canvas header waveform: breathing animation, enhanced during playback.
19. Implement bottom waveform bar animation.
20. Add top navigation (fictional frequency `FM 87.6` + signal indicator).
21. Add live status indicator (pulsing dot + text).
22. Add local clock display.

### Phase 5: Ending Experience & Polish

23. Implement ending sequence: music fade-out, waveform slowdown, status to `Offline`.
24. Add closing text and replay button.
25. Implement replay flow (shortened entry animation → replay).
26. Add keyboard interaction (space to play/pause, arrow keys to seek).
27. Add `aria-label` and focus management.
28. Mobile Safari testing: confirm user gesture audio trigger works.
29. Low-end device testing: confirm fallback strategies activate.
30. Full desktop and mobile viewport verification.
31. Verify Apple Music token expiration fallback behavior.
