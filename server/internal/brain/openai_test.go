package brain

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"claudio-fm/server/internal/contracts"
)

func TestOpenAIPlannerRequestsChatCompletionsAndParsesPlan(t *testing.T) {
	var captured struct {
		Method        string
		Path          string
		Authorization string
		ContentType   string
		Model         string  `json:"model"`
		MaxTokens     int     `json:"max_tokens"`
		Temperature   float64 `json:"temperature"`
		Messages      []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.Method = r.Method
		captured.Path = r.URL.Path
		captured.Authorization = r.Header.Get("authorization")
		captured.ContentType = r.Header.Get("content-type")
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decode request: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"message": {
					"role": "assistant",
					"content": "{\"say\":[\"Opening line\",\"Segue line\"],\"play\":{\"title\":\"A Real Song\",\"artist\":\"A Real Artist\"},\"reason\":\"matches morning focus\",\"segue\":\"keep it soft\"}"
				}
			}]
		}`))
	}))
	defer server.Close()

	client := NewOpenAIPlanner(OpenAIConfig{
		APIKey:  "test-key",
		BaseURL: server.URL + "/v1",
		Model:   "claude-sonnet-4-5",
		Client:  server.Client(),
	})

	plan, err := client.PlanEpisode(context.Background(), contracts.Profile{
		Summary: "Quiet electronic and folk texture.",
		Playlists: []contracts.Playlist{{
			Name:   "World Gift",
			Source: "local",
			Tracks: []contracts.StaticTrack{{
				Title:  "世界赠予我的",
				Artist: "王菲",
			}},
		}},
	}, time.Date(2026, 5, 7, 9, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("PlanEpisode returned error: %v", err)
	}

	if captured.Method != http.MethodPost {
		t.Fatalf("Method = %q", captured.Method)
	}
	if captured.Path != "/v1/chat/completions" {
		t.Fatalf("Path = %q", captured.Path)
	}
	if captured.Authorization != "Bearer test-key" {
		t.Fatalf("Authorization header = %q", captured.Authorization)
	}
	if captured.ContentType != "application/json" {
		t.Fatalf("content-type = %q", captured.ContentType)
	}
	if captured.Model != "claude-sonnet-4-5" {
		t.Fatalf("Model = %q", captured.Model)
	}
	if captured.MaxTokens <= 0 {
		t.Fatalf("MaxTokens = %d", captured.MaxTokens)
	}
	if len(captured.Messages) != 2 {
		t.Fatalf("Messages length = %d", len(captured.Messages))
	}
	if captured.Messages[0].Role != "system" || !strings.Contains(captured.Messages[0].Content, "JSON") {
		t.Fatalf("System message = %#v", captured.Messages[0])
	}
	if captured.Messages[1].Role != "user" || !strings.Contains(captured.Messages[1].Content, "Quiet electronic") {
		t.Fatalf("User message = %#v", captured.Messages[1])
	}
	if !strings.Contains(captured.Messages[1].Content, "世界赠予我的 - 王菲") {
		t.Fatalf("User message did not include playlist tracks: %q", captured.Messages[1].Content)
	}
	if plan.Play.Title != "A Real Song" {
		t.Fatalf("Play title = %q", plan.Play.Title)
	}
	if len(plan.Say) != 2 {
		t.Fatalf("Say length = %d", len(plan.Say))
	}
	if plan.Reason != "matches morning focus" {
		t.Fatalf("Reason = %q", plan.Reason)
	}
}

func TestOpenAIPlannerPlansChatReplyAndActions(t *testing.T) {
	var captured struct {
		Model    string `json:"model"`
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
		ResponseFormat map[string]any `json:"response_format"`
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"message": {
					"role": "assistant",
					"content": "{\"reply\":\"好，我切到音乐，再换一首轻一点的。\",\"actions\":[{\"type\":\"switch_mode\",\"params\":{\"mode\":\"music\"}},{\"type\":\"recommend_song\",\"params\":{\"mood\":\"light\"}}]}"
				}
			}]
		}`))
	}))
	defer server.Close()

	client := NewOpenAIPlanner(OpenAIConfig{
		APIKey:  "test-key",
		BaseURL: server.URL + "/v1",
		Model:   "gpt-5.5",
		Client:  server.Client(),
	})

	result, err := client.PlanChat(context.Background(), contracts.Profile{Summary: "Quiet electronic."}, "换一首轻一点", contracts.MemoryContext{
		DisplayLanguage: "en",
		Today:           []contracts.ConversationMessage{{Role: "user", Text: "下午容易散。"}},
	}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("PlanChat returned error: %v", err)
	}

	if captured.Model != "gpt-5.5" {
		t.Fatalf("Model = %q", captured.Model)
	}
	if len(captured.Messages) != 2 {
		t.Fatalf("Messages length = %d", len(captured.Messages))
	}
	if !strings.Contains(captured.Messages[0].Content, "actions") {
		t.Fatalf("System prompt = %q", captured.Messages[0].Content)
	}
	if !strings.Contains(captured.Messages[0].Content, "AI radio music agent") {
		t.Fatalf("System prompt did not identify Brain as radio music agent: %q", captured.Messages[0].Content)
	}
	if !strings.Contains(captured.Messages[0].Content, "private DJ") {
		t.Fatalf("System prompt did not include private DJ guidance: %q", captured.Messages[0].Content)
	}
	if !strings.Contains(captured.Messages[0].Content, "music butler") {
		t.Fatalf("System prompt did not include music butler guidance: %q", captured.Messages[0].Content)
	}
	if !strings.Contains(captured.Messages[1].Content, "下午容易散") {
		t.Fatalf("User prompt = %q", captured.Messages[1].Content)
	}
	if !strings.Contains(captured.Messages[1].Content, `"agentBehavior"`) {
		t.Fatalf("User prompt did not include agent behavior data: %q", captured.Messages[1].Content)
	}
	if !strings.Contains(captured.Messages[1].Content, "recommend_song when the user describes mood") {
		t.Fatalf("User prompt did not include recommendation policy: %q", captured.Messages[1].Content)
	}
	if !strings.Contains(captured.Messages[1].Content, "include query, title, and artist when the user asks for a named song") {
		t.Fatalf("User prompt did not include requested song policy: %q", captured.Messages[1].Content)
	}
	if !strings.Contains(captured.Messages[1].Content, `"displayLanguage": "en"`) {
		t.Fatalf("User prompt did not include display language: %q", captured.Messages[1].Content)
	}
	if !strings.Contains(captured.Messages[1].Content, "reply in the frontend display language") {
		t.Fatalf("User prompt did not include display language policy: %q", captured.Messages[1].Content)
	}
	if captured.ResponseFormat["type"] != "json_schema" {
		t.Fatalf("ResponseFormat = %#v", captured.ResponseFormat)
	}
	if result.Reply != "好，我切到音乐，再换一首轻一点的。" {
		t.Fatalf("Reply = %q", result.Reply)
	}
	if len(result.Actions) != 2 || result.Actions[0].Type != "switch_mode" {
		t.Fatalf("Actions = %#v", result.Actions)
	}
}

