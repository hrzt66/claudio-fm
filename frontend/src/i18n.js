const STORAGE_KEY = 'claudio:language';

const dictionaries = {
  en: {
    brain: 'Brain',
    broadcast: 'Broadcast',
    broadcasting: 'Broadcasting',
    contentView: 'Content view',
    currentLyrics: 'Current lyrics',
    currentSignal: 'Current signal',
    language: 'Language',
    languageChinese: '中文',
    languageEnglish: 'EN',
    listenAgain: 'Listen again',
    listening: 'listening...',
    messageToBrain: 'Message to Brain',
    music: 'Music',
    musicList: 'Music list',
    noTranscript: 'No transcript available',
    offline: 'Offline',
    pause: 'Pause',
    play: 'Play',
    privateBroadcast: 'Private broadcast',
    ready: 'Ready',
    send: 'Send',
    sendToBrain: 'Send to Brain',
    talkToBrain: 'Talk to your brain...',
    thanks: 'Thanks for tuning in.',
    timedTranscript: 'Timed transcript',
    trackCount_one: '1 track',
    trackCount_other: '{count} tracks',
    willBeBack: 'Memory FM will be back when you need it.',
    you: 'You',
    brainSpeaker: 'Brain',
    fallbackSignalError: 'I could not reach the brain signal just now.',
    brainSeedYou: 'Tune a private broadcast for {title}.',
    brainSeedPick: 'I picked {track} by {artist}. {reason}',
    brainSeedOpening: 'Opening line: {line}',
    brainPromptEpisode: 'Current episode: {title}.',
    brainPromptTrack: 'Track: {track} by {artist}.',
    brainPromptAsk: 'Tell me why this broadcast fits me, and keep it short.',
    thisSignal: 'this signal',
    unknown: 'unknown',
  },
  zh: {
    brain: '大脑',
    broadcast: '播报',
    broadcasting: '播放中',
    contentView: '内容视图',
    currentLyrics: '当前歌词',
    currentSignal: '当前信号',
    language: '语言',
    languageChinese: '中文',
    languageEnglish: 'EN',
    listenAgain: '再听一次',
    listening: '正在调谐...',
    messageToBrain: '给脑内频道的消息',
    music: '音乐',
    musicList: '音乐列表',
    noTranscript: '暂无文本',
    offline: '离线',
    pause: '暂停',
    play: '播放',
    privateBroadcast: '私人播报',
    ready: '就绪',
    send: '发送',
    sendToBrain: '发送给脑内频道',
    talkToBrain: '和你的脑内频道说点什么...',
    thanks: '感谢收听。',
    timedTranscript: '时间轴文本',
    trackCount_one: '1 首',
    trackCount_other: '{count} 首',
    willBeBack: '当你需要时，Memory FM 会回来。',
    you: '你',
    brainSpeaker: '脑内',
    fallbackSignalError: '刚才没有连上脑内信号。',
    brainSeedYou: '为 {title} 调一段私人播报。',
    brainSeedPick: '我选了{artist}的《{track}》。{reason}',
    brainSeedOpening: '开场句：{line}',
    brainPromptEpisode: '当前节目：{title}。',
    brainPromptTrack: '曲目：{artist} - {track}。',
    brainPromptAsk: '用当前界面语言简短说明为什么这段播报适合我。',
    thisSignal: '这一段信号',
    unknown: '未知',
  },
};

export function normalizeLanguage(value = '') {
  const language = String(value).trim().toLowerCase();
  if (language.startsWith('zh')) return 'zh';
  return 'en';
}

export function initialLanguage({
  storage = globalThis.localStorage,
  navigatorLanguage = globalThis.navigator?.language || '',
} = {}) {
  try {
    const saved = storage?.getItem?.(STORAGE_KEY);
    if (saved) return normalizeLanguage(saved);
  } catch {
    // Local storage can be unavailable in private or test contexts.
  }
  return normalizeLanguage(navigatorLanguage);
}

export function saveLanguage(language, storage = globalThis.localStorage) {
  try {
    storage?.setItem?.(STORAGE_KEY, normalizeLanguage(language));
  } catch {
    // Persisting language is a convenience, not a requirement.
  }
}

export function createTranslator(language = 'en') {
  const normalized = normalizeLanguage(language);
  const dictionary = dictionaries[normalized] || dictionaries.en;
  return function t(key, values = {}) {
    const template = dictionary[key] ?? dictionaries.en[key] ?? key;
    return template.replace(/\{(\w+)\}/g, (_, name) => String(values[name] ?? ''));
  };
}

export function languageLabel(language) {
  return normalizeLanguage(language) === 'zh' ? '中文' : 'EN';
}
