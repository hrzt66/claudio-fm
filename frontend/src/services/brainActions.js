function usableTracks(playlists = []) {
  for (const playlist of playlists) {
    if (Array.isArray(playlist.tracks) && playlist.tracks.length) {
      return playlist.tracks;
    }
  }
  return [];
}

export function selectRecommendationTrack(playlists = [], mood = 'light') {
  const tracks = usableTracks(playlists);
  if (!tracks.length) return null;
  const indexes = {
    light: 0,
    focus: 1,
    night: 2,
    reset: 3,
  };
  return tracks[(indexes[mood] ?? 0) % tracks.length];
}

export function createBrainActionExecutor({
  player = null,
  setContentMode = () => {},
  appendBrainMessage = () => {},
  playlists = [],
  resolveRequestedTrack = async () => null,
  resolveRequestedTracks = null,
  persistRequestedTrack = async (track) => ({ currentTrack: track }),
  onTrackChange = () => {},
  language = 'zh',
} = {}) {
  return async function executeBrainActions(actions = []) {
    if (!Array.isArray(actions)) return;

    const requestedSongActions = actions.filter((action) => {
      if (action?.type !== 'recommend_song') return false;
      const params = action?.params || {};
      return [params.query, params.title, params.artist].filter(Boolean).join(' ').trim();
    });
    if (requestedSongActions.length > 1) {
      await presentRequestedSongChoices(requestedSongActions, {
        setContentMode,
        appendBrainMessage,
        resolveRequestedTracks,
        resolveRequestedTrack,
        language,
      });
    }

    for (const action of actions) {
      const type = action?.type;
      const params = action?.params || {};

      if (type === 'player_play') {
        player?.play?.();
      } else if (type === 'player_pause') {
        player?.pause?.();
      } else if (type === 'player_replay') {
        player?.replay?.();
      } else if (type === 'switch_mode' && ['brain', 'broadcast', 'music'].includes(params.mode)) {
        setContentMode(params.mode);
      } else if (type === 'recommend_song') {
        const requestedQuery = [params.query, params.title, params.artist].filter(Boolean).join(' ').trim();
        if (requestedQuery && requestedSongActions.length > 1) {
          continue;
        }
        if (requestedQuery) {
          setContentMode('music');
          const lookup = {
            query: params.query || requestedQuery,
            title: params.title || '',
            artist: params.artist || '',
          };
          const requestedTracks = typeof resolveRequestedTracks === 'function'
            ? await resolveRequestedTracks(lookup)
            : [];
          if (requestedTracks.length > 1) {
            const optionsText = language === 'en'
              ? `I found ${requestedTracks.length} versions. Choose one to start.`
              : `我找到了 ${requestedTracks.length} 个版本，选一个开始放。`;
            appendBrainMessage({
              who: 'Brain',
              kind: 'song_options',
              text: optionsText,
              options: requestedTracks,
            });
            continue;
          }
          const requestedTrack = requestedTracks[0] || await resolveRequestedTrack(lookup);
          if (requestedTrack?.previewUrl && typeof player?.loadTrack === 'function') {
            const persisted = await persistRequestedTrack(requestedTrack);
            const playableTrack = persisted?.currentTrack || requestedTrack;
            await player.loadTrack(playableTrack, { autoplay: true });
            onTrackChange(playableTrack, persisted?.queue);
            const foundText = language === 'en'
              ? `Found ${requestedTrack.title} - ${requestedTrack.artist || 'Unknown artist'}. Starting it now.`
              : `找到 ${requestedTrack.title} - ${requestedTrack.artist || 'Unknown artist'} 了，开始放。`;
            appendBrainMessage({
              who: 'Brain',
              kind: 'song',
              text: foundText,
            });
          } else {
            const missingText = language === 'en'
              ? 'I could not find a playable version of that song, so I left the current track alone.'
              : '我没找到这首的可播放版本，先不打断现在这首。';
            appendBrainMessage({
              who: 'Brain',
              kind: 'chat',
              text: missingText,
            });
          }
          continue;
        }
        const track = selectRecommendationTrack(playlists, params.mood);
        setContentMode('music');
        if (track?.title) {
          appendBrainMessage({
            who: 'Brain',
            kind: 'song',
            text: `我先给你放在 ${track.title} - ${track.artist || 'Unknown artist'} 这里。`,
          });
        }
      } else if (type === 'remember_preference') {
        appendBrainMessage({
          who: 'Brain',
          kind: 'chat',
          text: '我记下来了。',
        });
      } else if (type === 'weather_today' || type === 'weather_tomorrow') {
        appendBrainMessage({
          who: 'Brain',
          kind: type,
          text: type === 'weather_today' ? '我把今天的天气放在这里。' : '我把明天的天气放在这里。',
        });
      }
    }
  };
}

async function presentRequestedSongChoices(actions, {
  setContentMode,
  appendBrainMessage,
  resolveRequestedTracks,
  resolveRequestedTrack,
  language,
}) {
  setContentMode('music');
  const options = [];

  for (const action of actions) {
    const params = action?.params || {};
    const requestedQuery = [params.query, params.title, params.artist].filter(Boolean).join(' ').trim();
    const lookup = {
      query: params.query || requestedQuery,
      title: params.title || '',
      artist: params.artist || '',
      limit: 1,
    };
    const tracks = typeof resolveRequestedTracks === 'function'
      ? await resolveRequestedTracks(lookup)
      : [];
    const track = tracks[0] || await resolveRequestedTrack(lookup);
    if (track?.previewUrl) {
      options.push(track);
    }
  }

  if (options.length) {
    const optionsText = language === 'en'
      ? `I found ${options.length} tracks. Choose one to start.`
      : `我找到了 ${options.length} 首歌，选一首开始放。`;
    appendBrainMessage({
      who: 'Brain',
      kind: 'song_options',
      text: optionsText,
      options,
    });
    return;
  }

  appendBrainMessage({
    who: 'Brain',
    kind: 'chat',
    text: language === 'en'
      ? 'I could not find playable versions of those songs, so I left the current track alone.'
      : '我没找到这几首的可播放版本，先不打断现在这首。',
  });
}
