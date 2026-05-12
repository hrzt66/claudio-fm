import { tokenizeText } from './tokenize.js';

export function buildTimedTurns(turns, duration) {
  return turns.map((turn, index) => {
    const start = clampTime(turn.start ?? 0, duration);
    const fallbackEnd = turns[index + 1]?.start ?? duration;
    const end = Math.max(start, clampTime(turn.end ?? fallbackEnd, duration));
    const tokens = tokenizeText(turn.text);
    const wordCount = tokens.filter((token) => !token.space).length || 1;
    const perWord = Math.max(0.01, (end - start) / wordCount);
    let wordIndex = 0;

    const words = tokens.map((token) => {
      if (token.space) return token;

      const wordStart = start + wordIndex * perWord;
      wordIndex += 1;
      return {
        ...token,
        start: wordStart,
        end: Math.min(wordStart + perWord, end),
      };
    });

    return { ...turn, start, end, words };
  });
}

export function getPlaybackPosition(timedTurns, currentTime) {
  const turnIndex = timedTurns.findIndex((turn) => currentTime >= turn.start && currentTime < turn.end);
  if (turnIndex === -1) return { turnIndex: -1, wordIndex: -1 };

  const wordIndex = timedTurns[turnIndex].words
    .filter((word) => !word.space)
    .findIndex((word) => currentTime >= word.start && currentTime < word.end);

  return { turnIndex, wordIndex };
}

export function clampTime(value, duration) {
  return Math.max(0, Math.min(duration, Number.isFinite(value) ? value : 0));
}
