import { fetchQqLyrics as defaultFetchQqLyrics, parseLrc } from './qqMusic.js';

const DEFAULT_GATEWAY = 'http://localhost:8080';

function validTurns(turns) {
  return Array.isArray(turns)
    && turns.every((turn) => (
      Number.isFinite(Number(turn.start))
      && Number.isFinite(Number(turn.end))
      && typeof turn.text === 'string'
    ));
}

function isPlaceholderTrack(track = {}) {
  const title = String(track.title || '').trim().toLowerCase();
  const artist = String(track.artist || '').trim().toLowerCase();
  return title === 'soft static' || artist === 'local adapter' || artist === 'demo preview';
}

function firstPlaylistTrack(playlists = []) {
  for (const playlist of playlists) {
    if (String(playlist?.name || '').trim().toLowerCase() === 'focus') continue;
    const track = playlist?.tracks?.find((candidate) => candidate?.title && candidate?.artist);
    if (track) return track;
  }
  for (const playlist of playlists) {
    const track = playlist?.tracks?.find((candidate) => candidate?.title && candidate?.artist);
    if (track && !isPlaceholderTrack(track)) return track;
  }
  return null;
}

function isCreditLine(text = '') {
  const value = String(text).trim();
  return /^(词|曲|编曲|监制|制作人|Lyrics by|Composed by|Lyricist|Composer|Arrangement|Producer|OP|SP|人声|录音|混音|母带|吉他|贝斯|鼓|弦乐|乐谱|配唱|录音棚|by：|by:)/i.test(value)
    || /^[^-]{1,80}\s+-\s+[^-]{1,80}$/.test(value);
}

function displayTurns(turns = []) {
  return turns.filter((turn) => !isCreditLine(turn.text));
}

export async function loadTrackLyrics({
  track,
  episodeTurns = [],
  playlists = [],
  gatewayUrl = DEFAULT_GATEWAY,
  fetchImpl = globalThis.fetch,
  fetchQqLyrics = defaultFetchQqLyrics,
} = {}) {
  if (validTurns(episodeTurns) && episodeTurns.length) return displayTurns(episodeTurns);
  if (validTurns(track?.lyrics) && track.lyrics.length) return displayTurns(track.lyrics);
  if (typeof fetchImpl !== 'function') return [];

  const sourceTrack = isPlaceholderTrack(track) ? firstPlaylistTrack(playlists) || track : track;
  const existingSongMid = String(sourceTrack?.songmid || '').trim();
  if (existingSongMid) {
    try {
      const lyrics = await fetchImpl(`${gatewayUrl}/api/music/lyrics?songmid=${encodeURIComponent(existingSongMid)}`, {
        headers: { Accept: 'application/json' },
      });
      if (!lyrics.ok) return [];

      const lyricsData = await lyrics.json();
      if (validTurns(lyricsData?.turns) && lyricsData.turns.length) return displayTurns(lyricsData.turns);

      const qqLyrics = await fetchQqLyrics(existingSongMid).catch(() => null);
      return displayTurns(parseLrc(qqLyrics?.lyric || ''));
    } catch {
      return [];
    }
  }

  const query = [sourceTrack?.title, sourceTrack?.artist].filter(Boolean).join(' ').trim();
  if (!query) return [];

  try {
    const search = await fetchImpl(`${gatewayUrl}/api/music/search?q=${encodeURIComponent(query)}`, {
      headers: { Accept: 'application/json' },
    });
    if (!search.ok) return [];

    const searchData = await search.json();
    const songmid = searchData?.tracks?.[0]?.songmid;
    if (!songmid) return [];

    const lyrics = await fetchImpl(`${gatewayUrl}/api/music/lyrics?songmid=${encodeURIComponent(songmid)}`, {
      headers: { Accept: 'application/json' },
    });
    if (!lyrics.ok) return [];

    const lyricsData = await lyrics.json();
    if (validTurns(lyricsData?.turns) && lyricsData.turns.length) return displayTurns(lyricsData.turns);

    const qqLyrics = await fetchQqLyrics(songmid).catch(() => null);
    return displayTurns(parseLrc(qqLyrics?.lyric || ''));
  } catch {
    return [];
  }
}