func TestOpenAIPlannerPlansMusicQueueFromLocalCandidates(t *testing.T) {
	var captured struct {
		Model          string         `json:"model"`
		MaxTokens      int            `json:"max_tokens"`
		Temperature    float64        `json:"temperature"`
		Messages       []chatMessage  `json:"messages"`
		ResponseFormat map[string]any `json:"response_format"`
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("Path = %q", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		response := chatResponse{Choices: []struct {
			Message chatMessage `json:"message"`
		}{{
			Message: chatMessage{
				Role:    "assistant",
				Content: "```json\n{\"reason\":\"keeps the afternoon bright without rushing\",\"tracks\":[{\"title\":\"世界赠予我的\",\"artist\":\"王菲\"},{\"title\":\"Anchor\",\"artist\":\"Novo Amor\"}]}\n```",
			},
		}}}
		if err := json.NewEncoder(w).Encode(response); err != nil {
			t.Fatalf("encode response: %v", err)
		}
	}))
	defer server.Close()

	client := NewOpenAIPlanner(OpenAIConfig{
		APIKey:  "test-key",
		BaseURL: server.URL + "/v1",
		Model:   "gpt-queue",
		Client:  server.Client(),
	})

	queue, err := client.PlanMusicQueue(context.Background(), contracts.Profile{
		Summary:   "Quiet electronic and folk texture.",
		Routines:  "Afternoons need gentle lift.",
		MoodRules: "Prefer warm acoustic after lunch.",
		Playlists: []contracts.Playlist{{
			Name:   "Local Favorites",
			Source: "local",
			Tracks: []contracts.StaticTrack{{
				Title:  "世界赠予我的",
				Artist: "王菲",
			}, {
				Title:  "Anchor",
				Artist: "Novo Amor",
			}},
		}},
	}, contracts.MemoryContext{
		Today:       []contracts.ConversationMessage{{Role: "user", Text: "今天想听轻一点的。"}},
		Preferences: []string{"likes uncluttered voices"},
	}, "afternoon-focus", 2, time.Date(2026, 5, 8, 15, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("PlanMusicQueue returned error: %v", err)
	}

	if captured.Model != "gpt-queue" {
		t.Fatalf("Model = %q", captured.Model)
	}
	if captured.MaxTokens < 1000 {
		t.Fatalf("MaxTokens = %d", captured.MaxTokens)
	}
	if captured.Temperature < 0.5 || captured.Temperature > 0.6 {
		t.Fatalf("Temperature = %v", captured.Temperature)
	}
	if len(captured.Messages) != 2 {
		t.Fatalf("Messages length = %d", len(captured.Messages))
	}
	if !strings.Contains(captured.Messages[0].Content, "local playlist candidates") {
		t.Fatalf("System prompt did not include local-only guidance: %q", captured.Messages[0].Content)
	}
	if !strings.Contains(captured.Messages[0].Content, "must not invent tracks") {
		t.Fatalf("System prompt did not include no-invention guidance: %q", captured.Messages[0].Content)
	}
	if !strings.Contains(captured.Messages[1].Content, `"slot": "afternoon-focus"`) {
		t.Fatalf("User prompt did not include slot: %q", captured.Messages[1].Content)
	}
	if !strings.Contains(captured.Messages[1].Content, "世界赠予我的 - 王菲") {
		t.Fatalf("User prompt did not include candidate track: %q", captured.Messages[1].Content)
	}
	if captured.ResponseFormat["type"] != "json_schema" {
		t.Fatalf("ResponseFormat = %#v", captured.ResponseFormat)
	}
	jsonSchema, ok := captured.ResponseFormat["json_schema"].(map[string]any)
	if !ok {
		t.Fatalf("json_schema = %#v", captured.ResponseFormat["json_schema"])
	}
	if jsonSchema["name"] != "brain_music_queue" {
		t.Fatalf("json_schema name = %#v", jsonSchema["name"])
	}
	schema, ok := jsonSchema["schema"].(map[string]any)
	if !ok {
		t.Fatalf("schema = %#v", jsonSchema["schema"])
	}
	required, ok := schema["required"].([]any)
	if !ok {
		t.Fatalf("schema required = %#v", schema["required"])
	}
	if !containsStringValue(required, "reason") || !containsStringValue(required, "tracks") {
		t.Fatalf("schema required = %#v", required)
	}
	properties, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatalf("schema properties = %#v", schema["properties"])
	}
	tracksProperty, ok := properties["tracks"].(map[string]any)
	if !ok {
		t.Fatalf("tracks property = %#v", properties["tracks"])
	}
	items, ok := tracksProperty["items"].(map[string]any)
	if !ok {
		t.Fatalf("tracks items = %#v", tracksProperty["items"])
	}
	trackRequired, ok := items["required"].([]any)
	if !ok {
		t.Fatalf("track required = %#v", items["required"])
	}
	if !containsStringValue(trackRequired, "title") || !containsStringValue(trackRequired, "artist") {
		t.Fatalf("track required = %#v", trackRequired)
	}
	if queue.Slot != "afternoon-focus" {
		t.Fatalf("Slot = %q", queue.Slot)
	}
	if queue.Reason != "keeps the afternoon bright without rushing" {
		t.Fatalf("Reason = %q", queue.Reason)
	}
	if len(queue.Tracks) != 2 || queue.Tracks[0].Title != "世界赠予我的" || queue.Tracks[1].Artist != "Novo Amor" {
		t.Fatalf("Tracks = %#v", queue.Tracks)
	}
}

