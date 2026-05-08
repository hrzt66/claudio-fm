import test from 'node:test';
import assert from 'node:assert/strict';
import { createBrainActionExecutor, selectRecommendationTrack } from '../src/services/brainActions.js';

test('createBrainActionExecutor executes whitelisted player and mode actions', () => {
  const calls = [];
  const executor = createBrainActionExecutor({
    player: {
      play: () => calls.push('play'),
      pause: () => calls.push('pause'),
      replay: () => calls.push('replay'),
    },
    setContentMode: (mode) => calls.push(`mode:${mode}`),
  });

  executor([
    { type: 'player_pause' },
    { type: 'player_play' },
    { type: 'player_replay' },
    { type: 'switch_mode', params: { mode: 'music' } },
    { type: 'delete_everything' },
  ]);

  assert.deepEqual(calls, ['pause', 'play', 'replay', 'mode:music']);
});

test('selectRecommendationTrack chooses a slot-specific track', () => {
  const playlists = [{
    name: '喜欢',
    tracks: [
      { title: 'A', artist: 'One' },
      { title: 'B', artist: 'Two' },
      { title: 'C', artist: 'Three' },
    ],
  }];

  assert.equal(selectRecommendationTrack(playlists, 'light').title, 'A');
  assert.equal(selectRecommendationTrack(playlists, 'focus').title, 'B');
  assert.equal(selectRecommendationTrack(playlists, 'night').title, 'C');
});

test('recommend_song switches to music and announces selected track', () => {
  const calls = [];
  const executor = createBrainActionExecutor({
    playlists: [{ name: '喜欢', tracks: [{ title: 'A', artist: 'One' }] }],
    setContentMode: (mode) => calls.push(`mode:${mode}`),
    appendBrainMessage: (message) => calls.push(message.text),
  });

  executor([{ type: 'recommend_song', params: { mood: 'light' } }]);

  assert.deepEqual(calls, ['mode:music', '我先给你放在 A - One 这里。']);
});

test('recommend_song with requested query resolves and loads the requested track', async () => {
  const calls = [];
  const executor = createBrainActionExecutor({
    player: {
      loadTrack: async (track, options) => calls.push(['loadTrack', track.title, track.previewUrl, options]),
    },
    setContentMode: (mode) => calls.push(['mode', mode]),
    appendBrainMessage: (message) => calls.push(['message', message.text]),
    resolveRequestedTrack: async ({ query }) => ({
      title: '七里香',
      artist: '周杰伦',
      previewUrl: `https://stream.example/${encodeURIComponent(query)}.m4a`,
      duration: 241,
    }),
    onTrackChange: (track) => calls.push(['trackChange', track.title]),
  });

  await executor([{ type: 'recommend_song', params: { query: '七里香 周杰伦' } }]);

  assert.deepEqual(calls, [
    ['mode', 'music'],
    ['loadTrack', '七里香', 'https://stream.example/%E4%B8%83%E9%87%8C%E9%A6%99%20%E5%91%A8%E6%9D%B0%E4%BC%A6.m4a', { autoplay: true }],
    ['trackChange', '七里香'],
    ['message', '找到 七里香 - 周杰伦 了，开始放。'],
  ]);
});

test('recommend_song with requested query persists the requested track in queue', async () => {
  const calls = [];
  const executor = createBrainActionExecutor({
    player: {
      loadTrack: async (track, options) => calls.push(['loadTrack', track.title, options]),
    },
    setContentMode: (mode) => calls.push(['mode', mode]),
    appendBrainMessage: (message) => calls.push(['message', message.kind, message.text]),
    resolveRequestedTrack: async () => ({
      title: '七里香',
      artist: '周杰伦',
      previewUrl: 'https://stream.example/q.m4a',
    }),
    persistRequestedTrack: async (track) => {
      calls.push(['persist', track.title]);
      return { currentTrack: { ...track, previewUrl: 'https://gateway.example/q.m4a' } };
    },
    onTrackChange: (track) => calls.push(['trackChange', track.previewUrl]),
  });

  await executor([{ type: 'recommend_song', params: { query: '七里香 周杰伦' } }]);

  assert.deepEqual(calls, [
    ['mode', 'music'],
    ['persist', '七里香'],
    ['loadTrack', '七里香', { autoplay: true }],
    ['trackChange', 'https://gateway.example/q.m4a'],
    ['message', 'song', '找到 七里香 - 周杰伦 了，开始放。'],
  ]);
});

test('recommend_song with multiple requested matches asks the user to choose', async () => {
  const calls = [];
  const executor = createBrainActionExecutor({
    player: {
      loadTrack: async (track) => calls.push(['loadTrack', track.title]),
    },
    setContentMode: (mode) => calls.push(['mode', mode]),
    appendBrainMessage: (message) => calls.push(['message', message.kind, message.text, message.options?.map((option) => option.title)]),
    resolveRequestedTracks: async () => [{
      title: '晴天',
      artist: '周杰伦',
      previewUrl: 'https://stream.example/sunny.m4a',
    }, {
      title: '晴天 Live',
      artist: '周杰伦',
      previewUrl: 'https://stream.example/sunny-live.m4a',
    }],
  });

  await executor([{ type: 'recommend_song', params: { query: '晴天 周杰伦' } }]);

  assert.deepEqual(calls, [
    ['mode', 'music'],
    ['message', 'song_options', '我找到了 2 个版本，选一个开始放。', ['晴天', '晴天 Live']],
  ]);
});

test('multiple requested recommend_song actions are combined into one choice list', async () => {
  const calls = [];
  const executor = createBrainActionExecutor({
    setContentMode: (mode) => calls.push(['mode', mode]),
    appendBrainMessage: (message) => calls.push(['message', message.kind, message.text, message.options?.map((option) => option.title)]),
    resolveRequestedTracks: async ({ query }) => [{
      title: query.split(' ').slice(1).join(' '),
      artist: query.split(' ')[0],
      previewUrl: `https://stream.example/${encodeURIComponent(query)}.m4a`,
    }],
  });

  await executor([
    { type: 'recommend_song', params: { query: '王菲 世界赠予我的' } },
    { type: 'recommend_song', params: { query: 'Novo Amor Anchor' } },
    { type: 'recommend_song', params: { query: '孙燕姿 遇见' } },
  ]);

  assert.deepEqual(calls, [
    ['mode', 'music'],
    ['message', 'song_options', '我找到了 3 首歌，选一首开始放。', ['世界赠予我的', 'Amor Anchor', '遇见']],
  ]);
});
