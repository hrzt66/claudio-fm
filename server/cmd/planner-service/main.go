package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"claudio-fm/server/internal/brain"
	"claudio-fm/server/internal/contracts"
	"claudio-fm/server/internal/httpx"
	"claudio-fm/server/internal/music"
	"claudio-fm/server/internal/musicagent"
	"claudio-fm/server/internal/planner"
	"claudio-fm/server/internal/state"
)

func main() {
	plannerService := planner.NewServiceWithOptions(planner.ServiceOptions{
		Brain:      configuredBrain(),
		Music:      configuredQQMusic(),
		MusicAgent: musicagent.NewOrchestrator(),
	})
	queueStore := configuredQueueStore()
	musicResolver := configuredQQMusic()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, contracts.Health{Service: "planner", Status: "ok"})
	})
	mux.HandleFunc("/episode", func(w http.ResponseWriter, r *http.Request) {
		var profile contracts.Profile
		if err := httpx.ReadJSON(r, &profile); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, plannerService.BuildEpisode(r.Context(), profile, time.Now()))
	})
	mux.HandleFunc("/plan/today", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, planner.BuildDailyPlan(time.Now()))
	})
	mux.HandleFunc("/chat", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Profile         contracts.Profile       `json:"profile"`
			Message         string                  `json:"message"`
			Memory          contracts.MemoryContext `json:"memory"`
			Session         contracts.MusicSessionState `json:"session"`
			DisplayLanguage string                  `json:"displayLanguage"`
		}
		if err := httpx.ReadJSON(r, &req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if req.Memory.DisplayLanguage == "" {
			req.Memory.DisplayLanguage = req.DisplayLanguage
		}
		httpx.WriteJSON(w, http.StatusOK, plannerService.BuildChatResponseWithSession(r.Context(), req.Profile, req.Message, req.Memory, req.Session, time.Now()))
	})
	mux.HandleFunc("/music/queue/recommend", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var req struct {
			Profile contracts.Profile       `json:"profile"`
			Memory  contracts.MemoryContext `json:"memory"`
			Count   int                     `json:"count"`
		}
		if err := httpx.ReadJSON(r, &req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, plannerService.BuildMusicQueue(r.Context(), req.Profile, req.Memory, time.Now(), req.Count))
	})
	mux.HandleFunc("/music/queue", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			var req struct {
				Profile contracts.Profile       `json:"profile"`
				Memory  contracts.MemoryContext `json:"memory"`
				Count   int                     `json:"count"`
			}
			if err := httpx.ReadJSON(r, &req); err != nil {
				httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			queue, err := refreshQueueForSlot(r.Context(), queueStore, plannerService, req.Profile, req.Memory, time.Now(), req.Count)
			if err != nil {
				httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
				return
			}
			response := queueResponse(queue)
			_ = resolveQueueCurrentTrack(r.Context(), musicResolver, &response)
			httpx.WriteJSON(w, http.StatusOK, response)
		default:
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	})
	mux.HandleFunc("/music/queue/next", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		queue, err := queueStore.AdvanceMusicQueue()
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		response := queueResponse(queue)
		_ = resolveQueueCurrentTrack(r.Context(), musicResolver, &response)
		httpx.WriteJSON(w, http.StatusOK, response)
	})
	mux.HandleFunc("/music/queue/request", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var req contracts.MusicQueueTrackRequest
		if err := httpx.ReadJSON(r, &req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		queue, err := queueStore.InsertMusicQueueTrack(req.Track)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		response := queueResponse(queue)
		_ = resolveQueueCurrentTrack(r.Context(), musicResolver, &response)
		httpx.WriteJSON(w, http.StatusOK, response)
	})
	log.Fatal(http.ListenAndServe(getenv("ADDR", ":8082"), httpx.WithCORS(mux)))
}

