import test from 'node:test';
import assert from 'node:assert/strict';
import { isValidEpisode, loadRemoteEpisode } from '../src/services/episodeApi.js';

test('isValidEpisode accepts playable gateway episode shape', () => {
  assert.equal(isValidEpisode({
    station: 'Memory FM',
    frequency: 'FM 87.6',
    title: 'Morning Signal',
    tagline: 'A small broadcast.',
    host: { name: 'Mira', initials: 'M' },
    music: { source: 'local', static: { title: 'Soft Static', artist: 'Local Adapter' } },
    duration: 38,
    turns: [{ who: 'Mira', start: 0, end: 5, text: 'Hello.' }],
  }), true);
});

test('isValidEpisode accepts gateway episodes with lyric turns as the primary transcript', () => {
  assert.equal(isValidEpisode({
    station: 'Memory FM',
    frequency: 'FM 87.6',
    title: 'Late Signal',
    tagline: 'A lyric signal.',
    host: { name: 'Mira', initials: 'M' },
    music: { source: 'qqMusic', static: { title: 'Anchor', artist: 'Novo Amor' } },
    duration: 257,
    turns: [
      { who: 'Novo Amor', start: 18.11, end: 22.26, text: 'Took the breath from my open mouth' },
    ],
  }), true);
});

test('isValidEpisode rejects missing turns', () => {
  assert.equal(isValidEpisode({
    station: 'Memory FM',
    title: 'Morning Signal',
    duration: 38,
    turns: [],
  }), false);
});

test('loadRemoteEpisode returns null when fetch fails', async () => {
  const result = await loadRemoteEpisode({
    locationSearch: '?useRemoteEpisode=1',
    fetchImpl: async () => {
      throw new Error('offline');
    },
  });
  assert.equal(result, null);
});

test('loadRemoteEpisode fetches gateway episode by default', async () => {
  const result = await loadRemoteEpisode({
    fetchImpl: async () => ({
      ok: true,
      json: async () => ({
        station: 'Memory FM',
        title: 'Remote Signal',
        duration: 38,
        turns: [{ who: 'Mira', start: 0, end: 5, text: 'Remote.' }],
      }),
    }),
  });
  assert.equal(result.title, 'Remote Signal');
});

test('loadRemoteEpisode can be disabled from the query string', async () => {
  const result = await loadRemoteEpisode({
    locationSearch: '?useLocalEpisode=1',
    fetchImpl: async () => ({
      ok: true,
      json: async () => ({
        station: 'Memory FM',
        title: 'Remote Signal',
        duration: 38,
        turns: [{ who: 'Mira', start: 0, end: 5, text: 'Remote.' }],
      }),
    }),
  });
  assert.equal(result, null);
});

test('loadRemoteEpisode still supports the legacy remote query flag', async () => {
  const result = await loadRemoteEpisode({
    locationSearch: '?useRemoteEpisode=1',
    fetchImpl: async () => ({
      ok: true,
      json: async () => ({
        station: 'Memory FM',
        title: 'Remote Signal',
        duration: 38,
        turns: [{ who: 'Mira', start: 0, end: 5, text: 'Remote.' }],
      }),
    }),
  });
  assert.equal(result.title, 'Remote Signal');
});
