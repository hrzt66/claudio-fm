function albumCoverUrl(albumMid) {
  if (!albumMid) return '';
  return `https://y.gtimg.cn/music/photo_new/T002R300x300M000${albumMid}.jpg`;
}

function parseTimestamp(value) {
  const match = /^(\d+):(\d{2})(?:\.(\d{1,3}))?$/.exec(value);
  if (!match) return null;

  const minutes = Number(match[1]);
  const seconds = Number(match[2]);
  const fraction = Number(`0.${match[3] || '0'}`);
  return minutes * 60 + seconds + fraction;
}

function jsonp(url, callbackParam = 'jsonpCallback') {
  if (typeof window === 'undefined' || typeof document === 'undefined') {
    return Promise.resolve(null);
  }

  return new Promise((resolve) => {
    const callbackName = `__memoryFmQq_${Date.now()}_${Math.floor(Math.random() * 1000)}`;
    const script = document.createElement('script');
    const cleanup = () => {
      delete window[callbackName];
      script.remove();
    };
    const separator = url.includes('?') ? '&' : '?';

    window[callbackName] = (data) => {
      cleanup();
      resolve(data);
    };
    script.onerror = () => {
      cleanup();
      resolve(null);
    };
    script.src = `${url}${separator}${callbackParam}=${callbackName}`;
    document.body.appendChild(script);
  });
}

export function normalizeQqTrack(song = {}) {
  const singers = Array.isArray(song.singer) ? song.singer : [];
  const artist = singers.map((singer) => singer.name).filter(Boolean).join(' / ');
  const songmid = song.songmid || song.mid || '';

  return {
    title: song.songname || song.name || '',
    artist,
    songmid,
    album: song.albumname || '',
    coverUrl: albumCoverUrl(song.albummid),
    sourceUrl: songmid ? `https://y.qq.com/n/ryqq/songDetail/${songmid}` : '',
  };
}

export function selectQqTrack(playlist = {}, config = {}) {
  if (!playlist) return null;

  const cd = playlist.cdlist?.[0] || playlist;
  const songs = Array.isArray(cd.songlist) ? cd.songlist : [];
  if (!songs.length) return null;

  const index = Number.isInteger(config.trackIndex) && config.trackIndex >= 0 && config.trackIndex < songs.length
    ? config.trackIndex
    : 0;

  const track = normalizeQqTrack(songs[index]);
  if (!track.coverUrl && cd.logo) {
    track.coverUrl = cd.logo;
  }
  return track;
}

export function parseLrc(lrcText = '') {
  const timedLines = [];

  for (const rawLine of lrcText.split(/\r?\n/)) {
    const line = rawLine.trim();
    if (!line) continue;

    const matches = [...line.matchAll(/\[(\d+:\d{2}(?:\.\d{1,3})?)\]/g)];
    if (!matches.length) continue;

    const text = line.replace(/\[(?:[^\]]+)\]/g, '').trim();

    for (const match of matches) {
      const start = parseTimestamp(match[1]);
      if (start === null) continue;
      timedLines.push({ start, text });
    }
  }

  timedLines.sort((a, b) => a.start - b.start);

  return timedLines.filter((entry) => entry.text).map((entry) => {
    const next = timedLines.find((candidate) => candidate.start > entry.start);
    return {
      start: entry.start,
      end: next ? next.start : entry.start + 4,
      text: entry.text,
    };
  });
}

export function fetchQqPlaylist(config = {}) {
  if (!config.playlistId) return Promise.resolve(null);

  const params = new URLSearchParams({
    type: '1',
    json: '1',
    utf8: '1',
    onlysong: '0',
    disstid: config.playlistId,
    format: 'json',
    g_tk: '5381',
    loginUin: '0',
    hostUin: '0',
    inCharset: 'utf8',
    outCharset: 'utf-8',
    notice: '0',
    platform: 'yqq.json',
    needNewCode: '0',
  });

  return jsonp(`https://c.y.qq.com/qzone/fcg-bin/fcg_ucc_getcdinfo_byids_cp.fcg?${params.toString()}`);
}

export function buildQqLyricsUrl(songmid) {
  const params = new URLSearchParams({
    format: 'jsonp',
    nobase64: '1',
    songmid,
    g_tk: '5381',
    loginUin: '0',
    hostUin: '0',
    inCharset: 'utf8',
    outCharset: 'utf-8',
    notice: '0',
    platform: 'yqq.json',
    needNewCode: '0',
  });

  return `https://c.y.qq.com/lyric/fcgi-bin/fcg_query_lyric_new.fcg?${params.toString()}`;
}

export function fetchQqLyrics(songmid) {
  if (!songmid) return Promise.resolve(null);

  return jsonp(buildQqLyricsUrl(songmid));
}

export async function resolveQqMusicTrack(config = {}, loaders = {}) {
  const loadPlaylist = loaders.fetchPlaylist || fetchQqPlaylist;
  const loadLyrics = loaders.fetchLyrics || fetchQqLyrics;
  const playlist = await loadPlaylist(config).catch(() => null);
  const track = selectQqTrack(playlist, config);

  if (!track) return null;

  const lyricData = track.songmid ? await loadLyrics(track.songmid).catch(() => null) : null;
  const lyrics = parseLrc(lyricData?.lyric || '');
  const duration = lyrics.length ? lyrics[lyrics.length - 1].end : undefined;

  return {
    mode: 'audio',
    ...track,
    previewUrl: '',
    lyrics,
    duration,
  };
}
