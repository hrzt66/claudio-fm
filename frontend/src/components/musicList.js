import { createTranslator } from '../i18n.js';

function normalizeTrack(track = {}) {
  return {
    title: track.title || 'Untitled signal',
    artist: track.artist || 'Unknown artist',
    previewUrl: track.previewUrl || '',
    sourceUrl: track.sourceUrl || '',
  };
}

function sameTrack(a = {}, b = {}) {
  return normalizeTrack(a).title === normalizeTrack(b).title
    && normalizeTrack(a).artist === normalizeTrack(b).artist;
}

function queueTitle(slot = '', t = createTranslator('en')) {
  const labels = {
    morning: 'Morning queue',
    afternoon: 'Afternoon queue',
    night: 'Night queue',
    default: t('currentSignal'),
  };
  return labels[slot] || t('currentSignal');
}

function selectPlaylist(playlists = [], currentTrack = {}, t = createTranslator('en'), queue = null) {
  if (queue && Array.isArray(queue.tracks) && queue.tracks.length) {
    return {
      name: queueTitle(queue.slot, t),
      tracks: queue.tracks,
    };
  }

  const usable = playlists.find((playlist) => Array.isArray(playlist.tracks) && playlist.tracks.length > 0);
  if (usable) return usable;

  return {
    name: t('currentSignal'),
    tracks: currentTrack?.title ? [currentTrack] : [],
  };
}

export function createMusicList({ container, playlists = [], queue = null, currentTrack = {}, language = 'en' }) {
  if (!container) return;

  const t = createTranslator(language);
  const playlist = selectPlaylist(playlists, currentTrack, t, queue);
  const tracks = (playlist.tracks || []).map(normalizeTrack);
  container.textContent = '';

  const header = document.createElement('div');
  header.className = 'music-list-header';

  const title = document.createElement('div');
  title.className = 'music-list-title';
  title.textContent = playlist.name || t('currentSignal');

  const count = document.createElement('div');
  count.className = 'music-list-count';
  count.textContent = t(tracks.length === 1 ? 'trackCount_one' : 'trackCount_other', { count: tracks.length });

  header.append(title, count);

  const list = document.createElement('div');
  list.className = 'music-tracks';
  list.setAttribute('role', 'list');

  for (const track of tracks) {
    const item = document.createElement('article');
    item.className = 'music-track';
    item.setAttribute('role', 'listitem');

    if (sameTrack(track, currentTrack)) {
      item.classList.add('is-current');
      item.setAttribute('aria-current', 'true');
    }

    const marker = document.createElement('span');
    marker.className = 'music-track-marker';
    marker.setAttribute('aria-hidden', 'true');

    const text = document.createElement('div');
    text.className = 'music-track-text';

    const trackTitle = document.createElement('div');
    trackTitle.className = 'music-track-title';
    trackTitle.textContent = track.title;

    const artist = document.createElement('div');
    artist.className = 'music-track-artist';
    artist.textContent = track.artist;

    text.append(trackTitle, artist);
    item.append(marker, text);
    list.appendChild(item);
  }

  container.append(header, list);
}
