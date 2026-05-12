export function fetchFromItunes(config = {}) {
  if (!config.searchTerm || typeof window === 'undefined' || typeof document === 'undefined') {
    return Promise.resolve(null);
  }

  return new Promise((resolve) => {
    const callbackName = `__memoryFmItunes_${Date.now()}_${Math.floor(Math.random() * 1000)}`;
    const script = document.createElement('script');
    const cleanup = () => {
      delete window[callbackName];
      script.remove();
    };

    window[callbackName] = (data) => {
      cleanup();
      const track = data?.results?.find((item) => item.previewUrl);
      if (!track) {
        resolve(null);
        return;
      }
      resolve({
        mode: 'audio',
        title: track.trackName,
        artist: track.artistName,
        previewUrl: track.previewUrl,
        sourceUrl: track.trackViewUrl || '',
      });
    };

    script.onerror = () => {
      cleanup();
      resolve(null);
    };
    script.src = `https://itunes.apple.com/search?term=${encodeURIComponent(config.searchTerm)}&limit=${config.limit || 5}&media=music&callback=${callbackName}`;
    document.body.appendChild(script);
  });
}
