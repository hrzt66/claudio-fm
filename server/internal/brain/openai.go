package brain

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"claudio-fm/server/internal/contracts"
)

const defaultOpenAIModel = "gpt-4o-mini"

type Planner interface {
	PlanEpisode(ctx context.Context, profile contracts.Profile, now time.Time) (Plan, error)
}

type ChatPlanner interface {
	PlanChat(ctx context.Context, profile contracts.Profile, message string, memory contracts.MemoryContext, now time.Time) (contracts.ChatResponse, error)
}

type QueuePlanner interface {
	PlanMusicQueue(ctx context.Context, profile contracts.Profile, memory contracts.MemoryContext, slot string, count int, now time.Time) (contracts.MusicQueue, error)
}

type Plan struct {
	Say    []string              `json:"say"`
	Play   contracts.StaticTrack `json:"play"`
	Reason string                `json:"reason"`
	Segue  string                `json:"segue"`
}

type OpenAIConfig struct {
	APIKey  string
	BaseURL string
	Model   string
	Client  *http.Client
}

type OpenAIPlanner struct {
	apiKey  string
	baseURL string
	model   string
	client  *http.Client
}

func NewOpenAIPlanner(config OpenAIConfig) *OpenAIPlanner {
	baseURL := strings.TrimRight(config.BaseURL, "/")
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	model := config.Model
	if model == "" {
		model = defaultOpenAIModel
	}
	client := config.Client
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	return &OpenAIPlanner{
		apiKey:  config.APIKey,
		baseURL: baseURL,
		model:   model,
		client:  client,
	}
}

