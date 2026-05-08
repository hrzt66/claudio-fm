package state

import (
	"path/filepath"
	"testing"

	"claudio-fm/server/internal/contracts"
)

func TestStoreAppendsMessages(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store := NewStore(path)

	if err := store.AppendMessage("hello"); err != nil {
		t.Fatalf("AppendMessage first: %v", err)
	}
	if err := store.AppendMessage("world"); err != nil {
		t.Fatalf("AppendMessage second: %v", err)
	}

	snapshot, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(snapshot.Messages) != 2 {
		t.Fatalf("Messages length = %d", len(snapshot.Messages))
	}
	if snapshot.Messages[1] != "world" {
		t.Fatalf("Messages[1] = %q", snapshot.Messages[1])
	}
}

func TestStoreSaveMusicQueueThenLoadsSavedQueue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store := NewStore(path)

	queue := contracts.MusicQueue{
		Slot:         "morning",
		GeneratedAt:  "2026-05-08T08:00:00Z",
		CurrentIndex: 1,
		Tracks: []contracts.StaticTrack{
			{Title: "Alpha", Artist: "Ada"},
			{Title: "Beta", Artist: "Ben"},
		},
		Reason: "test queue",
	}

	if err := store.SaveMusicQueue(queue); err != nil {
		t.Fatalf("SaveMusicQueue: %v", err)
	}

	got, ok, err := store.MusicQueue()
	if err != nil {
		t.Fatalf("MusicQueue: %v", err)
	}
	if !ok {
		t.Fatal("MusicQueue ok = false")
	}
	if got.Slot != queue.Slot {
		t.Fatalf("Slot = %q, want %q", got.Slot, queue.Slot)
	}
	if got.GeneratedAt != queue.GeneratedAt {
		t.Fatalf("GeneratedAt = %q, want %q", got.GeneratedAt, queue.GeneratedAt)
	}
	if got.CurrentIndex != queue.CurrentIndex {
		t.Fatalf("CurrentIndex = %d, want %d", got.CurrentIndex, queue.CurrentIndex)
	}
	if len(got.Tracks) != len(queue.Tracks) {
		t.Fatalf("Tracks length = %d, want %d", len(got.Tracks), len(queue.Tracks))
	}
	if got.Tracks[1].Title != "Beta" {
		t.Fatalf("Tracks[1].Title = %q", got.Tracks[1].Title)
	}
	if got.UpdatedAt == "" {
		t.Fatal("UpdatedAt is empty")
	}
}

func TestStoreMusicQueueTreatsEmptySavedQueueAsMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store := NewStore(path)

	if err := store.SaveMusicQueue(contracts.MusicQueue{}); err != nil {
		t.Fatalf("SaveMusicQueue: %v", err)
	}

	_, ok, err := store.MusicQueue()
	if err != nil {
		t.Fatalf("MusicQueue: %v", err)
	}
	if ok {
		t.Fatal("MusicQueue ok = true, want false for empty saved queue")
	}
}

func TestStoreAdvanceMusicQueueWrapsToFirstTrack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store := NewStore(path)

	queue := contracts.MusicQueue{
		CurrentIndex: 1,
		Tracks: []contracts.StaticTrack{
			{Title: "Alpha", Artist: "Ada"},
			{Title: "Beta", Artist: "Ben"},
		},
	}
	if err := store.SaveMusicQueue(queue); err != nil {
		t.Fatalf("SaveMusicQueue: %v", err)
	}

	got, err := store.AdvanceMusicQueue()
	if err != nil {
		t.Fatalf("AdvanceMusicQueue: %v", err)
	}
	if got.CurrentIndex != 0 {
		t.Fatalf("CurrentIndex = %d, want 0", got.CurrentIndex)
	}
}

func TestStoreInsertMusicQueueTrackInsertsAtCurrentIndexAndTrims(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store := NewStore(path)

	tracks := make([]contracts.StaticTrack, 10)
	for i := range tracks {
		tracks[i] = contracts.StaticTrack{
			Title:  string(rune('A' + i)),
			Artist: "Artist",
		}
	}
	queue := contracts.MusicQueue{
		CurrentIndex: 2,
		Tracks:       tracks,
	}
	if err := store.SaveMusicQueue(queue); err != nil {
		t.Fatalf("SaveMusicQueue: %v", err)
	}

	inserted := contracts.StaticTrack{Title: "Requested", Artist: "Listener"}
	got, err := store.InsertMusicQueueTrack(inserted)
	if err != nil {
		t.Fatalf("InsertMusicQueueTrack: %v", err)
	}

	if got.CurrentIndex != 2 {
		t.Fatalf("CurrentIndex = %d, want 2", got.CurrentIndex)
	}
	if len(got.Tracks) != 10 {
		t.Fatalf("Tracks length = %d, want 10", len(got.Tracks))
	}
	if got.Tracks[2].Title != "Requested" {
		t.Fatalf("Tracks[2].Title = %q, want Requested", got.Tracks[2].Title)
	}
	if got.Tracks[3].Title != "C" {
		t.Fatalf("Tracks[3].Title = %q, want shifted current track C", got.Tracks[3].Title)
	}
	if got.Tracks[9].Title != "I" {
		t.Fatalf("Tracks[9].Title = %q, want I after trimming final track", got.Tracks[9].Title)
	}
}

func TestStoreInsertMusicQueueTrackMovesToExistingDuplicate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store := NewStore(path)

	queue := contracts.MusicQueue{
		CurrentIndex: 0,
		Tracks: []contracts.StaticTrack{
			{Title: "Alpha", Artist: "Ada"},
			{Title: "  Beta  ", Artist: "BEN"},
			{Title: "Gamma", Artist: "Gia"},
		},
	}
	if err := store.SaveMusicQueue(queue); err != nil {
		t.Fatalf("SaveMusicQueue: %v", err)
	}

	got, err := store.InsertMusicQueueTrack(contracts.StaticTrack{Title: "beta", Artist: " ben "})
	if err != nil {
		t.Fatalf("InsertMusicQueueTrack: %v", err)
	}

	if got.CurrentIndex != 1 {
		t.Fatalf("CurrentIndex = %d, want duplicate index 1", got.CurrentIndex)
	}
	if len(got.Tracks) != 3 {
		t.Fatalf("Tracks length = %d, want 3", len(got.Tracks))
	}
	if got.Tracks[1].Title != "  Beta  " {
		t.Fatalf("Tracks[1].Title = %q, want original duplicate retained", got.Tracks[1].Title)
	}
}
