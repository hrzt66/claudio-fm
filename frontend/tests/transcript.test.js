import test from 'node:test';
import assert from 'node:assert/strict';

import { createTranscript } from '../src/components/transcript.js';

class FakeClassList {
  constructor(element) {
    this.element = element;
  }

  add(...classes) {
    const next = new Set(this.element.className.split(/\s+/).filter(Boolean));
    for (const className of classes) next.add(className);
    this.element.className = [...next].join(' ');
  }

  remove(...classes) {
    const next = new Set(this.element.className.split(/\s+/).filter(Boolean));
    for (const className of classes) next.delete(className);
    this.element.className = [...next].join(' ');
  }

  contains(className) {
    return this.element.className.split(/\s+/).includes(className);
  }

  toggle(className, force) {
    const shouldAdd = force ?? !this.contains(className);
    if (shouldAdd) this.add(className);
    else this.remove(className);
  }
}

class FakeStyle {
  constructor() {
    this.values = new Map();
  }

  setProperty(name, value) {
    this.values.set(name, value);
  }

  getPropertyValue(name) {
    return this.values.get(name) ?? '';
  }
}

class FakeElement {
  constructor(tagName) {
    this.tagName = tagName.toUpperCase();
    this.children = [];
    this.parentElement = null;
    this.className = '';
    this.textContent = '';
    this.style = new FakeStyle();
    this.classList = new FakeClassList(this);
    this.offsetTop = 0;
    this.scrollTop = 0;
    this.rect = { left: 0, top: 0, width: 0, height: 0 };
  }

  append(...children) {
    for (const child of children) this.appendChild(child);
  }

  appendChild(child) {
    child.parentElement = this;
    this.children.push(child);
    return child;
  }

  closest(selector) {
    for (let node = this; node; node = node.parentElement) {
      if (node.matches(selector)) return node;
    }
    return null;
  }

  matches(selector) {
    if (!selector.startsWith('.')) return false;
    return this.classList.contains(selector.slice(1));
  }

  querySelector(selector) {
    return this.querySelectorAll(selector)[0] ?? null;
  }

  querySelectorAll(selector) {
    const selectors = selector.split('.').filter(Boolean);
    const matches = [];

    function visit(node) {
      if (selectors.every((className) => node.classList.contains(className))) {
        matches.push(node);
      }

      for (const child of node.children) visit(child);
    }

    visit(this);
    return matches;
  }

  getBoundingClientRect() {
    return this.rect;
  }

  scrollTo(options) {
    this.scrollTop = options.top;
  }
}

globalThis.document ??= {
  createElement(tagName) {
    return new FakeElement(tagName);
  },
};

test('createTranscript adds word glow and positions it on current word updates', () => {
  const panel = document.createElement('div');
  panel.className = 'transcript-panel';
  panel.scrollTop = 30;
  panel.rect = { left: 100, top: 200, width: 320, height: 220 };

  const container = document.createElement('div');
  container.className = 'transcript-scroll';
  panel.appendChild(container);

  const transcript = createTranscript({
    container,
    turns: [{ who: 'Mira', start: 0, end: 4, text: 'Ink memory' }],
    duration: 4,
  });

  const glow = panel.querySelector('.word-glow');
  assert.ok(glow);

  const firstWord = container.querySelector('.word');
  firstWord.rect = { left: 130, top: 245, width: 40, height: 18 };

  transcript.update(0.5);

  assert.equal(glow.style.getPropertyValue('--x'), '18px');
  assert.equal(glow.style.getPropertyValue('--y'), '43px');
  assert.equal(glow.style.getPropertyValue('--glow-width'), '64px');
  assert.equal(glow.classList.contains('is-visible'), true);
});

test('createTranscript fully hides the glow when playback has no active word', () => {
  const panel = document.createElement('div');
  panel.className = 'transcript-panel';
  panel.rect = { left: 100, top: 200, width: 320, height: 220 };

  const container = document.createElement('div');
  container.className = 'transcript-scroll';
  panel.appendChild(container);

  const transcript = createTranscript({
    container,
    turns: [{ who: 'Mira', start: 0, end: 4, text: 'Ink memory' }],
    duration: 4,
  });

  const glow = panel.querySelector('.word-glow');
  const firstWord = container.querySelector('.word');
  firstWord.rect = { left: 130, top: 245, width: 40, height: 18 };

  transcript.update(0.5);
  assert.equal(glow.classList.contains('is-visible'), true);
  assert.equal(glow.style.getPropertyValue('--glow-width'), '64px');

  transcript.update(4);

  assert.equal(glow.classList.contains('is-visible'), false);
  assert.equal(glow.style.getPropertyValue('--glow-width'), '0px');
});
