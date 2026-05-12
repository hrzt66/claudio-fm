import test from 'node:test';
import assert from 'node:assert/strict';
import { loadBrainChat, loadBrainChatHistory, normalizeBrainMessage } from '../src/services/chatApi.js';

test('loadBrainChat posts a message to the gateway brain chat endpoint', async () => {
  let capturedUrl = '';
  let capturedBody = null;

  const result = await loadBrainChat({
    message: 'Tune this broadcast.',
    displayLanguage: 'en',
    fetchImpl: async (url, options) => {
      capturedUrl = url;
      capturedBody = JSON.parse(options.body);
      return {
        ok: true,
        json: async () => ({
          reply: 'I will keep the room quiet.',
          episode: { title: 'Late Signal' },
        }),
      };
    },
  });

  assert.equal(capturedUrl, 'http://localhost:8080/api/chat');
  assert.equal(capturedBody.message, 'Tune this broadcast.');
  assert.equal(capturedBody.displayLanguage, 'en');
  assert.equal(result.reply, 'I will keep the room quiet.');
});

test('loadBrainChat returns null when the gateway chat fails', async () => {
  const result = await loadBrainChat({
    message: 'Tune this broadcast.',
    fetchImpl: async () => ({ ok: false }),
  });

  assert.equal(result, null);
});

test('loadBrainChatHistory reads today conversation from gateway', async () => {
  const result = await loadBrainChatHistory({
    fetchImpl: async (url) => {
      assert.equal(url, 'http://localhost:8080/api/chat/today');
      return {
        ok: true,
        json: async () => ({ messages: [{ id: 'm1', role: 'brain', kind: 'song', text: '放一首轻的。' }] }),
      };
    },
  });

  assert.equal(result.messages[0].text, '放一首轻的。');
});

test('normalizeBrainMessage maps roles to existing speaker labels', () => {
  assert.equal(normalizeBrainMessage({ role: 'user', text: 'hi' }).who, 'You');
  assert.equal(normalizeBrainMessage({ role: 'brain', text: 'hi' }).who, 'Brain');
});
