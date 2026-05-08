package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"claudio-fm/server/internal/contracts"
	"claudio-fm/server/internal/music"
)

func TestStreamMusicProxiesAudioWithRange(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") != "bytes=0-3" {
			t.Fatalf("Range header = %q", r.Header.Get("Range"))
		}
		w.Header().Set("Content-Type", "audio/mp4")
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Range", "bytes 0-3/8")
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write([]byte("ftyp"))
	}))
	defer upstream.Close()

	handler := streamMusicHandler(fakePlayURLResolver{playURL: upstream.URL})
	req := httptest.NewRequest(http.MethodGet, "/api/music/stream?songmid=001&mediaMid=002", nil)
	req.Header.Set("Range", "bytes=0-3")
	rec := httptest.NewRecorder()

	handler(rec, req)
	resp := rec.Result()
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusPartialContent {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if resp.Header.Get("Content-Type") != "audio/mp4" {
		t.Fatalf("Content-Type = %q", resp.Header.Get("Content-Type"))
	}
	if resp.Header.Get("Content-Range") != "bytes 0-3/8" {
		t.Fatalf("Content-Range = %q", resp.Header.Get("Content-Range"))
	}
	if string(body) != "ftyp" {
		t.Fatalf("body = %q", string(body))
	}
}

func TestProxyEpisodeMusicPreviewURLUsesGatewayStream(t *testing.T) {
	episode := contracts.Episode{
		Music: contracts.Music{
			Static: contracts.StaticTrack{
				Title:      "Anchor",
				Artist:     "Novo Amor",
				SongMid:    "001h8nyY1MeB2V",
				MediaMid:   "003jX2YZ0Hjk11",
				PreviewURL: "https://ws.stream.qqmusic.qq.com/C400003jX2YZ0Hjk11.m4a?vkey=test",
			},
		},
	}
	req := httptest.NewRequest(http.MethodGet, "http://gateway.test/api/now", nil)

	rewriteEpisodeMusicPreview(req, &episode)

	if !strings.HasPrefix(episode.Music.Static.PreviewURL, "http://gateway.test/api/music/stream?") {
		t.Fatalf("PreviewURL = %q", episode.Music.Static.PreviewURL)
	}
	if !strings.Contains(episode.Music.Static.PreviewURL, "songmid=001h8nyY1MeB2V") {
		t.Fatalf("PreviewURL missing songmid: %q", episode.Music.Static.PreviewURL)
	}
	if !strings.Contains(episode.Music.Static.PreviewURL, "mediaMid=003jX2YZ0Hjk11") {
		t.Fatalf("PreviewURL missing mediaMid: %q", episode.Music.Static.PreviewURL)
	}
}

func TestCurrentTrackFromQueueClampsIndex(t *testing.T) {
	queue := contracts.MusicQueue{
		CurrentIndex: 99,
		Tracks: []contracts.StaticTrack{
			{Title: "A", Artist: "One"},
			{Title: "B", Artist: "Two"},
		},
	}

	track := currentQueueTrack(queue)

	if track.Title != "A" {
		t.Fatalf("track = %#v", track)
	}
}

func TestRewriteQueueCurrentPreviewUsesGatewayStream(t *testing.T) {
	response := contracts.MusicQueueResponse{
		Queue: contracts.MusicQueue{
			CurrentIndex: 0,
			Tracks: []contracts.StaticTrack{{
				Title:      "Anchor",
				Artist:     "Novo Amor",
				SongMid:    "001h8nyY1MeB2V",
				MediaMid:   "003jX2YZ0Hjk11",
				PreviewURL: "https://ws.stream.qqmusic.qq.com/C400003jX2YZ0Hjk11.m4a?vkey=test",
			}},
		},
	}
	req := httptest.NewRequest(http.MethodGet, "http://gateway.test/api/music/queue", nil)
	response.CurrentTrack = currentQueueTrack(response.Queue)

	rewriteQueuePreview(req, &response)

	if !strings.HasPrefix(response.CurrentTrack.PreviewURL, "http://gateway.test/api/music/stream?") {
		t.Fatalf("CurrentTrack PreviewURL = %q", response.CurrentTrack.PreviewURL)
	}
	if response.Queue.Tracks[0].PreviewURL != response.CurrentTrack.PreviewURL {
		t.Fatalf("queue track preview was not rewritten: %#v", response.Queue.Tracks[0])
	}
}

type fakePlayURLResolver struct {
	playURL string
	err     error
}

func (f fakePlayURLResolver) PlayURL(context.Context, music.Track) (string, error) {
	return f.playURL, f.err
}
