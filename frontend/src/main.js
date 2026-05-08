import { episode as fallbackEpisode } from './data/episode.js';
import { createClock } from './components/clock.js';
import { createLyricPeek } from './components/lyricPeek.js';
import { createMusicList } from './components/musicList.js';
import { createPlayer } from './components/player.js';
import { createTranscript } from './components/transcript.js';
import { createHeaderWave, createScrubber } from './components/waveform.js';
import { resolveRequestedTrack, resolveRequestedTracks, resolveTrack } from './services/music.js';
import { loadTrackLyrics } from './services/lyricsApi.js';
import { loadRemoteEpisode } from './services/episodeApi.js';
import { loadBrainChat, loadBrainChatHistory, normalizeBrainMessage } from './services/chatApi.js';
import { loadProfilePlaylists } from './services/profileApi.js';
import { createBrainActionExecutor } from './services/brainActions.js';
import { loadMusicQueue, nextMusicQueueTrack, persistRequestedTrack } from './services/musicQueue.js';
import { createTranslator, initialLanguage, normalizeLanguage, saveLanguage } from './i18n.js';

const remoteEpisode = await loadRemoteEpisode();
const episode = remoteEpisode || fallbackEpisode;
const profilePlaylists = await loadProfilePlaylists();

const stage = document.getElementById('appStage');
const card = document.getElementById('radioCard');
const scanText = document.getElementById('scanText');
const playBtn = document.getElementById('playBtn');
const replayBtn = document.getElementById('replayBtn');
const scrubberEl = document.getElementById('scrubber');
const broadcastText = document.getElementById('broadcastText');
const topSignalText = document.getElementById('topSignalText');
const metaKicker = document.getElementById('metaKicker');
const playerTime = document.getElementById('playerTime');
const trackTitle = document.getElementById('trackTitle');
const trackArtist = document.getElementById('trackArtist');
const tagline = document.getElementById('tagline');
const lyricPeekEl = document.getElementById('lyricPeek');
const contentModeSwitch = document.getElementById('contentModeSwitch');
const transcriptPanel = document.getElementById('transcriptPanel');
const brainPanel = document.getElementById('brainPanel');
const musicPanel = document.getElementById('musicPanel');
const musicList = document.getElementById('musicList');
const brainThread = document.getElementById('brainThread');
const brainComposer = document.getElementById('brainComposer');
const brainInput = document.getElementById('brainInput');
const brainSend = document.getElementById('brainSend');
const languageSwitch = document.getElementById('languageSwitch');
const endingThanks = document.getElementById('endingThanks');
const endingBack = document.getElementById('endingBack');
let brainChatLoaded = false;
let brainMessages = [];
let brainHistoryRefreshInFlight = null;
let track = null;
let executeBrainActions = () => {};
let language = initialLanguage();
let t = createTranslator(language);
let currentStatusKey = 'ready';
let transcript = null;
let lyricPeek = null;
let player = null;
let scrubber = null;
let playlists = [];
let musicQueue = null;
let advancingQueue = false;
brainSend.disabled = true;
brainInput.disabled = true;

function frontendDisplayLanguage() {
  return language;
}

function mmss(seconds) {
  const safe = Math.max(0, Math.floor(seconds));
  return `${Math.floor(safe / 60)}:${String(safe % 60).padStart(2, '0')}`;
}

function createBrainMessages(currentEpisode, currentTrack) {
  const selectedTrack = currentTrack || currentEpisode.music?.static || {};
  const title = selectedTrack.title || currentEpisode.music?.static?.title || t('thisSignal');
  const artist = selectedTrack.artist || currentEpisode.music?.static?.artist || 'Claudio';
  const firstLine = currentEpisode.turns?.[0]?.text || 'Tune the room before the next line arrives.';
  const reason = currentEpisode.tagline || 'The current signal is shaped around your profile.';

  return [
    {
      who: t('you'),
      text: t('brainSeedYou', { title: currentEpisode.title }),
    },
    {
      who: t('brainSpeaker'),
      text: t('brainSeedPick', { track: title, artist, reason }),
    },
    {
      who: t('brainSpeaker'),
      text: t('brainSeedOpening', { line: firstLine }),
    },
  ];
}

