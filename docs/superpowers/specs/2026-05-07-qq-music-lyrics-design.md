# QQ Music Lyrics Integration Design

## Goal

Turn the current single-episode Memory FM page into a QQ Music playlist lyric radio mode for the public playlist:

`https://y.qq.com/n/ryqq_v2/playlist/8689053633`

The app should load one track from the playlist, show the QQ Music track metadata, fetch its timed lyrics, and drive the existing transcript UI from those lyrics. Real audio playback remains best-effort because QQ Music audio URLs are not stable for a pure frontend static app.

## Confirmed Source Behavior

The public QQ Music playlist endpoint returns metadata for playlist `8689053633`, including playlist name, cover image, song count, song names, singers, album names, song IDs, and song mids.

The QQ Music lyric endpoint returns standard LRC text for at least the first playlist track. The response can be requested with `nobase64=1`, which avoids base64 decoding in the browser. A representative lyric payload includes timestamped lines such as:

```text
[00:03.98]我想了一晚上
[00:06.76]可能真的是我做错了
```

## User Experience

On page load:

1. Resolve `episode.music.source === 'qqMusic'`.
2. Fetch the configured QQ Music playlist.
3. Pick a track by `trackIndex`; optionally support `random: true` later.
4. Fetch timed lyrics for the selected track.
5. Replace the current static transcript turns with lyric-derived turns.
6. Show the selected track title and artist in the player.
7. Try to find an iTunes preview using the QQ track name and singer.
8. If a preview URL is found, play real preview audio; otherwise keep the existing simulated timeline.

The lyric experience should work even when real audio is unavailable.

## Architecture

### `src/services/qqMusic.js`

Add a browser-friendly QQ Music service with these responsibilities:

- `fetchQqPlaylist(config)`: fetch public playlist data by `playlistId`.
- `fetchQqLyrics(songmid)`: fetch LRC lyrics for a QQ Music song.
- `parseLrc(lrcText)`: convert timestamped LRC text into transcript turns.
- `selectQqTrack(playlist, config)`: select the configured track and normalize metadata.

The service should use JSONP rather than `fetch` so it can work from a static browser page despite QQ Music response headers. It should expose pure parsing helpers so Node tests can cover behavior without DOM network calls.

### `src/services/music.js`

Extend `resolveTrack(config)` with a `qqMusic` branch:

1. Fetch and normalize the QQ playlist track.
2. Fetch and parse lyrics.
3. Try iTunes matching when `matchWithItunes !== false`.
4. Return a track object:

```js
{
  mode: 'audio',
  title,
  artist,
  previewUrl,
  sourceUrl,
  coverUrl,
  lyrics,
  duration
}
```

If QQ playlist or lyric loading fails, return `null` so existing fallback behavior remains intact.

### `src/data/episode.js`

Configure QQ Music as the primary source:

```js
music: {
  source: 'qqMusic',
  qqMusic: {
    playlistId: '8689053633',
    trackIndex: 0,
    matchWithItunes: true
  },
  itunes: {
    limit: 5
  },
  static: {
    title: 'Soft Static',
    artist: 'Demo Preview',
    previewUrl: '',
    sourceUrl: ''
  }
}
```

Keep the current static transcript as a fallback when no timed lyrics are available.

### `src/main.js`

After `resolveTrack(episode.music)`:

- Update track metadata from the resolved QQ Music track.
- If `track.lyrics` has turns, use those turns instead of `episode.turns`.
- If `track.duration` is available, use it as the player and scrubber duration.
- Otherwise keep `episode.duration`.

This keeps the existing transcript, scrubber, waveform, and player components unchanged.

## Data Model

Normalized QQ Music track:

```js
{
  title: '没了你，ta会更快乐。',
  artist: '胡姗姗',
  songmid: '000Ocojf0Th77h',
  album: '走心短句 | 不想哭 眼泪却藏不住',
  coverUrl: 'https://y.gtimg.cn/music/photo_new/T002R300x300M000002HT9uo0Oub4R.jpg',
  sourceUrl: 'https://y.qq.com/n/ryqq/songDetail/000Ocojf0Th77h'
}
```

Parsed lyric turns:

```js
[
  { who: '胡姗姗', start: 3.98, end: 6.76, text: '我想了一晚上' },
  { who: '胡姗姗', start: 6.76, end: 10.27, text: '可能真的是我做错了' }
]
```

The final lyric line should end a few seconds after its start if no next timestamp exists.

## Error Handling

- Missing playlist ID: return `null`.
- QQ playlist unavailable: return `null` and allow static fallback.
- Track index out of range: use track `0`.
- Missing songmid: return the normalized track without lyrics.
- Empty or unavailable lyrics: keep the static transcript.
- iTunes matching failure: return QQ metadata and lyrics with an empty `previewUrl`, causing the existing player to simulate time.
- Audio load failure after a preview URL is returned: existing player error handling switches to simulated time.

No visible error state is required for users. The radio should still feel intentional when external services fail.

## Testing

Add focused Node tests for pure helpers:

- QQ playlist normalization extracts title, artist, songmid, album, source URL, and cover URL.
- LRC parsing ignores metadata tags and converts timestamps to seconds.
- LRC parsing calculates line end times from the next lyric line.
- Track selection falls back to the first song when `trackIndex` is invalid.
- `resolveTrack` keeps returning static fallback when QQ Music fails.

Browser JSONP behavior can remain thin and manually verified because the existing test suite runs in Node without a DOM.

## Scope Boundaries

This design does not add a backend, login, private playlist access, or direct QQ Music audio playback. It only uses public playlist and lyric data, with audio playback best-effort through existing preview/fallback behavior.
