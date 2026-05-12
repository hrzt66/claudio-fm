package voice

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCacheSynthesizerWritesAudioOnceAndReturnsURL(t *testing.T) {
	dir := t.TempDir()
	synth := &fakeSynthesizer{audio: Audio{Bytes: []byte("mp3-bytes"), ContentType: "audio/mpeg"}}
	cache := NewCacheSynthesizer(synth, dir, "/tts")

	first, err := cache.SynthesizeURL(context.Background(), "早安，频道已经调好。")
	if err != nil {
		t.Fatalf("SynthesizeURL returned error: %v", err)
	}
	second, err := cache.SynthesizeURL(context.Background(), "早安，频道已经调好。")
	if err != nil {
		t.Fatalf("Second SynthesizeURL returned error: %v", err)
	}

	if first.URL == "" || first.URL != second.URL {
		t.Fatalf("URLs = %q %q", first.URL, second.URL)
	}
	if synth.calls != 1 {
		t.Fatalf("Synthesize calls = %d", synth.calls)
	}
	if first.ContentType != "audio/mpeg" {
		t.Fatalf("ContentType = %q", first.ContentType)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.Base(first.URL))); err != nil {
		t.Fatalf("cached file missing: %v", err)
	}
}

type fakeSynthesizer struct {
	audio Audio
	calls int
}

func (f *fakeSynthesizer) Synthesize(context.Context, string) (Audio, error) {
	f.calls++
	return f.audio, nil
}
