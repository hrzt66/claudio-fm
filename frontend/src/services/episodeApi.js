const DEFAULT_GATEWAY = 'http://localhost:8080';
const REMOTE_FLAG = 'useRemoteEpisode=1';
const LOCAL_FLAG = 'useLocalEpisode=1';

export function isValidEpisode(value) {
  return Boolean(
    value
      && typeof value.station === 'string'
      && typeof value.title === 'string'
      && Number(value.duration) > 0
      && Array.isArray(value.turns)
      && value.turns.length > 0
      && value.turns.every((turn) => (
        typeof turn.who === 'string'
        && Number.isFinite(Number(turn.start))
        && Number.isFinite(Number(turn.end))
        && typeof turn.text === 'string'
      )),
  );
}

export async function loadRemoteEpisode({
  gatewayUrl = DEFAULT_GATEWAY,
  fetchImpl = globalThis.fetch,
  locationSearch = globalThis.location?.search || '',
} = {}) {
  if (typeof fetchImpl !== 'function') return null;
  if (locationSearch.includes(LOCAL_FLAG)) return null;

  try {
    const response = await fetchImpl(`${gatewayUrl}/api/now`, {
      headers: { Accept: 'application/json' },
    });
    if (!response.ok) return null;
    const episode = await response.json();
    return isValidEpisode(episode) ? episode : null;
  } catch {
    return null;
  }
}
