import test from 'node:test';
import assert from 'node:assert/strict';
import { resolveRequestedTrack, resolveRequestedTracks, resolveTrack } from '../src/services/music.js';

test('resolveTrack returns static track when no API source succeeds', async () => {
  const track = await resolveTrack({
    source: 'static',
    static: {
      title: 'Soft Static',
      artist: 'Demo Preview',
      previewUrl: 'https://example.com/preview.m4a',
      sourceUrl: 'https://example.com',
    },
  });

  assert.equal(track.previewUrl, 'https://example.com/preview.m4a');
  assert.equal(track.mode, 'audio');
});

test('resolveTrack returns null when no preview URL is available', async () => {
  const track = await resolveTrack({
    source: 'static',
    static: {
      title: 'Soft Static',
      artist: 'Demo Preview',
      previewUrl: '',
    },
  });

  assert.equal(track, null);
});

test('resolveTrack falls back to static when QQ Music source is unavailable', async () => {
  const track = await resolveTrack({
    source: 'qqMusic',
    qqMusic: {
      playlistId: '',
    },
    static: {
      title: 'Soft Static',
      artist: 'Demo Preview',
      previewUrl: 'https://example.com/fallback.m4a',
      sourceUrl: 'https://example.com/fallback',
    },
  });

  assert.equal(track.title, 'Soft Static');
  assert.equal(track.previewUrl, 'https://example.com/fallback.m4a');
});

test('resolveTrack keeps QQ Music as the audio source when iTunes matching is disabled', async () => {
  const track = await resolveTrack(
    {
      source: 'qqMusic',
      qqMusic: {
        playlistId: '8689053633',
        matchWithItunes: false,
      },
      itunes: {
        limit: 5,
      },
    },
    {
      resolveQqMusicTrack: async () => ({
        mode: 'audio',
        title: '没了你，ta会更快乐。',
        artist: '胡姗姗',
        previewUrl: 'https://ws.stream.qqmusic.qq.com/C400000Ocojf0Th77h.m4a?guid=10000&vkey=test',
        sourceUrl: 'https://y.qq.com/n/ryqq/songDetail/000Ocojf0Th77h',
        lyrics: [{ start: 3.98, end: 6.76, text: '我想了一晚上' }],
        duration: 6.76,
      }),
      fetchFromItunes: async (config) => ({
        mode: 'audio',
        title: config.searchTerm,
        artist: 'Preview Artist',
        previewUrl: 'https://example.com/preview.m4a',
        sourceUrl: 'https://example.com/itunes',
      }),
    },
  );

  assert.equal(track.title, '没了你，ta会更快乐。');
  assert.equal(track.previewUrl, 'https://ws.stream.qqmusic.qq.com/C400000Ocojf0Th77h.m4a?guid=10000&vkey=test');
  assert.equal(track.sourceUrl, 'https://y.qq.com/n/ryqq/songDetail/000Ocojf0Th77h');
  assert.equal(track.lyrics[0].text, '我想了一晚上');
  assert.equal(track.duration, 6.76);
});

test('resolveRequestedTrack searches gateway and resolves a playable URL', async () => {
  const requestedUrls = [];

  const track = await resolveRequestedTrack({
    query: '七里香 周杰伦',
    fetchImpl: async (url) => {
      requestedUrls.push(url);
      if (url.includes('/api/music/search')) {
        return {
          ok: true,
          json: async () => ({
            tracks: [{
              title: '七里香',
              artist: '周杰伦',
              songmid: 'song123',
              mediaMid: 'media456',
              sourceUrl: 'https://y.qq.com/n/ryqq/songDetail/song123',
              duration: 241,
            }],
          }),
        };
      }
      if (url.includes('/api/music/play-url')) {
        return {
          ok: true,
          json: async () => ({ previewUrl: 'https://stream.example/qilixiang.m4a' }),
        };
      }
      throw new Error(`unexpected url ${url}`);
    },
  });

  assert.equal(requestedUrls[0], 'http://localhost:8080/api/music/search?q=%E4%B8%83%E9%87%8C%E9%A6%99%20%E5%91%A8%E6%9D%B0%E4%BC%A6');
  assert.equal(requestedUrls[1], 'http://localhost:8080/api/music/play-url?songmid=song123&mediaMid=media456');
  assert.equal(track.title, '七里香');
  assert.equal(track.artist, '周杰伦');
  assert.equal(track.previewUrl, 'https://stream.example/qilixiang.m4a');
  assert.equal(track.sourceUrl, 'https://y.qq.com/n/ryqq/songDetail/song123');
});

test('resolveRequestedTracks returns multiple playable search results', async () => {
  const requestedUrls = [];

  const tracks = await resolveRequestedTracks({
    query: '晴天 周杰伦',
    fetchImpl: async (url) => {
      requestedUrls.push(url);
      if (url.includes('/api/music/search')) {
        return {
          ok: true,
          json: async () => ({
            tracks: [{
              title: '晴天',
              artist: '周杰伦',
              songmid: 'song1',
              mediaMid: 'media1',
            }, {
              title: '晴天 Live',
              artist: '周杰伦',
              songmid: 'song2',
              mediaMid: 'media2',
            }],
          }),
        };
      }
      if (url.includes('songmid=song1')) {
        return { ok: true, json: async () => ({ previewUrl: 'https://stream.example/sunny.m4a' }) };
      }
      if (url.includes('songmid=song2')) {
        return { ok: true, json: async () => ({ previewUrl: 'https://stream.example/sunny-live.m4a' }) };
      }
      throw new Error(`unexpected url ${url}`);
    },
  });

  assert.equal(requestedUrls.length, 3);
  assert.deepEqual(tracks.map((track) => track.title), ['晴天', '晴天 Live']);
  assert.deepEqual(tracks.map((track) => track.previewUrl), [
    'https://stream.example/sunny.m4a',
    'https://stream.example/sunny-live.m4a',
  ]);
});
