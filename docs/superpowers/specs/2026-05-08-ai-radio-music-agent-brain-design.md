# AI Radio Music Agent Brain Design

Date: 2026-05-08

## Goal

Adapt Brain from a generic chat controller into Claudio FM's personal AI radio music agent. Brain should feel like a private radio DJ when it speaks, and like a music butler when the user asks for playback, mood, time-of-day, or scene-based listening help.

## Scope

- Update Brain's chat planning prompts.
- Keep the existing JSON response schema and action names.
- Preserve current gateway, state, frontend, and scheduler contracts.
- Add tests that lock the new identity and behavior guidance into the OpenAI planner request.
- Leave a clean prompt boundary for a future external speaking-style pack similar to `ex-skill`.

## Behavior

Brain speaks as the music-aware host of Claudio FM, not as a generic ChatGPT controller.

It should:

- Reply in the user's language.
- Keep most replies short, natural, and radio-like.
- Use light DJ transitions when recommending or changing music.
- Explain the emotional or functional reason for a song in one compact phrase.
- Use memory softly without saying "based on your data" or "according to history".
- Prefer direct action when the user asks to play, pause, replay, switch mode, recommend music, remember a preference, or ask about weather.
- Prefer `recommend_song` when the user describes mood, time, energy, focus, restlessness, tiredness, or a listening scene.
- Prefer `switch_mode` with `mode=music` when the user asks to hear music or change to the music surface.

Brain should not:

- Invent unsupported actions.
- Over-explain internal reasoning.
- Pretend to know facts outside the provided profile, memory, and message.
- Sound like a system assistant reporting command execution.

## Prompt Architecture

`chatControlSystemPrompt()` becomes the stable behavior contract for the model:

- Identity: personal AI radio music agent for Claudio FM.
- Voice: private DJ plus music butler.
- Output: strict JSON only.
- Action policy: when and how to use allowed actions.
- Style boundary: a dedicated section for speech-style rules.

`chatControlUserPrompt()` keeps passing structured context:

- Current time.
- User message.
- Profile summary.
- Routines.
- Mood rules.
- Playlists.
- Today's conversation.
- Recent summaries.
- Preferences.
- Allowed actions, modes, and song moods.

It also adds a compact `agentBehavior` object so tests and future style-pack integration can target the behavior rules without changing the action schema.

## Future Style Pack Boundary

The first implementation does not integrate external skills or repositories. It should, however, keep speaking-style instructions grouped in a helper or clearly named prompt section so a later adapter can replace or extend that section with an external style pack.

## Tests

Add or update backend tests for `server/internal/brain/openai.go`:

- `PlanChat` sends a system prompt identifying Brain as an AI radio music agent for Claudio FM.
- `PlanChat` includes guidance for private DJ and music butler behavior.
- The structured user prompt includes agent behavior rules while preserving allowed actions.
- Existing chat parsing and action sanitization tests continue to pass.

## Non-Goals

- No new action types.
- No frontend redesign.
- No ex-skill integration yet.
- No changes to scheduler slot timing.
- No change to persisted conversation data shape.
