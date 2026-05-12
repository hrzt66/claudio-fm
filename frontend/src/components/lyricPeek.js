import { buildTimedTurns } from '../utils/timeline.js';

function currentTurnIndex(timedTurns, currentTime) {
  const active = timedTurns.findIndex((turn) => currentTime >= turn.start && currentTime < turn.end);
  if (active !== -1) return active;
  if (currentTime >= timedTurns.at(-1)?.end) return timedTurns.length - 1;
  return 0;
}

function lineText(timedTurns, index) {
  return timedTurns[index]?.text || '';
}

function scrollCurrentLine(line, turn, currentTime) {
  if (!line || !turn) return;

  const maxScroll = Math.max(0, (line.scrollWidth || 0) - (line.clientWidth || 0));
  if (!maxScroll) {
    line.scrollLeft = 0;
    return;
  }

  const duration = Math.max(0.01, turn.end - turn.start);
  const progress = Math.max(0, Math.min(1, (currentTime - turn.start) / duration));
  line.scrollLeft = Math.round(maxScroll * progress);
}

export function createLyricPeek({ container, turns, duration }) {
  let timedTurns = buildTimedTurns(turns, duration);
  let currentDuration = duration;
  container.textContent = '';

  const lines = ['previous', 'current', 'next'].map((slot) => {
    const line = document.createElement('div');
    line.className = `lyric-peek-line ${slot === 'current' ? 'is-current' : 'is-ghost'}`;
    container.appendChild(line);
    return line;
  });

  function update(currentTime) {
    if (!timedTurns.length) return;

    const index = currentTurnIndex(timedTurns, currentTime);
    lines[0].textContent = lineText(timedTurns, index - 1);
    lines[1].textContent = lineText(timedTurns, index);
    lines[2].textContent = lineText(timedTurns, index + 1);
    lines[0].scrollLeft = 0;
    lines[2].scrollLeft = 0;
    scrollCurrentLine(lines[1], timedTurns[index], currentTime);
  }

  function setTurns(nextTurns, nextDuration = currentDuration, currentTime = 0) {
    currentDuration = nextDuration;
    timedTurns = buildTimedTurns(nextTurns, currentDuration);
    update(currentTime);
  }

  update(0);
  return {
    update,
    setTurns,
    get timedTurns() {
      return timedTurns;
    },
  };
}
