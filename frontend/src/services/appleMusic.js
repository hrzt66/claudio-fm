export async function fetchFromAppleMusic(config = {}) {
  if (!config.developerToken || !config.playlistId) return null;
  if (typeof window === 'undefined' || !window.MusicKit) return null;

  const music = await window.MusicKit.configure({
    developerToken: config.developerToken,
    app: { name: 'Memory FM', build: '1.0.0' },
  });
  const playlist = await music.api.playlist(config.playlistId, {
    storefront: config.storefront || 'us',
  });
  const tracks = playlist?.relationships?.tracks?.data || [];
  const selected = tracks[config.trackIndex || 0];
  const preview = selected?.attributes?.previews?.[0]?.url;
  if (!preview) return null;

  return {
    mode: 'audio',
    title: selected.attributes.name,
    artist: selected.attributes.artistName,
    previewUrl: preview,
    sourceUrl: selected.attributes.url || '',
  };
}