func TestParseMusicQueueRejectsEmptyTracks(t *testing.T) {
	_, err := parseMusicQueue(`{"reason":"too empty","tracks":[]}`, "morning")
	if err == nil {
		t.Fatal("parseMusicQueue returned nil error for empty tracks")
	}
}

func TestMusicQueueUserPromptUsesOnlyLocalCandidateTracks(t *testing.T) {
	prompt := musicQueueUserPrompt(contracts.Profile{
		Playlists: []contracts.Playlist{{
			Name:   "Local",
			Source: "local",
			Tracks: []contracts.StaticTrack{{
				Title:  "Local Song",
				Artist: "Local Artist",
			}},
		}, {
			Name:   "Remote",
			Source: "remote",
			Tracks: []contracts.StaticTrack{{
				Title:  "Remote Song",
				Artist: "Remote Artist",
			}},
		}},
	}, contracts.MemoryContext{}, "morning", 10, time.Date(2026, 5, 8, 9, 0, 0, 0, time.UTC))

	if !strings.Contains(prompt, "Local Song - Local Artist") {
		t.Fatalf("prompt did not include local track: %q", prompt)
	}
	if strings.Contains(prompt, "Remote Song") || strings.Contains(prompt, "Remote Artist") {
		t.Fatalf("prompt included remote track: %q", prompt)
	}
}

func TestParseMusicQueueRejectsBlankTrackFields(t *testing.T) {
	_, err := parseMusicQueue(`{"reason":"blank","tracks":[{"title":" ","artist":"Artist"},{"title":"Song","artist":"\t"}]}`, "morning")
	if err == nil {
		t.Fatal("parseMusicQueue returned nil error for blank track fields")
	}
}

