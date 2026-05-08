const DEFAULT_GATEWAY = 'http://localhost:8080';

function normalizeTrack(track = {}) {
  return {
    ...track,
    title: track.title || 'Untitled signal',
    artist: track.artist || 'Unknown artist',
    previewUrl: track.previewUrl || '',
    sourceUrl: track.sourceUrl || '',
  };
}

export function normalizeMusicQueueResponse(value = {}) {
  const queue = value.queue || {};
  const tracks = Array.isArray(queue.tracks) ? queue.tracks.map(normalizeTrack) : [];
  const currentIndex = Number.isInteger(queue.currentIndex) && queue.currentIndex >= 0 && queue.currentIndex < tracks.length
    ? queue.currentIndex
    : 0;
  const currentTrack = normalizeTrack(value.currentTrack || tracks[currentIndex] || {});
  return {
    queue: {
      ...queue,
      currentIndex,
      tracks,
    },
    currentTrack,
  };
}

async function readQueueResponse(response) {
  if (!response.ok) return null;
  return normalizeMusicQueueResponse(await response.json());
}

export async function loadMusicQueue({
  gatewayUrl = DEFAULT_GATEWAY,
  fetchImpl = globalThis.fetch,
} = {}) {
  if (typeof fetchImpl !== 'function') return null;
  try {
    return await readQueueResponse(await fetchImpl(`${gatewayUrl}/api/music/queue`, {
      headers: { Accept: 'application/json' },
    }));
  } catch {
    return null;
  }
}

export async function nextMusicQueueTrack({
  gatewayUrl = DEFAULT_GATEWAY,
  fetchImpl = globalThis.fetch,
} = {}) {
  if (typeof fetchImpl !== 'function') return null;
  try {
    return await readQueueResponse(await fetchImpl(`${gatewayUrl}/api/music/queue/next`, {
      method: 'POST',
      headers: { Accept: 'application/json' },
    }));
  } catch {
    return null;
  }
}

export async function persistRequestedTrack({
  track,
  gatewayUrl = DEFAULT_GATEWAY,
  fetchImpl = globalThis.fetch,
} = {}) {
  if (typeof fetchImpl !== 'function' || !track?.title) return null;
  try {
    return await readQueueResponse(await fetchImpl(`${gatewayUrl}/api/music/queue/request`, {
      method: 'POST',
      headers: {
        Accept: 'application/json',
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ track }),
    }));
  } catch {
    return null;
  }
}
