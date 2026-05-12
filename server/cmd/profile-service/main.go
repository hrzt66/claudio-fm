package main

import (
	"log"
	"net/http"
	"os"

	"claudio-fm/server/internal/contracts"
	"claudio-fm/server/internal/httpx"
	"claudio-fm/server/internal/profile"
)

func main() {
	root := getenv("PROFILE_ROOT", "user")
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, contracts.Health{Service: "profile", Status: "ok"})
	})
	mux.HandleFunc("/profile", func(w http.ResponseWriter, r *http.Request) {
		result, err := profile.Load(root)
		if err != nil {
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, result)
	})
	log.Fatal(http.ListenAndServe(getenv("ADDR", ":8081"), httpx.WithCORS(mux)))
}

func getenv(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
