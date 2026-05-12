package voice

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFishClientSynthesizeRequestsTTSAndReturnsAudio(t *testing.T) {
	var captured struct {
		Method        string
		Path          string
		Authorization string
		ContentType   string
		Model         string
		Body          map[string]any
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.Method = r.Method
		captured.Path = r.URL.Path
		captured.Authorization = r.Header.Get("Authorization")
		captured.ContentType = r.Header.Get("Content-Type")
		captured.Model = r.Header.Get("model")
		if err := json.NewDecoder(r.Body).Decode(&captured.Body); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write([]byte("mp3-bytes"))
	}))
	defer server.Close()

	client := NewFishClient(FishConfig{
		APIKey:      "test-key",
		BaseURL:     server.URL,
		Model:       "s2-pro",
		ReferenceID: "voice-id",
		Client:      server.Client(),
	})

	audio, err := client.Synthesize(context.Background(), "早安，频道已经调好。")
	if err != nil {
		t.Fatalf("Synthesize returned error: %v", err)
	}

	if captured.Method != http.MethodPost {
		t.Fatalf("Method = %q", captured.Method)
	}
	if captured.Path != "/v1/tts" {
		t.Fatalf("Path = %q", captured.Path)
	}
	if captured.Authorization != "Bearer test-key" {
		t.Fatalf("Authorization = %q", captured.Authorization)
	}
	if captured.ContentType != "application/json" {
		t.Fatalf("Content-Type = %q", captured.ContentType)
	}
	if captured.Model != "s2-pro" {
		t.Fatalf("model header = %q", captured.Model)
	}
	if captured.Body["text"] != "早安，频道已经调好。" {
		t.Fatalf("text = %#v", captured.Body["text"])
	}
	if captured.Body["format"] != "mp3" {
		t.Fatalf("format = %#v", captured.Body["format"])
	}
	if captured.Body["reference_id"] != "voice-id" {
		t.Fatalf("reference_id = %#v", captured.Body["reference_id"])
	}
	if string(audio.Bytes) != "mp3-bytes" {
		t.Fatalf("Audio bytes = %q", string(audio.Bytes))
	}
	if audio.ContentType != "audio/mpeg" {
		t.Fatalf("ContentType = %q", audio.ContentType)
	}
}
