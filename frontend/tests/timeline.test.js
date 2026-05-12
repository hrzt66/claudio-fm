import test from 'node:test';
import assert from 'node:assert/strict';
import { buildTimedTurns, clampTime, getPlaybackPosition } from '../src/utils/timeline.js';

const turns = [
  { who: 'Mira', start: 0, end: 4, text: 'It is 2:17 in the morning.' },
  { who: 'Mira', start: 4, end: 9, text: 'This is Memory FM.' },
];

test('buildTimedTurns assigns word timings inside each turn', () => {
  const timed = buildTimedTurns(turns, 12);

  assert.equal(timed[0].end, 4);
  assert.equal(timed[0].words.filter((word) => !word.space).length, 6);
  assert.equal(timed[0].words.find((word) => word.text === 'It').start, 0);
  assert.ok(timed[0].words.find((word) => word.text === 'morning.').end <= 4);
});

test('getPlaybackPosition returns current turn and word indexes', () => {
  const timed = buildTimedTurns(turns, 12);

  assert.deepEqual(getPlaybackPosition(timed, 4.5), { turnIndex: 1, wordIndex: 0 });
});

test('clampTime keeps seek values inside duration', () => {
  assert.equal(clampTime(-3, 32), 0);
  assert.equal(clampTime(14, 32), 14);
  assert.equal(clampTime(99, 32), 32);
});
