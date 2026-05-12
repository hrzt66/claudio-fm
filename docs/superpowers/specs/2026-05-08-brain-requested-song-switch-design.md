# Brain Requested Song Switch Design

Date: 2026-05-08

## Goal

Let the user ask Brain to play a specific song, then have the app search for that song, switch the current player source, and start playback.

## Current Gap

Brain can return `recommend_song`, but today that action only carries a broad mood such as `light` or `focus`. The frontend handles it by selecting a local playlist track and posting a chat message. The player also has no public method for replacing its current track after creation, so a found song cannot become the active audio source.

## Approved Approach

Reuse the existing `recommend_song` action and add optional song intent parameters:

```json
{
  "type": "recommend_song",
  "params": {
    "query": "七里香 周杰伦",
    "title": "七里香",
    "artist": "周杰伦"
  }
}
```

When these fields are present, the frontend treats the action as a requested-song switch.

## Behavior

- Brain should emit `recommend_song` with `query`, `title`, or `artist` when the user asks to play a named song or artist-song pair.
- The frontend searches `/api/music/search?q=...`.
- The frontend uses the first returned track.
- The frontend resolves a playable URL through `/api/music/play-url`.
- The player replaces its current source and autoplays.
- The UI switches to the music panel and updates the displayed track title and artist.
- If lyrics are available through `/api/music/lyrics`, the lyric view and transcript update.
- If search or play URL fails, Brain posts a gentle failure message and leaves the current player untouched.

## Boundaries

- No new action type.
- No playlist persistence.
- No queue management.
- No multi-result song picker.
- No backend playback state.

## Test Coverage

- Frontend action executor searches by requested song query and calls `player.loadTrack`.
- Player exposes `loadTrack` and updates audio source, duration, and state.
- Brain prompt tells the model how to include requested song parameters.
- Rule fallback can parse simple Chinese song requests into `recommend_song` with `query`.
