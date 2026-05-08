import test from 'node:test';
import assert from 'node:assert/strict';

import { createMusicList } from '../src/components/musicList.js';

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
    this.attributes = new Map();
    this.className = '';
    this.textContent = '';
    this.classList = new FakeClassList(this);
  }

  append(...children) {
    for (const child of children) this.appendChild(child);
  }

  appendChild(child) {
    this.children.push(child);
    return child;
  }

  setAttribute(name, value) {
    this.attributes.set(name, String(value));
  }

  getAttribute(name) {
    return this.attributes.get(name) ?? null;
  }

  querySelector(selector) {
    return this.querySelectorAll(selector)[0] ?? null;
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

test('createMusicList renders playlist title, count, tracks, and current track state', () => {
  const container = document.createElement('div');

  createMusicList({
    container,
    playlists: [
      {
        name: '喜欢',
        tracks: [
          { title: '世界赠予我的', artist: '王菲' },
          { title: '一程山路', artist: '毛不易' },
        ],
      },
    ],
    currentTrack: { title: '一程山路', artist: '毛不易' },
  });

  assert.equal(container.querySelector('.music-list-title').textContent, '喜欢');
  assert.equal(container.querySelector('.music-list-count').textContent, '2 tracks');
  assert.deepEqual(
    container.querySelectorAll('.music-track-title').map((node) => node.textContent),
    ['世界赠予我的', '一程山路'],
  );
  assert.deepEqual(
    container.querySelectorAll('.music-track-artist').map((node) => node.textContent),
    ['王菲', '毛不易'],
  );

  const current = container.querySelector('.music-track.is-current');
  assert.equal(current.getAttribute('aria-current'), 'true');
  assert.equal(current.querySelector('.music-track-title').textContent, '一程山路');
});

test('createMusicList falls back to static episode track when no playlists are provided', () => {
  const container = document.createElement('div');

  createMusicList({
    container,
    playlists: [],
    currentTrack: { title: 'Soft Static', artist: 'Demo Preview' },
  });

  assert.equal(container.querySelector('.music-list-title').textContent, 'Current signal');
  assert.equal(container.querySelector('.music-list-count').textContent, '1 track');
  assert.equal(container.querySelector('.music-track-title').textContent, 'Soft Static');
  assert.equal(container.querySelector('.music-track-artist').textContent, 'Demo Preview');
});

test('createMusicList renders queue when provided', () => {
  const container = document.createElement('div');

  createMusicList({
    container,
    queue: {
      slot: 'afternoon',
      tracks: [
        { title: 'A', artist: 'One' },
        { title: 'B', artist: 'Two' },
      ],
    },
    currentTrack: { title: 'A', artist: 'One' },
  });

  assert.equal(container.querySelector('.music-list-title').textContent, 'Afternoon queue');
  assert.equal(container.querySelector('.music-list-count').textContent, '2 tracks');
  assert.deepEqual(
    container.querySelectorAll('.music-track-title').map((node) => node.textContent),
    ['A', 'B'],
  );
});

test('createMusicList localizes fallback title and count', () => {
  const container = document.createElement('div');

  createMusicList({
    container,
    playlists: [],
    currentTrack: { title: 'Soft Static', artist: 'Demo Preview' },
    language: 'zh',
  });

  assert.equal(container.querySelector('.music-list-title').textContent, '当前信号');
  assert.equal(container.querySelector('.music-list-count').textContent, '1 首');
});
