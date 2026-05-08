package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"claudio-fm/server/internal/brain"
	"claudio-fm/server/internal/contracts"
	"claudio-fm/server/internal/httpx"
	"claudio-fm/server/internal/music"
	"claudio-fm/server/internal/planner"
)

func main() {
	plannerService := planner.NewServiceWithOptions(planner.ServiceOptions{
		Brain: configuredBrain(),
		Music: configuredQQMusic(),
	})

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
			DisplayLanguage string                  `json:"displayLanguage"`
		}
		if err := httpx.ReadJSON(r, &req); err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if req.Memory.DisplayLanguage == "" {
			req.Memory.DisplayLanguage = req.DisplayLanguage
		}
		httpx.WriteJSON(w, http.StatusOK, plannerService.BuildChatResponseWithMemory(r.Context(), req.Profile, req.Message, req.Memory, time.Now()))
	})
	mux.HandleFunc("/music/queue/recommend", func(w http.ResponseWriter, r *http.Request) {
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

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
