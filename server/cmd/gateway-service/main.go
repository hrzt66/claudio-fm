package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"claudio-fm/server/internal/calendar"
	"claudio-fm/server/internal/contracts"
	"claudio-fm/server/internal/httpx"
	"claudio-fm/server/internal/music"
	"claudio-fm/server/internal/voice"
	"claudio-fm/server/internal/weather"
)

type client struct {
	base string
	http *http.Client
}

type playURLResolver interface {
	PlayURL(ctx context.Context, track music.Track) (string, error)
}

var audioProxyClient = &http.Client{}

func main() {
	profileClient := client{base: getenv("PROFILE_URL", "http://localhost:8081"), http: &http.Client{Timeout: 2 * time.Second}}
	plannerClient := client{base: getenv("PLANNER_URL", "http://localhost:8082"), http: &http.Client{Timeout: durationEnv("PLANNER_TIMEOUT", 45*time.Second)}}
	stateClient := client{base: getenv("STATE_URL", "http://localhost:8083"), http: &http.Client{Timeout: 2 * time.Second}}
	qqMusicClient := music.NewQQClient(music.QQConfig{
		BaseURL: getenv("QQ_MUSIC_BASE_URL", ""),
		Cookie:  getenv("QQ_MUSIC_COOKIE", ""),
	})
	voiceCache := voice.NewCacheSynthesizer(
		voice.NewFishClient(voice.FishConfig{
			APIKey:      getenv("FISH_AUDIO_API_KEY", ""),
			BaseURL:     getenv("FISH_AUDIO_BASE_URL", ""),
			Model:       getenv("FISH_AUDIO_MODEL", ""),
			ReferenceID: getenv("FISH_AUDIO_REFERENCE_ID", ""),
			Timeout:     durationEnv("FISH_AUDIO_TIMEOUT", 240*time.Second),
		}),
		getenv("TTS_CACHE_DIR", "server/data/tts"),
		"/tts",
	)
	weatherClient := weather.NewQWeatherClient(weather.QWeatherConfig{
		APIKey: getenv("QWEATHER_API_KEY", ""),
		Host:   getenv("QWEATHER_API_HOST", ""),
	})
	calendarClient := calendar.NewFeishuClient(calendar.FeishuConfig{
		BaseURL:         getenv("FEISHU_BASE_URL", ""),
		UserAccessToken: getenv("FEISHU_USER_ACCESS_TOKEN", ""),
	})

	mux := http.NewServeMux()
	mux.Handle("/tts/", http.StripPrefix("/tts/", http.FileServer(http.Dir(getenv("TTS_CACHE_DIR", "server/data/tts")))))
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		checks := map[string]string{
			"profile": profileClient.health(),
			"planner": plannerClient.health(),
			"state":   stateClient.health(),
		}
		httpx.WriteJSON(w, http.StatusOK, contracts.Health{Service: "gateway", Status: "ok", Checks: checks})
	})
	mux.HandleFunc("/api/taste", func(w http.ResponseWriter, r *http.Request) {
		profile, err := profileClient.profile()
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, profile)
	})
	mux.HandleFunc("/api/now", func(w http.ResponseWriter, r *http.Request) {
		profile, err := profileClient.profile()
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		episode, err := plannerClient.episode(profile)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		rewriteEpisodeMusicPreview(r, &episode)
		httpx.WriteJSON(w, http.StatusOK, episode)
	})
	mux.HandleFunc("/api/plan/today", func(w http.ResponseWriter, r *http.Request) {
		plan, err := plannerClient.dailyPlan()
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, plan)
	})
	mux.HandleFunc("/api/music/search", func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("q")
		tracks, err := qqMusicClient.Search(r.Context(), query, 5)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"tracks": tracks})
	})
	mux.HandleFunc("/api/music/lyrics", func(w http.ResponseWriter, r *http.Request) {
		songMid := r.URL.Query().Get("songmid")
		turns, err := qqMusicClient.Lyrics(r.Context(), songMid)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"turns": turns})
	})
	mux.HandleFunc("/api/music/play-url", func(w http.ResponseWriter, r *http.Request) {
		track := music.Track{
			SongMid:  r.URL.Query().Get("songmid"),
			MediaMid: r.URL.Query().Get("mediaMid"),
		}
		playURL, err := qqMusicClient.PlayURL(r.Context(), track)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"previewUrl": playURL})
	})
	mux.HandleFunc("/api/music/stream", streamMusicHandler(qqMusicClient))
	mux.HandleFunc("/api/music/queue", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		location, err := time.LoadLocation(getenv("APP_TIMEZONE", "Asia/Shanghai"))
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		now := time.Now().In(location)
		currentSlot := plannerSlot(now)
		var queue contracts.MusicQueue
		stateErr := stateClient.get("/music/queue", &queue)
		if stateErr != nil || queue.Slot != currentSlot || len(queue.Tracks) == 0 {
			profile, err := profileClient.profile()
			if err != nil {
				httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
				return
			}
			var memory contracts.MemoryContext
			_ = stateClient.get("/memory/context?days=7", &memory)
			if err := plannerClient.post("/music/queue/recommend", map[string]any{"profile": profile, "memory": memory, "count": 10}, &queue); err != nil {
				httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
				return
			}
			queue.Slot = currentSlot
			if err := stateClient.post("/music/queue", contracts.MusicQueueRequest{Queue: queue}, &queue); err != nil {
				httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
				return
			}
		}
		response := queueResponse(queue)
		rewriteQueuePreview(r, &response)
		httpx.WriteJSON(w, http.StatusOK, response)
	})
	mux.HandleFunc("/api/music/queue/next", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var queue contracts.MusicQueue
		if err := stateClient.post("/music/queue/next", map[string]string{}, &queue); err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		response := queueResponse(queue)
		rewriteQueuePreview(r, &response)
		httpx.WriteJSON(w, http.StatusOK, response)
	})
	mux.HandleFunc("/api/music/queue/request", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var req contracts.MusicQueueTrackRequest
		if err := httpx.ReadJSON(r, &req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		var queue contracts.MusicQueue
		if err := stateClient.post("/music/queue/request", req, &queue); err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		response := queueResponse(queue)
		rewriteQueuePreview(r, &response)
		httpx.WriteJSON(w, http.StatusOK, response)
	})
	mux.HandleFunc("/api/voice/tts", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Text string `json:"text"`
		}
		if err := httpx.ReadJSON(r, &req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		audio, err := voiceCache.SynthesizeURL(r.Context(), req.Text)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, audio)
	})
	mux.HandleFunc("/api/weather/now", func(w http.ResponseWriter, r *http.Request) {
		location := r.URL.Query().Get("location")
		if location == "" {
			location = getenv("QWEATHER_DEFAULT_LOCATION", "101020100")
		}
		current, err := weatherClient.Now(r.Context(), location)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, current)
	})
	mux.HandleFunc("/api/calendar/today", func(w http.ResponseWriter, r *http.Request) {
		location, err := time.LoadLocation(getenv("APP_TIMEZONE", "Asia/Shanghai"))
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		now := time.Now().In(location)
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
		end := start.Add(24*time.Hour - time.Second)
		calendarID := getenv("FEISHU_DEFAULT_CALENDAR_ID", "primary")
		events, err := calendarClient.Events(r.Context(), calendarID, start, end)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{
			"date":   now.Format("2006-01-02"),
			"events": events,
		})
	})
	mux.HandleFunc("/api/chat/today", func(w http.ResponseWriter, r *http.Request) {
		var day contracts.ConversationDay
		if err := stateClient.get("/conversations/today", &day); err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, day)
	})
	mux.HandleFunc("/api/chat", func(w http.ResponseWriter, r *http.Request) {
		var req contracts.ChatRequest
		if err := httpx.ReadJSON(r, &req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		location, err := time.LoadLocation(getenv("APP_TIMEZONE", "Asia/Shanghai"))
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		now := time.Now().In(location)
		var memory contracts.MemoryContext
		if err := stateClient.get("/memory/context?days=7", &memory); err != nil {
			log.Printf("state memory context unavailable: %v", err)
		}
		userMessage := conversationMessage(now, "user", "chat", req.Message)
		if strings.TrimSpace(req.Message) != "" {
			if err := stateClient.post("/conversations/messages", userMessage, nil); err != nil {
				log.Printf("state user chat persistence unavailable: %v", err)
			}
			memory.Today = append(memory.Today, userMessage)
		}
		memory.DisplayLanguage = req.DisplayLanguage
		profile, err := profileClient.profile()
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		var response contracts.ChatResponse
		if err := plannerClient.post("/chat", map[string]any{"profile": profile, "message": req.Message, "memory": memory}, &response); err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		rewriteEpisodeMusicPreview(r, &response.Episode)
		if strings.TrimSpace(response.Reply) != "" {
			if err := stateClient.post("/conversations/messages", conversationMessage(now.Add(time.Millisecond), "brain", "chat", response.Reply), nil); err != nil {
				log.Printf("state brain chat persistence unavailable: %v", err)
			}
		}
		httpx.WriteJSON(w, http.StatusOK, response)
	})

	log.Fatal(http.ListenAndServe(getenv("ADDR", ":8080"), httpx.WithCORS(mux)))
}

