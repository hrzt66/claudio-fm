import test from 'node:test';
import assert from 'node:assert/strict';

import { loadTrackLyrics } from '../src/services/lyricsApi.js';

test('loadTrackLyrics keeps existing track lyrics', async () => {
  const lyrics = [{ start: 0, end: 2, text: 'Already here' }];

  const result = await loadTrackLyrics({
    track: { title: 'Soft Static', artist: 'Demo', lyrics },
    fetchImpl: async () => {
      throw new Error('should not fetch');
    },
  });

  assert.deepEqual(result, lyrics);
});

test('loadTrackLyrics keeps existing episode lyric turns without fetching', async () => {
  const turns = [{ who: 'Novo Amor', start: 18.11, end: 22.26, text: 'Took the breath from my open mouth' }];

  const result = await loadTrackLyrics({
    episodeTurns: turns,
    track: { title: 'Anchor', artist: 'Novo Amor' },
    fetchImpl: async () => {
      throw new Error('should not fetch');
    },
  });

  assert.deepEqual(result, turns);
});

test('loadTrackLyrics searches by title and artist before loading gateway lyrics', async () => {
  const capturedUrls = [];

  const result = await loadTrackLyrics({
    track: { title: '一程山路', artist: '毛不易' },
    fetchImpl: async (url) => {
      capturedUrls.push(url);
      if (url.includes('/api/music/search')) {
        return {
          ok: true,
          json: async () => ({
            tracks: [{ title: '一程山路', artist: '毛不易', songmid: '001' }],
          }),
        };
      }
      return {
        ok: true,
        json: async () => ({
          turns: [
            { who: '毛不易', start: 3.1, end: 7.2, text: '一程山路' },
            { who: '毛不易', start: 7.2, end: 10.8, text: '风雪很深' },
          ],
        }),
      };
    },
  });

  assert.equal(capturedUrls[0], 'http://localhost:8080/api/music/search?q=%E4%B8%80%E7%A8%8B%E5%B1%B1%E8%B7%AF%20%E6%AF%9B%E4%B8%8D%E6%98%93');
  assert.equal(capturedUrls[1], 'http://localhost:8080/api/music/lyrics?songmid=001');
  assert.deepEqual(result.map((turn) => turn.text), ['一程山路', '风雪很深']);
});

test('loadTrackLyrics uses current track songmid without searching again', async () => {
  const capturedUrls = [];

  const result = await loadTrackLyrics({
    track: { title: '爱情转移', artist: '陈奕迅', songmid: '004ff6bV3wHhjt' },
    fetchImpl: async (url) => {
      capturedUrls.push(url);
      assert.doesNotMatch(url, /\/api\/music\/search/);
      return {
        ok: true,
        json: async () => ({
          turns: [{ start: 25.1, end: 31.2, text: '徘徊过多少橱窗' }],
        }),
      };
    },
  });

  assert.equal(capturedUrls[0], 'http://localhost:8080/api/music/lyrics?songmid=004ff6bV3wHhjt');
  assert.deepEqual(result.map((turn) => turn.text), ['徘徊过多少橱窗']);
});

test('loadTrackLyrics falls back to QQ lyrics when gateway lyrics are empty', async () => {
  const result = await loadTrackLyrics({
    track: { title: '一程山路', artist: '毛不易' },
    fetchImpl: async (url) => {
      if (url.includes('/api/music/search')) {
        return {
          ok: true,
          json: async () => ({
            tracks: [{ title: '一程山路', artist: '毛不易', songmid: '001' }],
          }),
        };
      }
      return {
        ok: true,
        json: async () => ({ turns: null }),
      };
    },
    fetchQqLyrics: async () => ({
      lyric: '[00:03.10]青石板留着谁的梦啊\n[00:07.20]一场秋雨 又落一地花',
    }),
  });

  assert.deepEqual(result.map((turn) => turn.text), ['青石板留着谁的梦啊', '一场秋雨 又落一地花']);
});

test('loadTrackLyrics filters lyric credit lines before display', async () => {
  const result = await loadTrackLyrics({
    track: { title: 'K歌之王 AIR (Night Version)', artist: '陈奕迅' },
    fetchImpl: async (url) => {
      if (url.includes('/api/music/search')) {
        return {
          ok: true,
          json: async () => ({ tracks: [{ songmid: '0037CDtL3BCRwb' }] }),
        };
      }
      return {
        ok: true,
        json: async () => ({
          turns: [
            { start: 0, end: 6.36, text: 'K歌之王 AIR (Night Version) - 陈奕迅' },
            { start: 6.36, end: 9.25, text: '曲：陈辉阳' },
            { start: 15.46, end: 22.48, text: '我以为要是唱得用心良苦' },
          ],
        }),
      };
    },
  });

  assert.deepEqual(result.map((turn) => turn.text), ['我以为要是唱得用心良苦']);
});

test('loadTrackLyrics can use a playlist track when the current track is local static', async () => {
  const capturedUrls = [];

  const result = await loadTrackLyrics({
    track: { title: 'Soft Static', artist: 'Local Adapter' },
    playlists: [
      {
        name: 'Focus',
        tracks: [{ title: 'Soft Static', artist: 'Local Adapter' }],
      },
      {
        name: '喜欢',
        tracks: [{ title: '一程山路', artist: '毛不易' }],
      },
    ],
    fetchImpl: async (url) => {
      capturedUrls.push(url);
      if (url.includes('/api/music/search')) {
        return {
          ok: true,
          json: async () => ({
            tracks: [{ title: '一程山路', artist: '毛不易', songmid: '001' }],
          }),
        };
      }
      return {
        ok: true,
        json: async () => ({
          turns: [{ start: 3.1, end: 7.2, text: '青石板留着谁的梦啊' }],
        }),
      };
    },
  });

  assert.equal(capturedUrls[0], 'http://localhost:8080/api/music/search?q=%E4%B8%80%E7%A8%8B%E5%B1%B1%E8%B7%AF%20%E6%AF%9B%E4%B8%8D%E6%98%93');
  assert.equal(result[0].text, '青石板留着谁的梦啊');
});

test('loadTrackLyrics returns an empty list when search has no songmid', async () => {
  const result = await loadTrackLyrics({
    track: { title: 'Unknown', artist: 'Nobody' },
    fetchImpl: async () => ({
      ok: true,
      json: async () => ({ tracks: [] }),
    }),
  });

  assert.deepEqual(result, []);
});
