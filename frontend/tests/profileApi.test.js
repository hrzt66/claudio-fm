import test from 'node:test';
import assert from 'node:assert/strict';

import { isValidPlaylists, loadProfilePlaylists } from '../src/services/profileApi.js';

test('isValidPlaylists accepts playlist arrays with displayable tracks', () => {
  assert.equal(isValidPlaylists([
    {
      name: '喜欢',
      source: 'local',
      tracks: [{ title: '世界赠予我的', artist: '王菲' }],
    },
  ]), true);
});

test('isValidPlaylists rejects tracks without title or artist', () => {
  assert.equal(isValidPlaylists([
    {
      name: '喜欢',
      tracks: [{ title: '世界赠予我的' }],
    },
  ]), false);
});

test('loadProfilePlaylists fetches playlists from the gateway taste endpoint', async () => {
  let capturedUrl = '';

  const playlists = await loadProfilePlaylists({
    fetchImpl: async (url) => {
      capturedUrl = url;
      return {
        ok: true,
        json: async () => ({
          playlists: [
            {
              name: '喜欢',
              source: 'local',
              tracks: [{ title: '世界赠予我的', artist: '王菲' }],
            },
          ],
        }),
      };
    },
  });

  assert.equal(capturedUrl, 'http://localhost:8080/api/taste');
  assert.equal(playlists[0].name, '喜欢');
  assert.equal(playlists[0].tracks[0].title, '世界赠予我的');
});

test('loadProfilePlaylists returns an empty list when the gateway is unavailable', async () => {
  const playlists = await loadProfilePlaylists({
    fetchImpl: async () => ({ ok: false }),
  });

  assert.deepEqual(playlists, []);
});
