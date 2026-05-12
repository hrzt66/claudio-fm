import test from 'node:test';
import assert from 'node:assert/strict';
import {
  buildQqLyricsUrl,
  normalizeQqTrack,
  parseLrc,
  resolveQqMusicTrack,
  selectQqTrack,
} from '../src/services/qqMusic.js';

const playlist = {
  cdlist: [
    {
      logo: 'https://example.com/playlist-cover.jpg',
      songlist: [
        {
          songname: '没了你，ta会更快乐。',
          songmid: '000Ocojf0Th77h',
          albumname: '走心短句 | 不想哭 眼泪却藏不住',
          albummid: '002HT9uo0Oub4R',
          singer: [{ name: '胡姗姗' }],
        },
      ],
    },
  ],
};

test('normalizeQqTrack extracts display metadata and source links', () => {
  const track = normalizeQqTrack(playlist.cdlist[0].songlist[0]);

  assert.equal(track.title, '没了你，ta会更快乐。');
  assert.equal(track.artist, '胡姗姗');
  assert.equal(track.songmid, '000Ocojf0Th77h');
  assert.equal(track.album, '走心短句 | 不想哭 眼泪却藏不住');
  assert.equal(track.coverUrl, 'https://y.gtimg.cn/music/photo_new/T002R300x300M000002HT9uo0Oub4R.jpg');
  assert.equal(track.sourceUrl, 'https://y.qq.com/n/ryqq/songDetail/000Ocojf0Th77h');
});

test('selectQqTrack falls back to the first song for invalid indexes', () => {
  const track = selectQqTrack(playlist, { trackIndex: 99 });

  assert.equal(track.title, '没了你，ta会更快乐。');
});

test('parseLrc ignores metadata and calculates lyric line timings', () => {
  const turns = parseLrc('[ti:demo]\n[00:03.98]我想了一晚上\n[00:06.76]可能真的是我做错了\n[00:10.27]');

  assert.deepEqual(turns, [
    { start: 3.98, end: 6.76, text: '我想了一晚上' },
    { start: 6.76, end: 10.27, text: '可能真的是我做错了' },
  ]);
});

test('resolveQqMusicTrack combines selected metadata and parsed lyrics', async () => {
  const track = await resolveQqMusicTrack(
    { playlistId: '8689053633', trackIndex: 0 },
    {
      fetchPlaylist: async () => playlist,
      fetchLyrics: async () => ({
        lyric: '[00:03.98]我想了一晚上\n[00:06.76]可能真的是我做错了',
      }),
    },
  );

  assert.equal(track.title, '没了你，ta会更快乐。');
  assert.equal(track.artist, '胡姗姗');
  assert.equal(track.lyrics.length, 2);
  assert.equal(track.duration, 10.76);
});

test('resolveQqMusicTrack returns null when playlist loading fails', async () => {
  const track = await resolveQqMusicTrack(
    { playlistId: '8689053633', trackIndex: 0 },
    {
      fetchPlaylist: async () => null,
      fetchLyrics: async () => ({ lyric: '[00:00.00]unused' }),
    },
  );

  assert.equal(track, null);
});

test('buildQqLyricsUrl requests jsonp lyrics for script loading', () => {
  const url = buildQqLyricsUrl('000Ocojf0Th77h');

  assert.match(url, /format=jsonp/);
  assert.match(url, /songmid=000Ocojf0Th77h/);
});