function createBrainPrompt(currentEpisode, currentTrack) {
  const selectedTrack = currentTrack || currentEpisode.music?.static || {};
  return [
    t('brainPromptEpisode', { title: currentEpisode.title }),
    t('brainPromptTrack', { track: selectedTrack.title || t('unknown'), artist: selectedTrack.artist || t('unknown') }),
    t('brainPromptAsk'),
  ].join(' ');
}

function renderBrainThread(messages = brainMessages) {
  if (!brainThread) return;
  brainThread.textContent = '';

  for (const message of messages) {
    const item = document.createElement('article');
    const kind = typeof message.kind === 'string' && message.kind ? message.kind : 'chat';
    item.className = `brain-message ${message.who === 'You' || message.who === '你' ? 'from-you' : 'from-brain'} kind-${kind}`;

    const speaker = document.createElement('div');
    speaker.className = 'brain-speaker';
    speaker.textContent = message.who;

    const text = document.createElement('p');
    text.textContent = message.text;

    item.append(speaker, text);
    if (kind === 'song_options' && Array.isArray(message.options) && message.options.length) {
      const options = document.createElement('div');
      options.className = 'brain-song-options';
      for (const option of message.options) {
        const button = document.createElement('button');
        button.type = 'button';
        button.className = 'brain-song-option';
        button.textContent = `${option.title || t('unknown')} - ${option.artist || t('unknown')}`;
        button.addEventListener('click', async () => {
          await playRequestedTrack(option);
        });
        options.appendChild(button);
      }
      item.appendChild(options);
    }
    brainThread.appendChild(item);
  }

  brainThread.scrollTop = brainThread.scrollHeight;
}

function setBrainMessages(messages) {
  brainMessages = messages;
  renderBrainThread();
}

function appendBrainMessage(message) {
  brainMessages = [...brainMessages, message];
  renderBrainThread();
}

function hasLocalInteractiveMessages(messages = brainMessages) {
  return messages.some((message) => message.kind === 'song_options');
}

function renderMusicList() {
  createMusicList({
    container: musicList,
    playlists,
    queue: musicQueue,
    currentTrack: track || episode.music?.static,
    language,
  });
}

async function applyTrackChange(nextTrack, nextQueue = null) {
  if (nextQueue) musicQueue = nextQueue;
  track = nextTrack;
  trackTitle.textContent = nextTrack.title || t('unknown');
  trackArtist.textContent = nextTrack.artist || t('unknown');
  const nextDuration = nextTrack.duration || player?.getState?.().duration || episode.duration;
  scrubberEl.setAttribute('aria-valuemax', String(nextDuration));
  renderMusicList();

  const nextLyrics = await loadTrackLyrics({
    track: nextTrack,
    episodeTurns: nextTrack.lyrics || [],
    playlists,
  });
  const nextTurns = nextLyrics.map((turn) => ({ who: nextTrack.artist || episode.host.name, ...turn }));
  transcript?.setTurns(nextTurns, nextDuration, 0);
  lyricPeek?.setTurns(nextTurns, nextDuration, 0);
  playerTime.textContent = '0:00';
}

async function playRequestedTrack(nextTrack) {
  if (!nextTrack?.previewUrl || typeof player?.loadTrack !== 'function') return;
  const persisted = await persistRequestedTrack({ track: nextTrack });
  const playableTrack = persisted?.currentTrack || nextTrack;
  await player.loadTrack(playableTrack, { autoplay: true });
  await applyTrackChange(playableTrack, persisted?.queue || null);
  appendBrainMessage({
    who: t('brainSpeaker'),
    kind: 'song',
    text: language === 'en'
      ? `Playing ${nextTrack.title || t('unknown')} - ${nextTrack.artist || t('unknown')}.`
      : `开始放 ${nextTrack.title || t('unknown')} - ${nextTrack.artist || t('unknown')}。`,
  });
}

