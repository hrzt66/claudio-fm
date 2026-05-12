import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';

const styles = readFileSync(new URL('../src/styles.css', import.meta.url), 'utf8');
const markup = readFileSync(new URL('../index.html', import.meta.url), 'utf8');
const mainScript = readFileSync(new URL('../src/main.js', import.meta.url), 'utf8');

function styleBlock(selector) {
  const match = styles.match(new RegExp(`${selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')}\\s*\\{([^}]*)\\}`));
  return match?.[1] || '';
}

test('stage background uses stable absolute asset path', () => {
  assert.match(styles, /url\("\/public\/assets\/ink-landscape-v2\.png"\)/);
});

test('stage includes animated ink wash layers', () => {
  assert.match(styles, /animation:\s*inkWash/);
  assert.match(styles, /animation:\s*paperDrift/);
});

test('transcript panel reads like a paper broadcast slip instead of a glass control surface', () => {
  assert.match(styles, /\.transcript-panel\s*\{/);
  assert.doesNotMatch(styles, /backdrop-filter:\s*blur\(/);
  assert.match(
    styles,
    /background:\s*linear-gradient\(180deg,\s*rgba\(255,\s*252,\s*245,\s*0\.88\),\s*rgba\(245,\s*236,\s*220,\s*0\.76\)\);/,
  );
  assert.match(styles, /border-radius:\s*12px/);
});

test('transcript panel includes a quiet paper texture layer', () => {
  assert.match(styles, /\.transcript-paper/);
  assert.match(styles, /paper-quiet-wash\.png/);
});

test('radio card uses ink-wash paper instead of notebook grid texture', () => {
  assert.match(styles, /\.radio-card\s*\{/);
  assert.doesNotMatch(styles, /background-size:\s*auto,\s*6px 7px,\s*9px 8px,\s*auto/);
  assert.match(styles, /paper-quiet-wash\.png/);
  assert.match(styles, /\.radio-card::after/);
});

test('radio card includes a broadcast and brain content switch', () => {
  assert.match(markup, /id="contentModeSwitch"/);
  assert.match(markup, /data-mode="broadcast"/);
  assert.match(markup, /data-mode="brain"/);
  assert.match(markup, /data-mode="music"/);
  assert.match(markup, /id="brainPanel"/);
  assert.match(markup, /id="brainComposer"/);
  assert.match(markup, /id="brainInput"/);
  assert.match(markup, /id="brainSend"/);
  assert.match(markup, /id="musicPanel"/);
  assert.match(markup, /id="musicList"/);
  assert.match(markup, /data-mode="brain"[\s\S]+data-mode="broadcast"[\s\S]+data-mode="music"/);
  assert.match(markup, /id="transcriptPanel"[^>]+hidden/);
  assert.doesNotMatch(markup, /id="brainPanel"[^>]+hidden/);
  assert.match(markup, /id="musicPanel"[^>]+hidden/);
  assert.match(styles, /\.mode-switch/);
  assert.match(styles, /\.brain-panel/);
  assert.match(styles, /\.brain-composer/);
  assert.match(styles, /\.music-panel/);
  assert.match(styles, /\.music-track\.is-current/);
});

test('radio card includes a Chinese English language switch', () => {
  assert.match(markup, /id="languageSwitch"/);
  assert.match(markup, /data-language="zh"/);
  assert.match(markup, /data-language="en"/);
  assert.match(styles, /\.language-switch/);
  assert.match(mainScript, /applyLanguage/);
});

test('brain conversation starts before track resolution or playback', () => {
  const initialBrainIndex = mainScript.indexOf('setBrainMessages(createBrainMessages(episode, null));');
  const brainLoadIndex = mainScript.indexOf('loadBrainPanel();');
  const composerHandlerIndex = mainScript.indexOf("brainComposer.addEventListener('submit'");
  const brainEnableIndex = mainScript.indexOf('brainInput.disabled = false;');
  const resolveTrackIndex = mainScript.indexOf('resolveTrack(episode.music).then');
  const playHandlerIndex = mainScript.indexOf("playBtn.addEventListener('click'");

  assert.notEqual(initialBrainIndex, -1);
  assert.notEqual(brainLoadIndex, -1);
  assert.notEqual(composerHandlerIndex, -1);
  assert.notEqual(brainEnableIndex, -1);
  assert.notEqual(resolveTrackIndex, -1);
  assert.notEqual(playHandlerIndex, -1);
  assert.ok(initialBrainIndex < resolveTrackIndex);
  assert.ok(brainLoadIndex < resolveTrackIndex);
  assert.ok(composerHandlerIndex < resolveTrackIndex);
  assert.ok(brainEnableIndex < resolveTrackIndex);
});

test('radio card includes a small three-line lyric peek in the upper right', () => {
  const lyricPeek = styleBlock('.lyric-peek');
  const lyricLine = styleBlock('.lyric-peek-line');

  assert.match(markup, /class="lyric-peek" id="lyricPeek"/);
  assert.match(styles, /\.lyric-peek\s*\{[\s\S]*top:\s*58px;[\s\S]*right:\s*24px;/);
  assert.doesNotMatch(lyricPeek, /background:/);
  assert.doesNotMatch(lyricPeek, /box-shadow:/);
  assert.match(lyricLine, /overflow-x:\s*auto;/);
  assert.match(lyricLine, /scrollbar-width:\s*none;/);
  assert.doesNotMatch(lyricLine, /text-overflow:\s*ellipsis/);
  assert.match(styles, /\.lyric-peek-line\.is-current\s*\{[\s\S]*opacity:\s*0\.98;[\s\S]*text-shadow:/);
  assert.match(styles, /\.lyric-peek-line\.is-ghost\s*\{[\s\S]*opacity:\s*0\.28;/);
});