func (p *OpenAIPlanner) PlanEpisode(ctx context.Context, profile contracts.Profile, now time.Time) (Plan, error) {
	if strings.TrimSpace(p.apiKey) == "" {
		return Plan{}, errors.New("brain api key is empty")
	}

	payload := chatRequest{
		Model:       p.model,
		MaxTokens:   700,
		Temperature: 0.7,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt()},
			{Role: "user", Content: userPrompt(profile, now)},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return Plan{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return Plan{}, err
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return Plan{}, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return Plan{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Plan{}, fmt.Errorf("brain request failed: %s: %s", resp.Status, strings.TrimSpace(string(respBody)))
	}

	var chat chatResponse
	if err := json.Unmarshal(respBody, &chat); err != nil {
		return Plan{}, err
	}
	if len(chat.Choices) == 0 {
		return Plan{}, errors.New("brain response has no choices")
	}

	return parsePlan(chat.Choices[0].Message.Content)
}

func (p *OpenAIPlanner) PlanChat(ctx context.Context, profile contracts.Profile, message string, memory contracts.MemoryContext, now time.Time) (contracts.ChatResponse, error) {
	if strings.TrimSpace(p.apiKey) == "" {
		return contracts.ChatResponse{}, errors.New("brain api key is empty")
	}
	log.Printf("brain PlanChat start model=%s message=%q", p.model, strings.TrimSpace(message))

	payload := chatRequest{
		Model:       p.model,
		MaxTokens:   800,
		Temperature: 0.5,
		ResponseFormat: map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{
				"name":   "brain_chat_control",
				"strict": true,
				"schema": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []string{"reply", "actions"},
					"properties": map[string]any{
						"reply": map[string]any{"type": "string"},
						"actions": map[string]any{
							"type": "array",
							"items": map[string]any{
								"type":                 "object",
								"additionalProperties": false,
								"required":             []string{"type", "params"},
								"properties": map[string]any{
									"type": map[string]any{
										"type": "string",
										"enum": []string{"player_play", "player_pause", "player_replay", "switch_mode", "recommend_song", "remember_preference", "weather_today", "weather_tomorrow"},
									},
									"params": map[string]any{
										"type":                 "object",
										"additionalProperties": map[string]any{"type": "string"},
									},
								},
							},
						},
					},
				},
			},
		},
		Messages: []chatMessage{
			{Role: "system", Content: chatControlSystemPrompt()},
			{Role: "user", Content: chatControlUserPrompt(profile, message, memory, now)},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return contracts.ChatResponse{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return contracts.ChatResponse{}, err
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		log.Printf("brain PlanChat request error: %v", err)
		return contracts.ChatResponse{}, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return contracts.ChatResponse{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("brain PlanChat bad status: %s", resp.Status)
		return contracts.ChatResponse{}, fmt.Errorf("brain request failed: %s: %s", resp.Status, strings.TrimSpace(string(respBody)))
	}

	var chat chatResponse
	if err := json.Unmarshal(respBody, &chat); err != nil {
		return contracts.ChatResponse{}, err
	}
	if len(chat.Choices) == 0 {
		log.Printf("brain PlanChat empty choices")
		return contracts.ChatResponse{}, errors.New("brain response has no choices")
	}
	log.Printf("brain PlanChat done")
	return parseChatControl(chat.Choices[0].Message.Content, message, profile)
}

func (p *OpenAIPlanner) PlanMusicQueue(ctx context.Context, profile contracts.Profile, memory contracts.MemoryContext, slot string, count int, now time.Time) (contracts.MusicQueue, error) {
	if strings.TrimSpace(p.apiKey) == "" {
		return contracts.MusicQueue{}, errors.New("brain api key is empty")
	}
	if count <= 0 {
		count = 10
	}
	log.Printf("brain PlanMusicQueue start model=%s slot=%s count=%d", p.model, slot, count)

	payload := chatRequest{
		Model:       p.model,
		MaxTokens:   1200,
		Temperature: 0.55,
		ResponseFormat: map[string]any{
			"type": "json_schema",
			"json_schema": map[string]any{
				"name":   "brain_music_queue",
				"strict": true,
				"schema": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []string{"reason", "tracks"},
					"properties": map[string]any{
						"reason": map[string]any{"type": "string"},
						"tracks": map[string]any{
							"type": "array",
							"items": map[string]any{
								"type":                 "object",
								"additionalProperties": false,
								"required":             []string{"title", "artist"},
								"properties": map[string]any{
									"title":  map[string]any{"type": "string"},
									"artist": map[string]any{"type": "string"},
								},
							},
						},
					},
				},
			},
		},
		Messages: []chatMessage{
			{Role: "system", Content: musicQueueSystemPrompt()},
			{Role: "user", Content: musicQueueUserPrompt(profile, memory, slot, count, now)},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return contracts.MusicQueue{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return contracts.MusicQueue{}, err
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		log.Printf("brain PlanMusicQueue request error: %v", err)
		return contracts.MusicQueue{}, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return contracts.MusicQueue{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("brain PlanMusicQueue bad status: %s", resp.Status)
		return contracts.MusicQueue{}, fmt.Errorf("brain request failed: %s: %s", resp.Status, strings.TrimSpace(string(respBody)))
	}

	var chat chatResponse
	if err := json.Unmarshal(respBody, &chat); err != nil {
		return contracts.MusicQueue{}, err
	}
	if len(chat.Choices) == 0 {
		log.Printf("brain PlanMusicQueue empty choices")
		return contracts.MusicQueue{}, errors.New("brain response has no choices")
	}
	log.Printf("brain PlanMusicQueue done")
	return parseMusicQueue(chat.Choices[0].Message.Content, slot)
}

type chatRequest struct {
	Model          string         `json:"model"`
	Messages       []chatMessage  `json:"messages"`
	MaxTokens      int            `json:"max_tokens"`
	Temperature    float64        `json:"temperature"`
	ResponseFormat map[string]any `json:"response_format,omitempty"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatResponse struct {
	Choices []struct {
		Message chatMessage `json:"message"`
	} `json:"choices"`
}

func parsePlan(content string) (Plan, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var plan Plan
	if err := json.Unmarshal([]byte(content), &plan); err != nil {
		return Plan{}, err
	}
	if len(plan.Say) == 0 {
		return Plan{}, errors.New("brain plan has no say lines")
	}
	return plan, nil
}

func parseChatControl(content string, userMessage string, profile contracts.Profile) (contracts.ChatResponse, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var response contracts.ChatResponse
	if err := json.Unmarshal([]byte(content), &response); err != nil {
		return contracts.ChatResponse{}, err
	}
	if strings.TrimSpace(response.Reply) == "" {
		return contracts.ChatResponse{}, errors.New("brain chat response has no reply")
	}
	response.Actions = sanitizeActions(response.Actions, userMessage, response.Reply, profile)
	return response, nil
}

func parseMusicQueue(content string, slot string) (contracts.MusicQueue, error) {
	content = strings.TrimSpace(content)
	content = strings.TrimPrefix(content, "```json")
	content = strings.TrimPrefix(content, "```")
	content = strings.TrimSuffix(content, "```")
	content = strings.TrimSpace(content)

	var raw struct {
		Reason string                  `json:"reason"`
		Tracks []contracts.StaticTrack `json:"tracks"`
	}
	if err := json.Unmarshal([]byte(content), &raw); err != nil {
		return contracts.MusicQueue{}, err
	}
	tracks := make([]contracts.StaticTrack, 0, len(raw.Tracks))
	for _, track := range raw.Tracks {
		track.Title = strings.TrimSpace(track.Title)
		track.Artist = strings.TrimSpace(track.Artist)
		if track.Title == "" || track.Artist == "" {
			continue
		}
		tracks = append(tracks, track)
	}
	if len(tracks) == 0 {
		return contracts.MusicQueue{}, errors.New("brain music queue has no tracks")
	}
	return contracts.MusicQueue{
		Slot:   slot,
		Tracks: tracks,
		Reason: raw.Reason,
	}, nil
}

func sanitizeActions(actions []contracts.ChatAction, userMessage string, reply string, profile contracts.Profile) []contracts.ChatAction {
	allowedTypes := map[string]bool{
		"player_play":         true,
		"player_pause":        true,
		"player_replay":       true,
		"switch_mode":         true,
		"recommend_song":      true,
		"remember_preference": true,
		"weather_today":       true,
		"weather_tomorrow":    true,
	}
	safe := make([]contracts.ChatAction, 0, len(actions))
	replySongs := recommendedSongsFromReply(reply)
	for _, action := range actions {
		if !allowedTypes[action.Type] {
			continue
		}
		if action.Params == nil {
			action.Params = map[string]string{}
		}
		if action.Type == "recommend_song" {
			if query, title, artist, ok := namedSongIntent(userMessage, reply); ok {
				action.Params = map[string]string{"query": query}
				if title != "" {
					action.Params["title"] = title
				}
				if artist != "" {
					action.Params["artist"] = artist
				}
			} else if len(replySongs) > 1 && action.Params["query"] == "" {
				continue
			}
		}
		if action.Type == "switch_mode" && action.Params["mode"] == "" {
			action.Params["mode"] = "music"
		}
		if action.Type == "recommend_song" && action.Params["query"] == "" && action.Params["mood"] == "" {
			action.Params["mood"] = "light"
		}
		safe = append(safe, action)
	}
	if len(replySongs) > 1 && !hasRequestedSongAction(safe) {
		safe = append(safe, songActions(replySongs)...)
	}
	return safe
}

func recommendedSongsFromReply(reply string) []contracts.StaticTrack {
	tracks := []contracts.StaticTrack{}
	remaining := reply
	for {
		before, rest, found := strings.Cut(remaining, "《")
		if !found {
			break
		}
		title, after, closed := strings.Cut(rest, "》")
		if !closed {
			break
		}
		artist := trailingName(before)
		title = strings.TrimSpace(title)
		if title != "" {
			tracks = append(tracks, contracts.StaticTrack{Title: title, Artist: artist})
		}
		remaining = after
	}
	return tracks
}

func songActions(tracks []contracts.StaticTrack) []contracts.ChatAction {
	actions := make([]contracts.ChatAction, 0, len(tracks))
	for _, track := range tracks {
		title := strings.TrimSpace(track.Title)
		artist := strings.TrimSpace(track.Artist)
		if title == "" {
			continue
		}
		params := map[string]string{"query": strings.TrimSpace(strings.Join(nonEmpty(artist, title), " "))}
		if title != "" {
			params["title"] = title
		}
		if artist != "" {
			params["artist"] = artist
		}
		actions = append(actions, contracts.ChatAction{Type: "recommend_song", Params: params})
	}
	return actions
}

func hasRequestedSongAction(actions []contracts.ChatAction) bool {
	for _, action := range actions {
		if action.Type == "recommend_song" && strings.TrimSpace(action.Params["query"]) != "" {
			return true
		}
	}
	return false
}

func namedSongIntent(values ...string) (query string, title string, artist string, ok bool) {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if before, rest, found := strings.Cut(value, "《"); found {
			if song, _, closed := strings.Cut(rest, "》"); closed {
				artist = trailingName(before)
				title = strings.TrimSpace(song)
				if title != "" {
					return strings.TrimSpace(strings.Join(nonEmpty(artist, title), " ")), title, artist, true
				}
			}
		}
	}
	return "", "", "", false
}

func trailingName(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimRight(value, "，,；;：: ")
	fields := strings.FieldsFunc(value, func(r rune) bool {
		return r == '\n' || r == '，' || r == ',' || r == '；' || r == ';' || r == '：' || r == ':'
	})
	if len(fields) == 0 {
		return ""
	}
	last := fields[len(fields)-1]
	last = strings.TrimPrefix(last, "转回")
	last = strings.TrimPrefix(last, "转到")
	last = strings.TrimPrefix(last, "切到")
	last = strings.TrimPrefix(last, "播放")
	last = strings.TrimPrefix(last, "放")
	last = strings.TrimPrefix(last, "听")
	return strings.TrimSpace(last)
}

func nonEmpty(values ...string) []string {
	result := []string{}
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			result = append(result, strings.TrimSpace(value))
		}
	}
	return result
}

func systemPrompt() string {
	return strings.Join([]string{
		"You are Claudio, a personal AI radio planner.",
		"Return only valid JSON with this exact shape:",
		`{"say":["short host line"],"play":{"title":"song title","artist":"artist","previewUrl":"","sourceUrl":""},"reason":"why it fits","segue":"one short transition"}`,
		"Do not include markdown. Keep each say line under 26 Chinese characters or 18 English words.",
	}, "\n")
}

func chatControlSystemPrompt() string {
	return strings.Join([]string{
		"You are Brain, Claudio FM's personal AI radio music agent.",
		"You act as a private DJ plus music butler: host the moment, choose music with taste, and operate the app when asked.",
		"Return only JSON matching the schema. No markdown.",
		"Write replies in the requested display language, warm and concise.",
		radioAgentSpeechStylePrompt(),
		"You may choose actions only from the allowed schema.",
		"Use actions when the user asks to operate playback, switch panels, recommend music, remember preferences, or ask weather.",
		"Prefer recommend_song when the user describes mood, time, energy, focus, restlessness, tiredness, or a listening scene.",
		"Prefer switch_mode with mode=music when the user asks to hear music or move to the music surface.",
		"If the message is normal conversation, return an empty actions array.",
		"Never invent unsupported actions.",
	}, "\n")
}

func musicQueueSystemPrompt() string {
	return strings.Join([]string{
		"You are Brain, Claudio FM's personal AI radio music agent.",
		"Recommend a fixed-slot music queue only from the provided local playlist candidates.",
		"You must not invent tracks, artists, catalog metadata, or songs outside those candidates.",
		"Return only JSON matching the schema. No markdown.",
		radioAgentSpeechStylePrompt(),
	}, "\n")
}

func radioAgentSpeechStylePrompt() string {
	return strings.Join([]string{
		"Voice: private DJ plus music butler.",
		"Keep replies short, natural, and radio-like.",
		"Use light DJ transitions when recommending or changing music.",
		"Explain why a song fits this moment in one compact phrase.",
		"Use memory softly; do not say based on your data or according to history.",
		"Do not sound like a system assistant reporting command execution.",
	}, "\n")
}

func userPrompt(profile contracts.Profile, now time.Time) string {
	return fmt.Sprintf(
		"Now: %s\nTaste: %s\nRoutines: %s\nMood rules: %s\nPlaylists: %s\nPlan a personal radio opening.",
		now.Format(time.RFC3339),
		profile.Summary,
		profile.Routines,
		profile.MoodRules,
		formatPlaylists(profile.Playlists),
	)
}

func chatControlUserPrompt(profile contracts.Profile, message string, memory contracts.MemoryContext, now time.Time) string {
	data := map[string]any{
		"now":             now.Format(time.RFC3339),
		"message":         message,
		"profileSummary":  profile.Summary,
		"routines":        profile.Routines,
		"moodRules":       profile.MoodRules,
		"playlists":       formatPlaylists(profile.Playlists),
		"displayLanguage": memory.DisplayLanguage,
		"languagePolicy":  "reply in the frontend display language when displayLanguage is present; otherwise reply in the user's message language",
		"recent24h":       memory.Today,
		"recentSummaries": memory.Recent,
		"preferences":     memory.Preferences,
		"agentBehavior": map[string]any{
			"identity": "Claudio FM personal AI radio music agent",
			"mode":     "private DJ plus music butler",
			"actionPolicy": []string{
				"use recommend_song when the user describes mood, time, energy, focus, restlessness, tiredness, or a listening scene",
				"use recommend_song and include query, title, and artist when the user asks for a named song",
				"use switch_mode=music when the user asks to hear music or move to the music surface",
				"use playback actions directly for play, pause, and replay requests",
				"use remember_preference when the user states a durable listening preference",
				"return an empty actions array for ordinary conversation",
			},
		},
		"allowedActions":   []string{"player_play", "player_pause", "player_replay", "switch_mode", "recommend_song", "remember_preference", "weather_today", "weather_tomorrow"},
		"allowedModes":     []string{"brain", "broadcast", "music"},
		"allowedSongMoods": []string{"light", "focus", "night", "reset"},
	}
	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return message
	}
	return string(encoded)
}

