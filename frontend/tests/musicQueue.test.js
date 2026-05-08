import test from 'node:test';
import assert from 'node:assert/strict';
import {
  loadMusicQueue,
  nextMusicQueueTrack,
  persistRequestedTrack,
  normalizeMusicQueueResponse,
} from '../src/services/musicQueue.js';

test('normalizeMusicQueueResponse returns queue and current track', () => {
  const result = normalizeMusicQueueResponse({
    queue: {
      slot: 'afternoon',
      currentIndex: 1,
      tracks: [
        { title: 'A', artist: 'One' },
        { title: 'B', artist: 'Two' },
      ],
    },
  });

  assert.equal(result.currentTrack.title, 'B');
  assert.equal(result.queue.tracks.length, 2);
});

test('loadMusicQueue fetches gateway queue', async () => {
  const urls = [];
  const result = await loadMusicQueue({
    gatewayUrl: 'http://gateway.test',
    fetchImpl: async (url) => {
      urls.push(url);
      return {
        ok: true,
        json: async () => ({
          queue: { slot: 'night', currentIndex: 0, tracks: [{ title: 'Anchor', artist: 'Novo Amor' }] },
          currentTrack: { title: 'Anchor', artist: 'Novo Amor' },
        }),
      };
    },
  });

  assert.deepEqual(urls, ['http://gateway.test/api/music/queue']);
  assert.equal(result.currentTrack.title, 'Anchor');
});

test('nextMusicQueueTrack posts to next endpoint', async () => {
  const calls = [];
  const result = await nextMusicQueueTrack({
    gatewayUrl: 'http://gateway.test',
    fetchImpl: async (url, options) => {
      calls.push([url, options.method]);
      return {
        ok: true,
        json: async () => ({
          queue: { slot: 'night', currentIndex: 0, tracks: [{ title: '十年', artist: '陈奕迅' }] },
        }),
      };
    },
  });

  assert.deepEqual(calls, [['http://gateway.test/api/music/queue/next', 'POST']]);
  assert.equal(result.currentTrack.title, '十年');
});

test('persistRequestedTrack posts resolved track to request endpoint', async () => {
  const bodies = [];
  const result = await persistRequestedTrack({
    track: { title: '七里香', artist: '周杰伦', previewUrl: 'https://stream.example/q.m4a' },
    gatewayUrl: 'http://gateway.test',
    fetchImpl: async (url, options) => {
      bodies.push(JSON.parse(options.body));
      return {
        ok: true,
        json: async () => ({
          queue: { slot: 'afternoon', currentIndex: 0, tracks: [{ title: '七里香', artist: '周杰伦' }] },
        }),
      };
    },
  });

  assert.equal(bodies[0].track.title, '七里香');
  assert.equal(result.currentTrack.title, '七里香');
});