func configuredBrain() brain.Planner {
	apiKey := getenv("BRAIN_API_KEY", getenv("OPENAI_API_KEY", ""))
	if apiKey == "" {
		return nil
	}
	return brain.NewOpenAIPlanner(brain.OpenAIConfig{
		APIKey:  apiKey,
		BaseURL: getenv("BRAIN_BASE_URL", "https://api.openai.com/v1"),
		Model:   getenv("BRAIN_MODEL", "gpt-5.5"),
	})
}

func configuredQQMusic() planner.MusicResolver {
	return music.NewQQClient(music.QQConfig{
		BaseURL: getenv("QQ_MUSIC_BASE_URL", ""),
		Cookie:  getenv("QQ_MUSIC_COOKIE", ""),
	})
}

func configuredQueueStore() queueStore {
	return musicQueueStore{store: state.NewStore(getenv("STATE_PATH", "server/data/state.json"))}
}

type queueStore interface {
	MusicQueue() (contracts.MusicQueue, bool, error)
	SaveMusicQueue(queue contracts.MusicQueue) error
	AdvanceMusicQueue() (contracts.MusicQueue, error)
	InsertMusicQueueTrack(track contracts.StaticTrack) (contracts.MusicQueue, error)
}

type queueBuilder interface {
	BuildMusicQueue(ctx context.Context, profile contracts.Profile, memory contracts.MemoryContext, now time.Time, count int) contracts.MusicQueue
}

type queueTrackResolver interface {
	Search(ctx context.Context, query string, limit int) ([]music.Track, error)
	PlayURL(ctx context.Context, track music.Track) (string, error)
}

type musicQueueStore struct {
	store *state.Store
}

func (s musicQueueStore) MusicQueue() (contracts.MusicQueue, bool, error) {
	return s.store.MusicQueue()
}

func (s musicQueueStore) SaveMusicQueue(queue contracts.MusicQueue) error {
	return s.store.SaveMusicQueue(queue)
}

func (s musicQueueStore) AdvanceMusicQueue() (contracts.MusicQueue, error) {
	return s.store.AdvanceMusicQueue()
}

func (s musicQueueStore) InsertMusicQueueTrack(track contracts.StaticTrack) (contracts.MusicQueue, error) {
	return s.store.InsertMusicQueueTrack(track)
}

func refreshQueueForSlot(ctx context.Context, store queueStore, builder queueBuilder, profile contracts.Profile, memory contracts.MemoryContext, now time.Time, count int) (contracts.MusicQueue, error) {
	currentSlot := plannerSlot(now)
	queue, ok, err := store.MusicQueue()
	if err != nil {
		return contracts.MusicQueue{}, err
	}
	if ok && queue.Slot == currentSlot && len(queue.Tracks) > 0 {
		return queue, nil
	}
	queue = builder.BuildMusicQueue(ctx, profile, memory, now, count)
	queue.Slot = currentSlot
	if err := store.SaveMusicQueue(queue); err != nil {
		return contracts.MusicQueue{}, err
	}
	return queue, nil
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

func resolveQueueCurrentTrack(ctx context.Context, resolver queueTrackResolver, response *contracts.MusicQueueResponse) error {
	if resolver == nil || response == nil {
		return nil
	}
	track := response.CurrentTrack
	if strings.TrimSpace(track.PreviewURL) != "" {
		return nil
	}
	query := strings.TrimSpace(strings.Join([]string{track.Title, track.Artist}, " "))
	if query == "" {
		return nil
	}
	results, err := resolver.Search(ctx, query, 1)
	if err != nil || len(results) == 0 {
		return err
	}
	playable := results[0]
	playURL, err := resolver.PlayURL(ctx, playable)
	if err != nil {
		return err
	}
	track.SongMid = playable.SongMid
	track.MediaMid = playable.MediaMid
	track.SourceURL = firstNonEmpty(track.SourceURL, playable.SourceURL)
	track.PreviewURL = playURL
	response.CurrentTrack = track
	if response.Queue.CurrentIndex >= 0 && response.Queue.CurrentIndex < len(response.Queue.Tracks) {
		response.Queue.Tracks[response.Queue.CurrentIndex] = track
	}
	return nil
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

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
