import { clampTime } from '../utils/timeline.js';

function nowSeconds() {
  return performance.now() / 1000;
}

export function createPlayer({ duration, track, audioElement = new Audio() }) {
  const target = new EventTarget();
  let activeDuration = duration;
  let audioMode = Boolean(track?.previewUrl);
  let usingSimulation = !audioMode;
  let currentTime = 0;
  let playing = false;
  let ended = false;
  let raf = 0;
  let startedAt = 0;
  let pausedAt = 0;
  let clickLock = false;
  let lastAudioTime = 0;
  let lastAudioWallTime = 0;

  if (audioMode) {
    audioElement.src = track.previewUrl;
    audioElement.preload = 'auto';
  }

  function emit(type, detail = {}) {
    target.dispatchEvent(new CustomEvent(type, { detail: { currentTime, duration: activeDuration, playing, ended, ...detail } }));
  }

  function tick() {
    if (!playing) return;

    if (audioMode && !usingSimulation && !audioElement.error) {
      currentTime = clampTime(audioElement.currentTime, activeDuration);
      if (playing && currentTime <= lastAudioTime && nowSeconds() - lastAudioWallTime > 1) {
        usingSimulation = true;
        startedAt = lastAudioWallTime - lastAudioTime;
        currentTime = clampTime(nowSeconds() - startedAt, activeDuration);
      } else if (currentTime > lastAudioTime) {
        lastAudioTime = currentTime;
        lastAudioWallTime = nowSeconds();
      }
    } else {
      currentTime = clampTime(nowSeconds() - startedAt, activeDuration);
    }

    emit('player:timeupdate');

    if (currentTime >= activeDuration) {
      finish();
      return;
    }

    raf = requestAnimationFrame(tick);
  }

  async function play() {
    if (clickLock || playing) return;
    clickLock = true;
    ended = false;
    playing = true;

    if (audioMode && !usingSimulation && !audioElement.error) {
      audioElement.currentTime = clampTime(currentTime, activeDuration);
      lastAudioTime = currentTime;
      lastAudioWallTime = nowSeconds();
      audioElement.play().catch(() => {
        usingSimulation = true;
        startedAt = nowSeconds() - currentTime;
      });
    } else {
      startedAt = nowSeconds() - currentTime;
    }

    emit('player:play');
    raf = requestAnimationFrame(tick);
    window.setTimeout(() => {
      clickLock = false;
    }, 120);
  }

  function pause() {
    if (clickLock || !playing) return;
    clickLock = true;
    playing = false;
    pausedAt = currentTime;
    cancelAnimationFrame(raf);
    if (audioMode && !usingSimulation) audioElement.pause();
    emit('player:pause');
    window.setTimeout(() => {
      clickLock = false;
    }, 120);
  }

  function toggle() {
    if (playing) pause();
    else play();
  }

  function seek(time) {
    currentTime = clampTime(time, activeDuration);
    pausedAt = currentTime;
    if (audioMode && !usingSimulation && !audioElement.error) audioElement.currentTime = currentTime;
    if (playing && usingSimulation) startedAt = nowSeconds() - currentTime;
    emit('player:timeupdate');
  }

  function finish() {
    playing = false;
    ended = true;
    currentTime = activeDuration;
    pausedAt = activeDuration;
    cancelAnimationFrame(raf);
    if (audioMode && !usingSimulation) audioElement.pause();
    emit('player:timeupdate');
    emit('player:ended');
  }

  function replay() {
    ended = false;
    playing = false;
    currentTime = 0;
    pausedAt = 0;
    cancelAnimationFrame(raf);
    if (audioMode && !usingSimulation) {
      audioElement.pause();
      audioElement.currentTime = 0;
    }
    emit('player:replay');
    emit('player:timeupdate');
  }

  async function loadTrack(nextTrack = {}, options = {}) {
    cancelAnimationFrame(raf);
    if (audioMode && !usingSimulation) audioElement.pause();

    activeDuration = Number(nextTrack.duration) > 0 ? Number(nextTrack.duration) : duration;
    audioMode = Boolean(nextTrack.previewUrl);
    usingSimulation = !audioMode;
    currentTime = 0;
    pausedAt = 0;
    playing = false;
    ended = false;
    lastAudioTime = 0;
    lastAudioWallTime = 0;

    if (audioMode) {
      audioElement.src = nextTrack.previewUrl;
      audioElement.preload = 'auto';
      audioElement.currentTime = 0;
    } else {
      audioElement.removeAttribute?.('src');
    }

    emit('player:trackchange', { track: nextTrack });
    emit('player:timeupdate', { track: nextTrack });

    if (options.autoplay) {
      await play();
    }
  }

  audioElement.addEventListener('error', () => {
    usingSimulation = true;
    if (playing) startedAt = nowSeconds() - currentTime;
  });
  audioElement.addEventListener('ended', finish);

  document.addEventListener('visibilitychange', () => {
    if (document.hidden) {
      cancelAnimationFrame(raf);
      return;
    }
    if (playing) {
      if (usingSimulation) startedAt = nowSeconds() - currentTime;
      raf = requestAnimationFrame(tick);
    }
  });

  return {
    events: target,
    play,
    pause,
    toggle,
    seek,
    replay,
    loadTrack,
    getState: () => ({ currentTime, duration: activeDuration, playing, ended, pausedAt }),
  };
}