func streamMusicHandler(resolver playURLResolver) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		track := music.Track{
			SongMid:  r.URL.Query().Get("songmid"),
			MediaMid: r.URL.Query().Get("mediaMid"),
		}
		playURL, err := resolver.PlayURL(r.Context(), track)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}

		upstreamReq, err := http.NewRequestWithContext(r.Context(), r.Method, playURL, nil)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		for _, name := range []string{"Range", "If-Range", "If-None-Match", "If-Modified-Since"} {
			if value := r.Header.Get(name); value != "" {
				upstreamReq.Header.Set(name, value)
			}
		}
		upstreamReq.Header.Set("Referer", "https://y.qq.com/")
		upstreamReq.Header.Set("User-Agent", "Mozilla/5.0 ClaudioFM/1.0")

		resp, err := audioProxyClient.Do(upstreamReq)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		defer resp.Body.Close()

		copyAudioHeaders(w.Header(), resp.Header)
		if w.Header().Get("Content-Type") == "" {
			w.Header().Set("Content-Type", "audio/mp4")
		}
		w.WriteHeader(resp.StatusCode)
		if r.Method == http.MethodHead {
			return
		}
		_, _ = io.Copy(w, resp.Body)
	}
}

func copyAudioHeaders(dst, src http.Header) {
	for _, name := range []string{
		"Accept-Ranges",
		"Cache-Control",
		"Content-Length",
		"Content-Range",
		"Content-Type",
		"ETag",
		"Last-Modified",
	} {
		if values := src.Values(name); len(values) > 0 {
			dst.Del(name)
			for _, value := range values {
				dst.Add(name, value)
			}
		}
	}
}