func musicQueueUserPrompt(profile contracts.Profile, memory contracts.MemoryContext, slot string, count int, now time.Time) string {
	data := map[string]any{
		"now":             now.Format(time.RFC3339),
		"slot":            slot,
		"desiredCount":    count,
		"profileSummary":  profile.Summary,
		"routines":        profile.Routines,
		"moodRules":       profile.MoodRules,
		"recent24h":       memory.Today,
		"recentSummaries": memory.Recent,
		"preferences":     memory.Preferences,
		"candidateTracks": formatPlaylists(localPlaylists(profile.Playlists)),
		"selectionRules": []string{
			"select only tracks present in candidateTracks",
			"preserve exact title and artist strings from candidateTracks",
			"build a coherent queue for the slot, time, routines, mood rules, recent memory, and preferences",
			"return up to desiredCount tracks, fewer only when the candidate pool is smaller",
			"avoid duplicates",
		},
	}
	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return slot
	}
	return string(encoded)
}

func localPlaylists(playlists []contracts.Playlist) []contracts.Playlist {
	local := make([]contracts.Playlist, 0, len(playlists))
	for _, playlist := range playlists {
		source := strings.TrimSpace(playlist.Source)
		if source == "" || strings.EqualFold(source, "local") {
			local = append(local, playlist)
		}
	}
	return local
}

func formatPlaylists(playlists []contracts.Playlist) string {
	var lines []string
	for _, playlist := range playlists {
		name := strings.TrimSpace(playlist.Name)
		source := strings.TrimSpace(playlist.Source)
		header := name
		if source != "" {
			header = strings.TrimSpace(header + " (" + source + ")")
		}
		var tracks []string
		for _, track := range playlist.Tracks {
			title := strings.TrimSpace(track.Title)
			if title == "" {
				continue
			}
			artist := strings.TrimSpace(track.Artist)
			if artist != "" {
				title += " - " + artist
			}
			tracks = append(tracks, title)
		}
		if len(tracks) > 0 {
			header += ": " + strings.Join(tracks, "; ")
		}
		lines = append(lines, header)
	}
	return strings.Join(lines, "\n")
}
