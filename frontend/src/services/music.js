import { fetchFromAppleMusic } from './appleMusic.js';
import { fetchFromItunes } from './itunes.js';
import { resolveQqMusicTrack } from './qqMusic.js';

const DEFAULT_GATEWAY = 'http://localhost:8080';

function staticTrack(config = {}) {
  if (!config.previewUrl) return null;
  return {
    mode: 'audio',
    title: config.title || 'Soft Static',
    artist: config.artist || 'Demo Preview',
    previewUrl: config.previewUrl,
    sourceUrl: config.sourceUrl || '',
  };
}

export async function resolveTrack(config = {}, dependencies = {}) {
  const qqResolver = dependencies.resolveQqMusicTrack || resolveQqMusicTrack;
  const itunesFetcher = dependencies.fetchFromItunes || fetchFromItunes;

  if (config.source === 'qqMusic') {
    const qqTrack = await qqResolver(config.qqMusic).catch(() => null);
    if (qqTrack) {
      const shouldMatchItunes = config.qqMusic?.matchWithItunes !== false;
      const searchTerm = [qqTrack.title, qqTrack.artist].filter(Boolean).join(' ');
      const itunesTrack = shouldMatchItunes && searchTerm
        ? await itunesFetcher({ ...config.itunes, searchTerm }).catch(() => null)
        : null;

      return {
        ...qqTrack,
        previewUrl: itunesTrack?.previewUrl || qqTrack.previewUrl || '',
      };
    }
  }

  if (config.source === 'appleMusic') {
    const appleTrack = await fetchFromAppleMusic(config.appleMusic).catch(() => null);
    if (appleTrack?.previewUrl) return appleTrack;
  }

  if (config.source === 'itunes' || config.itunes?.searchTerm) {
    const itunesTrack = await itunesFetcher(config.itunes).catch(() => null);
    if (itunesTrack?.previewUrl) return itunesTrack;
  }

  return staticTrack(config.static);
}

export async function resolveRequestedTrack({
  query = '',
  title = '',
  artist = '',
  gatewayUrl = DEFAULT_GATEWAY,
  fetchImpl = globalThis.fetch,
} = {}) {
  const tracks = await resolveRequestedTracks({
    query,
    title,
    artist,
    gatewayUrl,
    fetchImpl,
    limit: 1,
  });
  return tracks[0] || null;
}

export async function resolveRequestedTracks({
  query = '',
  title = '',
  artist = '',
  gatewayUrl = DEFAULT_GATEWAY,
  fetchImpl = globalThis.fetch,
  limit = 5,
} = {}) {
  if (typeof fetchImpl !== 'function') return [];

  const searchTerm = [query, title, artist].map((value) => String(value || '').trim()).filter(Boolean)[0]
    || [title, artist].map((value) => String(value || '').trim()).filter(Boolean).join(' ');
  if (!searchTerm) return [];

  try {
    const search = await fetchImpl(`${gatewayUrl}/api/music/search?q=${encodeURIComponent(searchTerm)}`, {
      headers: { Accept: 'application/json' },
    });
    if (!search.ok) return [];

    const searchData = await search.json();
    const foundTracks = Array.isArray(searchData?.tracks) ? searchData.tracks.slice(0, limit) : [];
    const playable = [];

    for (const found of foundTracks) {
      if (!found?.songmid) continue;
      const params = new URLSearchParams({ songmid: found.songmid });
      if (found.mediaMid) params.set('mediaMid', found.mediaMid);
      const playURL = await fetchImpl(`${gatewayUrl}/api/music/play-url?${params.toString()}`, {
        headers: { Accept: 'application/json' },
      });
      if (!playURL.ok) continue;

      const playData = await playURL.json();
      if (!playData?.previewUrl) continue;

      playable.push({
        mode: 'audio',
        ...found,
        previewUrl: playData.previewUrl,
      });
    }

    return playable;
  } catch {
    return [];
  }
}
