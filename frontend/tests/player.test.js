import test from 'node:test';
import assert from 'node:assert/strict';

import { createPlayer } from '../src/components/player.js';

class FakeAudio extends EventTarget {
  constructor() {
    super();
    this.currentTime = 0;
    this.error = null;
    this.preload = '';
    this.src = '';
    this.paused = true;
  }

  async play() {
    this.paused = false;
  }

  pause() {
    this.paused = true;
  }
}

test('createPlayer advances with simulation when audio time stays pinned', async () => {
  let now = 0;
  const frameCallbacks = [];
  const originalPerformance = globalThis.performance;
  const originalWindow = globalThis.window;
  const originalDocument = globalThis.document;
  const originalRequestAnimationFrame = globalThis.requestAnimationFrame;
  const originalCancelAnimationFrame = globalThis.cancelAnimationFrame;

  globalThis.performance = { now: () => now * 1000 };
  globalThis.window = { setTimeout: (callback) => callback() };
  globalThis.document = new EventTarget();
  globalThis.document.hidden = false;
  globalThis.requestAnimationFrame = (callback) => {
    frameCallbacks.push(callback);
    return frameCallbacks.length;
  };
  globalThis.cancelAnimationFrame = () => {};

  try {
    const player = createPlayer({
      duration: 10,
      track: { previewUrl: 'https://example.com/audio.m4a' },
      audioElement: new FakeAudio(),
    });

    await player.play();
    now = 2;
    frameCallbacks.shift()();

    assert.equal(player.getState().currentTime, 2);
  } finally {
    globalThis.performance = originalPerformance;
    globalThis.window = originalWindow;
    globalThis.document = originalDocument;
    globalThis.requestAnimationFrame = originalRequestAnimationFrame;
    globalThis.cancelAnimationFrame = originalCancelAnimationFrame;
  }
});

test('loadTrack replaces audio source, resets state, and autoplays', async () => {
  let now = 0;
  const frameCallbacks = [];
  const originalPerformance = globalThis.performance;
  const originalWindow = globalThis.window;
  const originalDocument = globalThis.document;
  const originalRequestAnimationFrame = globalThis.requestAnimationFrame;
  const originalCancelAnimationFrame = globalThis.cancelAnimationFrame;
  const audio = new FakeAudio();

  globalThis.performance = { now: () => now * 1000 };
  globalThis.window = { setTimeout: (callback) => callback() };
  globalThis.document = new EventTarget();
  globalThis.document.hidden = false;
  globalThis.requestAnimationFrame = (callback) => {
    frameCallbacks.push(callback);
    return frameCallbacks.length;
  };
  globalThis.cancelAnimationFrame = () => {};

  try {
    const player = createPlayer({
      duration: 10,
      track: { previewUrl: 'https://example.com/first.m4a' },
      audioElement: audio,
    });

    await player.play();
    now = 3;
    frameCallbacks.shift()();

    await player.loadTrack({
      title: '七里香',
      artist: '周杰伦',
      previewUrl: 'https://example.com/qilixiang.m4a',
      duration: 241,
    }, { autoplay: true });

    assert.equal(audio.src, 'https://example.com/qilixiang.m4a');
    assert.equal(audio.paused, false);
    assert.deepEqual(player.getState(), {
      currentTime: 0,
      duration: 241,
      playing: true,
      ended: false,
      pausedAt: 0,
    });
  } finally {
    globalThis.performance = originalPerformance;
    globalThis.window = originalWindow;
    globalThis.document = originalDocument;
    globalThis.requestAnimationFrame = originalRequestAnimationFrame;
    globalThis.cancelAnimationFrame = originalCancelAnimationFrame;
  }
});