function applyLanguage(nextLanguage, { persist = false, resetSeedMessages = false } = {}) {
  language = normalizeLanguage(nextLanguage);
  t = createTranslator(language);
  document.documentElement.lang = language === 'zh' ? 'zh-CN' : 'en';
  if (persist) saveLanguage(language);

  if (languageSwitch) {
    languageSwitch.setAttribute('aria-label', t('language'));
    for (const button of languageSwitch.querySelectorAll('[data-language]')) {
      const selected = button.dataset.language === language;
      button.classList.toggle('is-active', selected);
      button.setAttribute('aria-pressed', String(selected));
    }
  }

  metaKicker.textContent = t('privateBroadcast');
  contentModeSwitch.setAttribute('aria-label', t('contentView'));
  contentModeSwitch.querySelector('[data-mode="brain"]').textContent = t('brain');
  contentModeSwitch.querySelector('[data-mode="broadcast"]').textContent = t('broadcast');
  contentModeSwitch.querySelector('[data-mode="music"]').textContent = t('music');
  transcriptPanel.setAttribute('aria-label', t('timedTranscript'));
  brainPanel.setAttribute('aria-label', t('brain'));
  musicPanel.setAttribute('aria-label', t('musicList'));
  lyricPeekEl.setAttribute('aria-label', t('currentLyrics'));
  brainInput.placeholder = t('talkToBrain');
  brainInput.setAttribute('aria-label', t('messageToBrain'));
  brainSend.textContent = t('send');
  brainSend.setAttribute('aria-label', t('sendToBrain'));
  replayBtn.setAttribute('aria-label', t('listenAgain'));
  replayBtn.lastChild.textContent = ` ${t('listenAgain')}`;
  endingThanks.textContent = t('thanks');
  endingBack.textContent = t('willBeBack');
  setStatus(currentStatusKey);
  setPlaying(player?.getState?.().playing || false);
  renderMusicList();
  transcript?.setLanguage(language, player?.getState?.().currentTime || 0);

  if (resetSeedMessages || !brainMessages.length) {
    setBrainMessages(createBrainMessages(episode, track));
  } else {
    renderBrainThread();
  }
}

function setContentMode(mode) {
  const isBrain = mode === 'brain';
  const isMusic = mode === 'music';
  transcriptPanel.hidden = isBrain || isMusic;
  brainPanel.hidden = !isBrain;
  musicPanel.hidden = !isMusic;

  for (const button of contentModeSwitch.querySelectorAll('[data-mode]')) {
    const selected = button.dataset.mode === mode;
    button.classList.toggle('is-active', selected);
    button.setAttribute('aria-selected', String(selected));
  }
}

async function loadBrainPanel() {
  if (brainChatLoaded) return;
  brainChatLoaded = true;
  await refreshBrainHistory();
}

async function refreshBrainHistory(currentTrack = null) {
  if (brainHistoryRefreshInFlight) return brainHistoryRefreshInFlight;

  brainHistoryRefreshInFlight = loadBrainChatHistory()
    .then((result) => {
      const messages = result.messages.map(normalizeBrainMessage).map((message) => ({
        ...message,
        who: message.who === 'You' ? t('you') : t('brainSpeaker'),
      })).filter((message) => message.text);
      if (messages.length) {
        if (!hasLocalInteractiveMessages() && messages.length >= brainMessages.length) {
          setBrainMessages(messages);
        }
      } else if (!brainMessages.length) {
        setBrainMessages(createBrainMessages(episode, currentTrack));
      }
    })
    .finally(() => {
      brainHistoryRefreshInFlight = null;
    });

  return brainHistoryRefreshInFlight;
}

