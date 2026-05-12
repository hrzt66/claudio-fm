package profile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReadsLocalProfileFiles(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "taste.md"), "Quiet electronic, folk texture.\n")
	mustWrite(t, filepath.Join(dir, "routines.md"), "07:00 morning focus.\n")
	mustWrite(t, filepath.Join(dir, "mood-rules.md"), "Tired means softer vocals.\n")
	mustWrite(t, filepath.Join(dir, "playlists.json"), `[{"name":"Focus","source":"local","tracks":[{"title":"Soft Static","artist":"Demo"}]}]`)

	got, err := Load(dir)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if got.Summary != "Quiet electronic, folk texture." {
		t.Fatalf("Summary = %q", got.Summary)
	}
	if got.Routines != "07:00 morning focus." {
		t.Fatalf("Routines = %q", got.Routines)
	}
	if got.MoodRules != "Tired means softer vocals." {
		t.Fatalf("MoodRules = %q", got.MoodRules)
	}
	if len(got.Playlists) != 1 || got.Playlists[0].Tracks[0].Title != "Soft Static" {
		t.Fatalf("Playlists = %#v", got.Playlists)
	}
}

func mustWrite(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}
