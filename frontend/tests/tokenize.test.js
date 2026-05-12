import test from 'node:test';
import assert from 'node:assert/strict';
import { tokenizeText } from '../src/utils/tokenize.js';

test('tokenizeText keeps English words and spaces as separate render tokens', () => {
  const tokens = tokenizeText('It is 2:17 in the morning.');

  assert.deepEqual(tokens.map((token) => token.text), [
    'It',
    ' ',
    'is',
    ' ',
    '2:17',
    ' ',
    'in',
    ' ',
    'the',
    ' ',
    'morning.',
  ]);
  assert.equal(tokens.filter((token) => !token.space).length, 6);
});

test('tokenizeText honors slash markers for manual mixed-language segmentation', () => {
  const tokens = tokenizeText('今晚的信号 / is for / you');

  assert.deepEqual(
    tokens.filter((token) => !token.space).map((token) => token.text),
    ['今晚的信号', 'is for', 'you'],
  );
});
