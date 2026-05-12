const DEFAULT_GATEWAY = 'http://localhost:8080';

export function normalizeBrainMessage(message = {}) {
  return {
    ...message,
    who: message.role === 'user' ? 'You' : 'Brain',
    text: typeof message.text === 'string' ? message.text : '',
    kind: typeof message.kind === 'string' ? message.kind : 'chat',
  };
}

export async function loadBrainChatHistory({
  gatewayUrl = DEFAULT_GATEWAY,
  fetchImpl = globalThis.fetch,
} = {}) {
  if (typeof fetchImpl !== 'function') return { messages: [] };

  try {
    const response = await fetchImpl(`${gatewayUrl}/api/chat/today`);
    if (!response.ok) return { messages: [] };
    const result = await response.json();
    return {
      ...result,
      messages: Array.isArray(result?.messages) ? result.messages : [],
    };
  } catch {
    return { messages: [] };
  }
}

export async function loadBrainChat({
  message,
  displayLanguage = '',
  gatewayUrl = DEFAULT_GATEWAY,
  fetchImpl = globalThis.fetch,
} = {}) {
  if (typeof fetchImpl !== 'function') return null;

  try {
    const response = await fetchImpl(`${gatewayUrl}/api/chat`, {
      method: 'POST',
      headers: {
        Accept: 'application/json',
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ message, displayLanguage }),
    });
    if (!response.ok) return null;
    const result = await response.json();
    return typeof result?.reply === 'string' ? result : null;
  } catch {
    return null;
  }
}
