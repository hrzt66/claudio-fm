package main

import (
	"context"
	"testing"
	"time"

	"claudio-fm/server/internal/contracts"
	"claudio-fm/server/internal/music"
)

func TestResolveQueueCurrentTrackFillsPlayablePreviewFromSearch(t *testing.T) {
	response := contracts.MusicQueueResponse{
		Queue: contracts.MusicQueue{
			CurrentIndex: 0,
			Tracks: []contracts.StaticTrack{{
				Title:  "七里香",
				Artist: "周杰伦",
			}},
		},
		CurrentTrack: contracts.StaticTrack{
			Title:  "七里香",
			Artist: "周杰伦",
		},
	}

	resolver := fakeQueueTrackResolver{
		tracks: []music.Track{{
			Title:    "七里香",
			Artist:   "周杰伦",
			SongMid:  "song123",
			MediaMid: "media456",
		}},
		playURL: "https://stream.example/qilixiang.m4a",
	}

	err := resolveQueueCurrentTrack(context.Background(), resolver, &response)
	if err != nil {
		t.Fatalf("resolveQueueCurrentTrack: %v", err)
	}
	if response.CurrentTrack.PreviewURL != "https://stream.example/qilixiang.m4a" {
		t.Fatalf("CurrentTrack = %#v", response.CurrentTrack)
	}
	if response.CurrentTrack.SongMid != "song123" || response.CurrentTrack.MediaMid != "media456" {
		t.Fatalf("CurrentTrack IDs = %#v", response.CurrentTrack)
	}
	if response.Queue.Tracks[0].PreviewURL != "https://stream.example/qilixiang.m4a" {
		t.Fatalf("Queue track = %#v", response.Queue.Tracks[0])
	}
}

func TestRefreshQueueForSlotRebuildsWhenSlotChanges(t *testing.T) {
	profile := contracts.Profile{Playlists: []contracts.Playlist{{
		Name: "喜欢",
		Tracks: []contracts.StaticTrack{{
			Title:  "世界赠予我的",
			Artist: "王菲",
		}},
	}}}

	store := fakeQueueStore{
		loadQueue: contracts.MusicQueue{
			Slot:         "morning",
			CurrentIndex: 0,
			Tracks: []contracts.StaticTrack{{
				Title:  "旧歌",
				Artist: "旧人",
			}},
		},
		ok: true,
	}
	plannerSvc := fakePlannerQueueBuilder{
		queue: contracts.MusicQueue{
			Slot: "ignored",
			Tracks: []contracts.StaticTrack{{
				Title:  "世界赠予我的",
				Artist: "王菲",
			}},
		},
	}

	queue, err := refreshQueueForSlot(context.Background(), &store, &plannerSvc, profile, contracts.MemoryContext{}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC), 10)
	if err != nil {
		t.Fatalf("refreshQueueForSlot: %v", err)
	}
	if queue.Slot != "afternoon" {
		t.Fatalf("Slot = %q", queue.Slot)
	}
	if store.savedQueue.Slot != "afternoon" {
		t.Fatalf("saved queue = %#v", store.savedQueue)
	}
	if plannerSvc.calls != 1 {
		t.Fatalf("planner calls = %d", plannerSvc.calls)
	}
}

type fakeQueueTrackResolver struct {
	tracks    []music.Track
	searchErr error
	playURL   string
	playErr   error
}

func (f fakeQueueTrackResolver) Search(context.Context, string, int) ([]music.Track, error) {
	return f.tracks, f.searchErr
}

func (f fakeQueueTrackResolver) PlayURL(context.Context, music.Track) (string, error) {
	return f.playURL, f.playErr
}

type fakeQueueStore struct {
	loadQueue  contracts.MusicQueue
	savedQueue contracts.MusicQueue
	ok         bool
	loadErr    error
	saveErr    error
}

func (f *fakeQueueStore) MusicQueue() (contracts.MusicQueue, bool, error) {
	return f.loadQueue, f.ok, f.loadErr
}

func (f *fakeQueueStore) SaveMusicQueue(queue contracts.MusicQueue) error {
	f.savedQueue = queue
	return f.saveErr
}

func (f *fakeQueueStore) AdvanceMusicQueue() (contracts.MusicQueue, error) {
	return contracts.MusicQueue{}, nil
}

func (f *fakeQueueStore) InsertMusicQueueTrack(contracts.StaticTrack) (contracts.MusicQueue, error) {
	return contracts.MusicQueue{}, nil
}

type fakePlannerQueueBuilder struct {
	queue contracts.MusicQueue
	err   error
	calls int
}

func (f *fakePlannerQueueBuilder) BuildMusicQueue(context.Context, contracts.Profile, contracts.MemoryContext, time.Time, int) contracts.MusicQueue {
	f.calls++
	return f.queue
}