async function sendBrainMessage(message) {
  const text = message.trim();
  if (!text) return;

  appendBrainMessage({ who: t('you'), text });
  brainInput.value = '';
  brainSend.disabled = true;
  brainInput.disabled = true;

  try {
    const result = await loadBrainChat({ message: text, displayLanguage: frontendDisplayLanguage() });
    if (result?.reply) {
      appendBrainMessage({ who: t('brainSpeaker'), kind: 'chat', text: result.reply });
      await executeBrainActions(result.actions);
      refreshBrainHistory(track);
    } else {
      appendBrainMessage({
        who: t('brainSpeaker'),
        kind: 'chat',
        text: t('fallbackSignalError'),
      });
    }
  } finally {
    brainSend.disabled = false;
    brainInput.disabled = false;
    brainInput.focus();
  }
}

document.getElementById('frequencyLabel').textContent = episode.frequency;
document.getElementById('stationName').textContent = episode.station;
document.getElementById('episodeTitle').textContent = episode.title;
scanText.textContent = `${episode.frequency} — ${t('listening')}`;
trackTitle.textContent = episode.music.static.title;
trackArtist.textContent = episode.music.static.artist;
tagline.textContent = episode.tagline;
createClock(document.getElementById('clockDisplay'));

window.setTimeout(() => {
  scanText.textContent = `${episode.frequency} — ${t('listening')}`;
}, 820);

window.setTimeout(() => {
  card.classList.remove('is-entering');
}, 1700);

stage.classList.remove('is-playing');

setBrainMessages(createBrainMessages(episode, null));
loadBrainPanel();
window.setInterval(() => refreshBrainHistory(track), 30000);

track = episode.music?.static || null;
playlists = profilePlaylists.length ? profilePlaylists : episode.music?.playlists || [];
const initialQueue = await loadMusicQueue();
if (initialQueue?.queue?.tracks?.length) {
  musicQueue = initialQueue.queue;
  track = initialQueue.currentTrack || musicQueue.tracks[musicQueue.currentIndex] || track;
  trackTitle.textContent = track.title || t('unknown');
  trackArtist.textContent = track.artist || t('unknown');
}

renderMusicList();
applyLanguage(language);

contentModeSwitch.addEventListener('click', (event) => {
  const button = event.target.closest?.('[data-mode]');
  if (!button) return;
  setContentMode(button.dataset.mode);
});

languageSwitch?.addEventListener('click', (event) => {
  const button = event.target.closest?.('[data-language]');
  if (!button) return;
  applyLanguage(button.dataset.language, { persist: true, resetSeedMessages: !brainChatLoaded });
});

brainComposer.addEventListener('submit', (event) => {
  event.preventDefault();
  sendBrainMessage(brainInput.value);
});

brainInput.addEventListener('keydown', (event) => {
  if (event.key !== 'Enter' || event.shiftKey) return;
  event.preventDefault();
  brainComposer.requestSubmit();
});

const initialLyrics = track?.lyrics?.length ? track.lyrics : episode.turns;
const lyricTurns = initialLyrics.length
  ? initialLyrics.map((turn) => ({ who: track?.artist || episode.music?.static?.artist || episode.host.name, ...turn }))
  : [];
const turns = lyricTurns.length ? lyricTurns : episode.turns;
const duration = track?.duration || episode.duration;
scrubberEl.setAttribute('aria-valuemax', String(duration));

transcript = createTranscript({
  container: document.getElementById('transcriptScroll'),
  turns,
  duration,
  language,
});

lyricPeek = createLyricPeek({
  container: lyricPeekEl,
  turns,
  duration,
});

player = createPlayer({
  duration,
  track,
});

