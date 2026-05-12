const DEFAULT_GATEWAY = 'http://localhost:8080';

export function isValidPlaylists(value) {
  return Array.isArray(value)
    && value.every((playlist) => (
      typeof playlist?.name === 'string'
      && Array.isArray(playlist.tracks)
      && playlist.tracks.every((track) => (
        typeof track?.title === 'string'
        && typeof track?.artist === 'string'
      ))
    ));
}

export async function loadProfilePlaylists({
  gatewayUrl = DEFAULT_GATEWAY,
  fetchImpl = globalThis.fetch,
} = {}) {
  if (typeof fetchImpl !== 'function') return [];

  try {
    const response = await fetchImpl(`${gatewayUrl}/api/taste`, {
      headers: { Accept: 'application/json' },
    });
    if (!response.ok) return [];
    const profile = await response.json();
    return isValidPlaylists(profile?.playlists) ? profile.playlists : [];
  } catch {
    return [];
  }
}
