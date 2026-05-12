import test from 'node:test';
import assert from 'node:assert/strict';

import { createTranslator, initialLanguage, normalizeLanguage } from '../src/i18n.js';

test('normalizeLanguage supports Chinese and English', () => {
  assert.equal(normalizeLanguage('zh-CN'), 'zh');
  assert.equal(normalizeLanguage('en-US'), 'en');
});

test('initialLanguage prefers saved language before browser language', () => {
  const storage = { getItem: () => 'en' };
  assert.equal(initialLanguage({ storage, navigatorLanguage: 'zh-CN' }), 'en');
});

test('createTranslator renders interpolated Chinese strings', () => {
  const t = createTranslator('zh');
  assert.equal(t('brainSeedPick', { artist: '王菲', track: '世界赠予我的', reason: '很合适。' }), '我选了王菲的《世界赠予我的》。很合适。');
});