executeBrainActions = createBrainActionExecutor({
  player,
  setContentMode,
  appendBrainMessage,
  playlists,
  resolveRequestedTrack,
  resolveRequestedTracks,
  persistRequestedTrack: (nextTrack) => persistRequestedTrack({ track: nextTrack }),
  language,
  onTrackChange: (nextTrack, nextQueue = null) => {
    applyTrackChange(nextTrack, nextQueue);
  },
});
brainSend.disabled = false;
brainInput.disabled = false;

loadTrackLyrics({
  track: track || episode.music?.static,
  episodeTurns: track?.lyrics?.length ? track.lyrics : episode.turns,
  playlists,
}).then((trackLyrics) => {
  if (!trackLyrics.length) return;
  const nextTurns = trackLyrics.map((turn) => ({ who: track?.artist || episode.music?.static?.artist || episode.host.name, ...turn }));
  const currentTime = player.getState().currentTime;
  transcript.setTurns(nextTurns, duration, currentTime);
  lyricPeek.setTurns(nextTurns, duration, currentTime);
});

scrubber = createScrubber({
  element: scrubberEl,
  duration,
  onSeek: player.seek,
});

createHeaderWave({
  canvas: document.getElementById('headerWave'),
  playerEvents: player.events,
});

if (!musicQueue?.tracks?.length) {
  resolveTrack(episode.music).then(async (resolvedTrack) => {
    if (!resolvedTrack) return;
    await player.loadTrack(resolvedTrack, { autoplay: false });
    await applyTrackChange(resolvedTrack);
  }).catch(() => {});
}

function setStatus(key) {
  currentStatusKey = key;
  const label = t(key);
  broadcastText.textContent = label;
  if (topSignalText) {
    topSignalText.textContent = key === 'broadcasting' ? 'LIVE' : label.toUpperCase();
  }
}

function setPlaying(playing) {
  card.classList.toggle('is-playing', playing);
  stage.classList.toggle('is-playing', playing);
  playBtn.setAttribute('aria-label', playing ? t('pause') : t('play'));
}

function setEnded(ended) {
  card.classList.toggle('is-ended', ended);
}

player.events.addEventListener('player:play', () => {
  setEnded(false);
  setPlaying(true);
  setStatus('broadcasting');
});

player.events.addEventListener('player:pause', () => {
  setPlaying(false);
  setStatus('paused');
});

player.events.addEventListener('player:timeupdate', (event) => {
  const { currentTime } = event.detail;
  playerTime.textContent = mmss(currentTime);
  transcript.update(currentTime);
  lyricPeek.update(currentTime);
  scrubber.update(currentTime);
});

player.events.addEventListener('player:ended', async () => {
  if (advancingQueue) return;
  advancingQueue = true;
  const next = await nextMusicQueueTrack();
  if (next?.currentTrack?.title) {
    musicQueue = next.queue;
    await player.loadTrack(next.currentTrack, { autoplay: true });
    await applyTrackChange(next.currentTrack, next.queue);
    advancingQueue = false;
    return;
  }
  advancingQueue = false;
  setPlaying(false);
  setStatus('offline');
  window.setTimeout(() => {
    setStatus('offline');
    setEnded(true);
  }, 1300);
});

player.events.addEventListener('player:replay', () => {
  setEnded(false);
  setPlaying(false);
  setStatus('ready');
  transcript.reset();
  lyricPeek.update(0);
  scrubber.update(0);
  playerTime.textContent = '0:00';
  card.classList.remove('is-replaying');
  void card.offsetWidth;
  card.classList.add('is-replaying');
  window.setTimeout(() => card.classList.remove('is-replaying'), 620);
});

playBtn.addEventListener('click', () => {
  if (player.getState().ended) player.replay();
  player.toggle();
});

replayBtn.addEventListener('click', () => {
  player.replay();
});

document.addEventListener('keydown', (event) => {
  const tagName = document.activeElement?.tagName;
  if (tagName === 'INPUT' || tagName === 'TEXTAREA') return;
  if (event.code === 'Space') {
    event.preventDefault();
    if (player.getState().ended) player.replay();
    player.toggle();
  }
});
