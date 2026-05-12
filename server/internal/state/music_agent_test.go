package state

import (
	"path/filepath"
	"testing"

	"claudio-fm/server/internal/contracts"
)

func TestMusicAgentStoreSaveThenLoadSession(t *testing.T) {
	store := NewMusicAgentStore(filepath.Join(t.TempDir(), "music_agent_state.json"))

	session := contracts.MusicSessionState{
		CurrentMission:   "keep a soft night queue",
		InteractionMode:  "radio",
		CurrentQueueID:   "night-2026-05-12T21",
		LastBehaviorMode: "continuation",
		CurrentTrack: contracts.StaticTrack{
			Title:  "Space Song",
			Artist: "Beach House",
		},
		OpenDecision: &contracts.PendingDecision{
			Kind:   "track_choice",
			Prompt: "选一个版本开始放。",
			Options: []contracts.StaticTrack{{
				Title:  "晴天",
				Artist: "周杰伦",
			}},
		},
	}

	if err := store.Save(session); err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, ok, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !ok {
		t.Fatal("expected saved session to exist")
	}
	if got.CurrentMission != session.CurrentMission {
		t.Fatalf("CurrentMission = %q", got.CurrentMission)
	}
	if got.OpenDecision == nil || got.OpenDecision.Kind != "track_choice" {
		t.Fatalf("OpenDecision = %#v", got.OpenDecision)
	}
	if got.UpdatedAt == "" {
		t.Fatal("UpdatedAt is empty")
	}
}

func TestMusicAgentStoreLoadMissingSessionReturnsNotFound(t *testing.T) {
	store := NewMusicAgentStore(filepath.Join(t.TempDir(), "missing.json"))

	got, ok, err := store.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if ok {
		t.Fatal("expected missing session to report ok=false")
	}
	if got.CurrentMission != "" || got.OpenDecision != nil || got.UpdatedAt != "" {
		t.Fatalf("got = %#v", got)
	}
}
