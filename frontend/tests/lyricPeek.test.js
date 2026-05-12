import test from 'node:test';
import assert from 'node:assert/strict';

import { createLyricPeek } from '../src/components/lyricPeek.js';

class FakeClassList {
  constructor(element) {
    this.element = element;
  }

  add(...classes) {
    const next = new Set(this.element.className.split(/\s+/).filter(Boolean));
    for (const className of classes) next.add(className);
    this.element.className = [...next].join(' ');
  }

  contains(className) {
    return this.element.className.split(/\s+/).includes(className);
  }
}

class FakeElement {
  constructor(tagName) {
    this.tagName = tagName.toUpperCase();
    this.children = [];
    this.className = '';
    this.textContent = '';
    this.scrollLeft = 0;
    this.scrollWidth = 160;
    this.clientWidth = 100;
    this.classList = new FakeClassList(this);
  }

  append(...children) {
    for (const child of children) this.appendChild(child);
  }

  appendChild(child) {
    this.children.push(child);
    return child;
  }

  querySelectorAll(selector) {
    const matches = [];

    function visit(node) {
      if (node.matches(selector)) matches.push(node);
      for (const child of node.children) visit(child);
    }

    visit(this);
    return matches;
  }

  matches(selector) {
    if (!selector.startsWith('.')) return false;
    return selector.split('.').filter(Boolean).every((className) => this.classList.contains(className));
  }
}

globalThis.document ??= {
  createElement(tagName) {
    return new FakeElement(tagName);
  },
};

const turns = [
  { who: 'Mira', start: 0, end: 4, text: 'First line' },
  { who: 'Mira', start: 4, end: 9, text: 'Middle line' },
  { who: 'Mira', start: 9, end: 13, text: 'Last line' },
];

test('createLyricPeek renders previous current and next lyric lines', () => {
  const container = document.createElement('div');
  const peek = createLyricPeek({ container, turns, duration: 13 });

  peek.update(5);

  const lines = container.querySelectorAll('.lyric-peek-line');
  assert.deepEqual(lines.map((line) => line.textContent), ['First line', 'Middle line', 'Last line']);
  assert.equal(lines[0].classList.contains('is-ghost'), true);
  assert.equal(lines[1].classList.contains('is-current'), true);
  assert.equal(lines[2].classList.contains('is-ghost'), true);
});

test('createLyricPeek keeps the current line centered at the first lyric', () => {
  const container = document.createElement('div');
  const peek = createLyricPeek({ container, turns, duration: 13 });

  peek.update(1);

  const lines = container.querySelectorAll('.lyric-peek-line');
  assert.deepEqual(lines.map((line) => line.textContent), ['', 'First line', 'Middle line']);
});

test('createLyricPeek auto-scrolls the current line based on lyric progress', () => {
  const container = document.createElement('div');
  const peek = createLyricPeek({ container, turns, duration: 13 });
  const lines = container.querySelectorAll('.lyric-peek-line');

  lines[1].scrollWidth = 220;
  lines[1].clientWidth = 100;
  peek.update(6.5);

  assert.equal(lines[1].scrollLeft, 60);
});

test('createLyricPeek resets horizontal scroll when the active lyric changes', () => {
  const container = document.createElement('div');
  const peek = createLyricPeek({ container, turns, duration: 13 });
  const lines = container.querySelectorAll('.lyric-peek-line');

  lines[1].scrollWidth = 220;
  lines[1].clientWidth = 100;
  peek.update(6.5);
  assert.equal(lines[1].scrollLeft, 60);

  peek.update(9.1);
  assert.equal(lines[1].scrollLeft, 3);
});