func TestParseMusicQueueTrimsValidTracks(t *testing.T) {
	queue, err := parseMusicQueue(`{"reason":"trim","tracks":[{"title":"  Song  ","artist":"  Artist  "}]}`, "morning")
	if err != nil {
		t.Fatalf("parseMusicQueue returned error: %v", err)
	}
	if queue.Tracks[0].Title != "Song" || queue.Tracks[0].Artist != "Artist" {
		t.Fatalf("Tracks = %#v", queue.Tracks)
	}
}

func TestOpenAIPlannerFillsSafeActionDefaults(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"message": {
					"role": "assistant",
					"content": "{\"reply\":\"好。\",\"actions\":[{\"type\":\"switch_mode\",\"params\":{}},{\"type\":\"recommend_song\",\"params\":{}},{\"type\":\"unknown\",\"params\":{}}]}"
				}
			}]
		}`))
	}))
	defer server.Close()

	client := NewOpenAIPlanner(OpenAIConfig{
		APIKey:  "test-key",
		BaseURL: server.URL + "/v1",
		Client:  server.Client(),
	})

	result, err := client.PlanChat(context.Background(), contracts.Profile{}, "切到音乐换一首", contracts.MemoryContext{}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("PlanChat returned error: %v", err)
	}

	if len(result.Actions) != 2 {
		t.Fatalf("Actions = %#v", result.Actions)
	}
	if result.Actions[0].Params["mode"] != "music" {
		t.Fatalf("Switch params = %#v", result.Actions[0].Params)
	}
	if result.Actions[1].Params["mood"] != "light" {
		t.Fatalf("Recommend params = %#v", result.Actions[1].Params)
	}
}

func containsStringValue(values []any, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func TestOpenAIPlannerBackfillsNamedSongQueryFromReply(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"message": {
					"role": "assistant",
					"content": "{\"reply\":\"好，转回陈奕迅《爱情转移》。\",\"actions\":[{\"type\":\"recommend_song\",\"params\":{\"mood\":\"light\"}}]}"
				}
			}]
		}`))
	}))
	defer server.Close()

	client := NewOpenAIPlanner(OpenAIConfig{
		APIKey:  "test-key",
		BaseURL: server.URL + "/v1",
		Client:  server.Client(),
	})

	result, err := client.PlanChat(context.Background(), contracts.Profile{}, "转到陈奕迅《爱情转移》", contracts.MemoryContext{}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("PlanChat returned error: %v", err)
	}

	if len(result.Actions) != 1 {
		t.Fatalf("Actions = %#v", result.Actions)
	}
	if result.Actions[0].Params["query"] != "陈奕迅 爱情转移" {
		t.Fatalf("Recommend params = %#v", result.Actions[0].Params)
	}
	if result.Actions[0].Params["mood"] != "" {
		t.Fatalf("Named song should not keep mood fallback: %#v", result.Actions[0].Params)
	}
}

func TestOpenAIPlannerAlignsMultipleRecommendationsWithReply(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"message": {
					"role": "assistant",
					"content": "{\"reply\":\"傍晚这段给你三首低光、有余温的：林家谦《用背脊唱情歌》贴近又不打扰；Petit Biscuit《Sunset Lover》有柔软脉冲；孙燕姿《遇见》把心情轻轻放亮。\",\"actions\":[]}"
				}
			}]
		}`))
	}))
	defer server.Close()

	client := NewOpenAIPlanner(OpenAIConfig{
		APIKey:  "test-key",
		BaseURL: server.URL + "/v1",
		Client:  server.Client(),
	})
	profile := contracts.Profile{Playlists: []contracts.Playlist{{
		Name: "喜欢",
		Tracks: []contracts.StaticTrack{{
			Title:  "世界赠予我的",
			Artist: "王菲",
		}, {
			Title:  "一程山路",
			Artist: "毛不易",
		}, {
			Title:  "用背脊唱情歌",
			Artist: "林家谦",
		}, {
			Title:  "遇见",
			Artist: "孙燕姿",
		}},
	}, {
		Name: "Focus",
		Tracks: []contracts.StaticTrack{{
			Title:  "Sunset Lover",
			Artist: "Petit Biscuit",
		}},
	}}}

	result, err := client.PlanChat(context.Background(), profile, "帮我推荐几首歌", contracts.MemoryContext{}, time.Date(2026, 5, 8, 18, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("PlanChat returned error: %v", err)
	}

	expected := []string{"林家谦 用背脊唱情歌", "Petit Biscuit Sunset Lover", "孙燕姿 遇见"}
	if len(result.Actions) != len(expected) {
		t.Fatalf("Actions = %#v", result.Actions)
	}
	for idx, query := range expected {
		if result.Actions[idx].Type != "recommend_song" || result.Actions[idx].Params["query"] != query {
			t.Fatalf("Actions = %#v", result.Actions)
		}
	}
}