func rewriteEpisodeMusicPreview(r *http.Request, episode *contracts.Episode) {
	if episode == nil {
		return
	}
	track := &episode.Music.Static
	if track.SongMid == "" {
		return
	}
	values := url.Values{"songmid": {track.SongMid}}
	if track.MediaMid != "" {
		values.Set("mediaMid", track.MediaMid)
	}
	track.PreviewURL = publicBaseURL(r) + "/api/music/stream?" + values.Encode()
}

func currentQueueTrack(queue contracts.MusicQueue) contracts.StaticTrack {
	if len(queue.Tracks) == 0 {
		return contracts.StaticTrack{}
	}
	idx := queue.CurrentIndex
	if idx < 0 || idx >= len(queue.Tracks) {
		idx = 0
	}
	return queue.Tracks[idx]
}

func queueResponse(queue contracts.MusicQueue) contracts.MusicQueueResponse {
	return contracts.MusicQueueResponse{Queue: queue, CurrentTrack: currentQueueTrack(queue)}
}

func rewriteQueuePreview(r *http.Request, response *contracts.MusicQueueResponse) {
	if response == nil {
		return
	}
	track := response.CurrentTrack
	if track.SongMid == "" {
		return
	}
	values := url.Values{"songmid": {track.SongMid}}
	if track.MediaMid != "" {
		values.Set("mediaMid", track.MediaMid)
	}
	track.PreviewURL = publicBaseURL(r) + "/api/music/stream?" + values.Encode()
	response.CurrentTrack = track
	if response.Queue.CurrentIndex >= 0 && response.Queue.CurrentIndex < len(response.Queue.Tracks) {
		response.Queue.Tracks[response.Queue.CurrentIndex] = track
	}
}

func publicBaseURL(r *http.Request) string {
	scheme := r.Header.Get("X-Forwarded-Proto")
	if scheme == "" {
		scheme = "http"
	}
	host := r.Header.Get("X-Forwarded-Host")
	if host == "" {
		host = r.Host
	}
	return scheme + "://" + host
}

func (c client) health() string {
	resp, err := c.http.Get(c.base + "/health")
	if err != nil {
		return "down"
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return "ok"
	}
	return "down"
}

func (c client) profile() (contracts.Profile, error) {
	var profile contracts.Profile
	err := c.get("/profile", &profile)
	return profile, err
}

func (c client) episode(profile contracts.Profile) (contracts.Episode, error) {
	var episode contracts.Episode
	err := c.post("/episode", profile, &episode)
	return episode, err
}

func (c client) dailyPlan() (contracts.DailyPlan, error) {
	var plan contracts.DailyPlan
	err := c.get("/plan/today", &plan)
	return plan, err
}

func (c client) get(path string, out any) error {
	resp, err := c.http.Get(c.base + path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("GET %s returned %s", path, resp.Status)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c client) post(path string, in any, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	resp, err := c.http.Post(c.base+path, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return errors.New(resp.Status)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return duration
}

func conversationMessage(now time.Time, role string, kind string, text string) contracts.ConversationMessage {
	timestamp := now.Format(time.RFC3339Nano)
	return contracts.ConversationMessage{
		ID:   timestamp + "-" + role + "-" + kind,
		Date: now.Format("2006-01-02"),
		Time: timestamp,
		Role: role,
		Kind: kind,
		Text: text,
	}
}

func plannerSlot(now time.Time) string {
	hour := now.Hour()
	switch {
	case hour >= 7 && hour < 12:
		return "morning"
	case hour >= 12 && hour < 18:
		return "afternoon"
	case hour >= 18 && hour < 24:
		return "night"
	default:
		return "default"
	}
}
