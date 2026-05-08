package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"claudio-fm/server/internal/contracts"
	"claudio-fm/server/internal/httpx"
	"claudio-fm/server/internal/profile"
	"claudio-fm/server/internal/state"
	"claudio-fm/server/internal/weather"
)

func main() {
	store := state.NewStore(getenv("STATE_PATH", "server/data/state.json"))
	loc, err := time.LoadLocation(getenv("APP_TIMEZONE", "Asia/Shanghai"))
	if err != nil {
		log.Fatal(err)
	}
	conversationStore := state.NewConversationStore(getenv("STATE_CONVERSATION_DIR", "server/data/conversations"), loc, loadPreferences())
	if os.Getenv("STATE_SCHEDULER_ENABLED") != "false" {
		state.NewScheduler(conversationStore, scheduledGenerator(), loc).Start(context.Background(), durationEnv("STATE_SCHEDULER_INTERVAL", time.Minute))
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, contracts.Health{Service: "state", Status: "ok"})
	})
	mux.HandleFunc("/state", func(w http.ResponseWriter, r *http.Request) {
		snapshot, err := store.Load()
		if err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, snapshot)
	})
	mux.HandleFunc("/messages", func(w http.ResponseWriter, r *http.Request) {
		var req contracts.ChatRequest
		if err := httpx.ReadJSON(r, &req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if err := store.AppendMessage(req.Message); err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, map[string]string{"status": "stored"})
	})
	mux.HandleFunc("/conversations/today", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		day, err := conversationStore.Today(r.Context(), time.Now())
		if err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, day)
	})
	mux.HandleFunc("/conversations/day", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		date := r.URL.Query().Get("date")
		if date == "" {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "date is required"})
			return
		}
		day, err := conversationStore.Day(r.Context(), date)
		if err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, day)
	})
	mux.HandleFunc("/conversations/messages", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var msg contracts.ConversationMessage
		if err := httpx.ReadJSON(r, &msg); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if err := conversationStore.AppendMessage(r.Context(), msg); err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, map[string]string{"status": "stored"})
	})
	mux.HandleFunc("/conversations/messages/batch", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		var messages []contracts.ConversationMessage
		if err := httpx.ReadJSON(r, &messages); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if err := conversationStore.AppendMessages(r.Context(), messages); err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, map[string]string{"status": "stored"})
	})
	mux.HandleFunc("/music/queue", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			queue, ok, err := store.MusicQueue()
			if err != nil {
				httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			if !ok {
				httpx.WriteJSON(w, http.StatusNotFound, map[string]string{"error": "music queue not found"})
				return
			}
			httpx.WriteJSON(w, http.StatusOK, queue)
		case http.MethodPost:
			var req contracts.MusicQueueRequest
			if err := httpx.ReadJSON(r, &req); err != nil {
				httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			if err := store.SaveMusicQueue(req.Queue); err != nil {
				httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
			httpx.WriteJSON(w, http.StatusOK, req.Queue)
		default:
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		}
	})
	mux.HandleFunc("/music/queue/next", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		queue, err := store.AdvanceMusicQueue()
		if err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, queue)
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
		queue, err := store.InsertMusicQueueTrack(req.Track)
		if err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, queue)
	})
	mux.HandleFunc("/memory/context", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
			return
		}
		days := 7
		if raw := r.URL.Query().Get("days"); raw != "" {
			parsed, err := strconv.Atoi(raw)
			if err != nil {
				httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "days must be a number"})
				return
			}
			days = parsed
		}
		context, err := conversationStore.MemoryContext(r.Context(), time.Now(), days)
		if err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, context)
	})
	log.Fatal(http.ListenAndServe(getenv("ADDR", ":8083"), httpx.WithCORS(mux)))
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

func loadPreferences() []string {
	paths := []string{
		getenv("USER_TASTE_PATH", "user/taste.md"),
		getenv("USER_MOOD_RULES_PATH", "user/mood-rules.md"),
		getenv("USER_ROUTINES_PATH", "user/routines.md"),
	}
	preferences := make([]string, 0, len(paths))
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		value := strings.TrimSpace(string(data))
		if value != "" {
			preferences = append(preferences, value)
		}
	}
	return preferences
}

func scheduledGenerator() state.MessageGenerator {
	userProfile, err := profile.Load(getenv("PROFILE_ROOT", "user"))
	if err != nil {
		log.Printf("profile unavailable for scheduler: %v", err)
	}
	return state.ProfileGenerator{
		Profile: userProfile,
		Weather: weatherAdapter{client: weather.NewQWeatherClient(weather.QWeatherConfig{
			APIKey: getenv("QWEATHER_API_KEY", ""),
			Host:   getenv("QWEATHER_API_HOST", ""),
		})},
		Location: getenv("QWEATHER_DEFAULT_LOCATION", "101020100"),
	}
}

type weatherAdapter struct {
	client *weather.QWeatherClient
}

func (a weatherAdapter) Now(ctx context.Context, location string) (contracts.WeatherCurrent, error) {
	current, err := a.client.Now(ctx, location)
	if err != nil {
		return contracts.WeatherCurrent{}, err
	}
	return contracts.WeatherCurrent{Text: current.Text, TempC: current.TempC, Wind: current.Wind}, nil
}

func (a weatherAdapter) Tomorrow(ctx context.Context, location string) (contracts.WeatherForecast, error) {
	forecast, err := a.client.Tomorrow(ctx, location)
	if err != nil {
		return contracts.WeatherForecast{}, err
	}
	return contracts.WeatherForecast{TextDay: forecast.TextDay, TempMaxC: forecast.TempMaxC, TempMinC: forecast.TempMinC, WindDay: forecast.WindDay}, nil
}
