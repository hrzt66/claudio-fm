import { buildTimedTurns } from '../utils/timeline.js';
import { createTranslator } from '../i18n.js';

function mmss(seconds) {
  const safe = Math.max(0, Math.floor(seconds));
  return `${Math.floor(safe / 60)}:${String(safe % 60).padStart(2, '0')}`;
}

export function createTranscript({ container, turns, duration, language = 'en' }) {
  const panel = container.closest?.('.transcript-panel') ?? container;
  const glow = panel ? panel.querySelector?.('.word-glow') ?? document.createElement('div') : null;
  let t = createTranslator(language);
  let timedTurns = [];
  let turnViews = [];
  let lastScrollBucket = -1;
  let currentDuration = duration;

  function render(nextTurns, nextDuration = currentDuration) {
    currentDuration = nextDuration;
    timedTurns = buildTimedTurns(nextTurns, currentDuration);
    turnViews = [];
    lastScrollBucket = -1;
    container.textContent = '';

    if (glow) {
      glow.className = 'word-glow';
      glow.classList.remove('is-visible');
      glow.style.setProperty('--x', '0px');
      glow.style.setProperty('--y', '0px');
      glow.style.setProperty('--glow-width', '0px');
      if (!glow.parentElement) panel.appendChild(glow);
    }

    if (!timedTurns.length) {
      const empty = document.createElement('p');
      empty.className = 'empty-transcript';
      empty.textContent = t('noTranscript');
      container.appendChild(empty);
      return;
    }

    turnViews = timedTurns.map((turn) => {
      const turnEl = document.createElement('section');
      turnEl.className = 'turn pending';

      const head = document.createElement('div');
      head.className = 'turn-head';
      head.textContent = `${turn.who} · ${mmss(turn.start)}`;

      const body = document.createElement('div');
      body.className = 'turn-body';

      const wordViews = turn.words.map((word) => {
        const span = document.createElement('span');
        span.textContent = word.text;
        if (!word.space) span.className = 'word future';
        body.appendChild(span);
        return { span, word };
      });

      turnEl.append(head, body);
      container.appendChild(turnEl);
      return { turn, turnEl, wordViews };
    });
  }

  function scrollActiveTurn(currentTime) {
    const bucket = Math.floor(currentTime / 2);
    if (bucket === lastScrollBucket) return;
    lastScrollBucket = bucket;

    const active = turnViews.find(({ turn }) => currentTime >= turn.start && currentTime < turn.end);
    if (!active) return;
    const desired = active.turnEl.offsetTop - 18;
    container.scrollTo({ top: desired, behavior: 'smooth' });
  }

  function update(currentTime) {
    for (const view of turnViews) {
      const { turn, turnEl, wordViews } = view;
      const isActive = currentTime >= turn.start && currentTime < turn.end;
      const isPending = currentTime < turn.start;
      turnEl.classList.toggle('active', isActive);
      turnEl.classList.toggle('pending', isPending);

      for (const { span, word } of wordViews) {
        if (word.space) continue;
        if (currentTime >= word.end) span.className = 'word said';
        else if (currentTime >= word.start) span.className = 'word current';
        else span.className = 'word future';
      }
    }
    scrollActiveTurn(currentTime);
    updateWordGlow();
  }

  function reset() {
    lastScrollBucket = -1;
    container.scrollTo({ top: 0, behavior: 'auto' });
    update(0);
  }

  function setTurns(nextTurns, nextDuration = currentDuration, currentTime = 0) {
    render(nextTurns, nextDuration);
    update(currentTime);
  }

  function setLanguage(nextLanguage, currentTime = 0) {
    t = createTranslator(nextLanguage);
    render(timedTurns, currentDuration);
    update(currentTime);
  }

  function updateWordGlow() {
    if (!glow || !panel) return;

    const current = container.querySelector('.word.current');
    if (!current) {
      glow.classList.remove('is-visible');
      glow.style.setProperty('--glow-width', '0px');
      return;
    }

    const wordRect = current.getBoundingClientRect();
    const panelRect = panel.getBoundingClientRect();
    const glowWidth = Math.max(36, wordRect.width + 24);
    const x = wordRect.left - panelRect.left + wordRect.width / 2 - glowWidth / 2;
    const y = wordRect.top - panelRect.top + wordRect.height / 2 - 11;

    glow.style.setProperty('--x', `${Math.round(x)}px`);
    glow.style.setProperty('--y', `${Math.round(y)}px`);
    glow.style.setProperty('--glow-width', `${Math.round(glowWidth)}px`);
    glow.classList.add('is-visible');
  }

  render(turns, duration);
  reset();
  return {
    update,
    reset,
    setTurns,
    setLanguage,
    get timedTurns() {
      return timedTurns;
    },
  };
}
