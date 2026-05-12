package music

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestQQClientSearchRequestsMusicuAndNormalizesTracks(t *testing.T) {
	var capturedPath string
	var capturedCookie string
	var capturedBody map[string]any

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedPath = r.URL.Path
		capturedCookie = r.Header.Get("Cookie")
		if err := json.NewDecoder(r.Body).Decode(&capturedBody); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"req_1": {
				"data": {
					"body": {
						"song": {
							"list": [{
								"title": "慢慢喜欢你",
								"mid": "001Qu4I30eVFYb",
								"album": {"title": "我们在中场相遇", "mid": "003RMaRI1iFoYd"},
								"singer": [{"name": "莫文蔚"}],
								"interval": 220
							}]
						}
					}
				}
			}
		}`))
	}))
	defer server.Close()

	client := NewQQClient(QQConfig{
		BaseURL: server.URL + "/cgi-bin/musicu.fcg",
		Cookie:  "uin=123; qm_keyst=abc",
		Client:  server.Client(),
	})

	tracks, err := client.Search(context.Background(), "慢慢喜欢你", 3)
	if err != nil {
		t.Fatalf("Search returned error: %v", err)
	}

	if capturedPath != "/cgi-bin/musicu.fcg" {
		t.Fatalf("Path = %q", capturedPath)
	}
	if capturedCookie != "uin=123; qm_keyst=abc" {
		t.Fatalf("Cookie = %q", capturedCookie)
	}
	if !strings.Contains(capturedBody["req_1"].(map[string]any)["param"].(map[string]any)["query"].(string), "慢慢喜欢你") {
		t.Fatalf("Request body = %#v", capturedBody)
	}
	if capturedBody["comm"].(map[string]any)["ct"].(float64) != 11 {
		t.Fatalf("comm.ct = %#v", capturedBody["comm"])
	}
	if capturedBody["comm"].(map[string]any)["cv"].(float64) != 80600 {
		t.Fatalf("comm.cv = %#v", capturedBody["comm"])
	}
	if capturedBody["comm"].(map[string]any)["platform"].(string) != "yqq.json" {
		t.Fatalf("comm.platform = %#v", capturedBody["comm"])
	}
	if len(tracks) != 1 {
		t.Fatalf("Tracks length = %d", len(tracks))
	}
	if tracks[0].Title != "慢慢喜欢你" {
		t.Fatalf("Title = %q", tracks[0].Title)
	}
	if tracks[0].Artist != "莫文蔚" {
		t.Fatalf("Artist = %q", tracks[0].Artist)
	}
	if tracks[0].SourceURL != "https://y.qq.com/n/ryqq/songDetail/001Qu4I30eVFYb" {
		t.Fatalf("SourceURL = %q", tracks[0].SourceURL)
	}
	if tracks[0].CoverURL == "" {
		t.Fatal("CoverURL is empty")
	}
}

func TestQQClientPlayURLRequestsVkeyAndReturnsPlayableURL(t *testing.T) {
	var capturedBody map[string]any
	var capturedCookie string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capturedCookie = r.Header.Get("Cookie")
		if err := json.NewDecoder(r.Body).Decode(&capturedBody); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"req_0": {
				"data": {
					"sip": ["https://ws.stream.qqmusic.qq.com/"],
					"midurlinfo": [{
						"songmid": "001Qu4I30eVFYb",
						"purl": "C400003RMaRI1iFoYd.m4a?guid=10000&vkey=test&uin=&fromtag=3",
						"result": 0
					}]
				}
			}
		}`))
	}))
	defer server.Close()

	client := NewQQClient(QQConfig{
		BaseURL: server.URL + "/cgi-bin/musicu.fcg",
		Cookie:  "uin=123; qm_keyst=abc",
		Client:  server.Client(),
	})

	url, err := client.PlayURL(context.Background(), Track{
		SongMid:  "001Qu4I30eVFYb",
		MediaMid: "003RMaRI1iFoYd",
	})
	if err != nil {
		t.Fatalf("PlayURL returned error: %v", err)
	}

	if capturedCookie != "uin=123; qm_keyst=abc" {
		t.Fatalf("Cookie = %q", capturedCookie)
	}
	if url != "https://ws.stream.qqmusic.qq.com/C400003RMaRI1iFoYd.m4a?guid=10000&vkey=test&uin=&fromtag=3" {
		t.Fatalf("URL = %q", url)
	}
	if capturedBody["comm"].(map[string]any)["ct"].(float64) != 20 {
		t.Fatalf("comm.ct = %#v", capturedBody["comm"])
	}
	if capturedBody["comm"].(map[string]any)["uin"].(float64) != 123 {
		t.Fatalf("comm.uin = %#v", capturedBody["comm"])
	}
	req := capturedBody["req_0"].(map[string]any)
	if req["module"].(string) != "vkey.GetVkeyServer" || req["method"].(string) != "CgiGetVkey" {
		t.Fatalf("Request body = %#v", capturedBody)
	}
	filename := req["param"].(map[string]any)["filename"].([]any)[0].(string)
	if filename != "C400003RMaRI1iFoYd.m4a" {
		t.Fatalf("filename = %q", filename)
	}
	if req["param"].(map[string]any)["uin"].(string) != "123" {
		t.Fatalf("uin = %#v", req["param"].(map[string]any)["uin"])
	}
}

func TestQQClientLyricsParsesLRCIntoTurns(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"req_1": {
				"data": {
					"lyric": "[00:03.98]我想了一晚上\n[00:06.76]可能真的是我做错了"
				}
			}
		}`))
	}))
	defer server.Close()

	client := NewQQClient(QQConfig{
		BaseURL: server.URL + "/cgi-bin/musicu.fcg",
		Client:  server.Client(),
	})

	turns, err := client.Lyrics(context.Background(), "000Ocojf0Th77h")
	if err != nil {
		t.Fatalf("Lyrics returned error: %v", err)
	}

	if len(turns) != 2 {
		t.Fatalf("Turns length = %d", len(turns))
	}
	if turns[0].Start != 3.98 || turns[0].End != 6.76 || turns[0].Text != "我想了一晚上" {
		t.Fatalf("First turn = %#v", turns[0])
	}
	if turns[1].End != 10.76 {
		t.Fatalf("Last end = %v", turns[1].End)
	}
}

func TestQQClientLyricsFallsBackToPublicLyricEndpoint(t *testing.T) {
	var requestedLegacyLyrics bool

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/cgi-bin/musicu.fcg" {
			_, _ = w.Write([]byte(`{"req_1":{"data":{"lyric":""}}}`))
			return
		}
		if r.URL.Path == "/lyric/fcgi-bin/fcg_query_lyric_new.fcg" {
			requestedLegacyLyrics = true
			if r.URL.Query().Get("songmid") != "001h8nyY1MeB2V" {
				t.Fatalf("songmid = %q", r.URL.Query().Get("songmid"))
			}
			_, _ = w.Write([]byte(`{
				"retcode": 0,
				"lyric": "[00:18.11]Took the breath from my open mouth\n[00:22.26]Never known how it broke me down"
			}`))
			return
		}
		t.Fatalf("unexpected path: %s", r.URL.Path)
	}))
	defer server.Close()

	client := NewQQClient(QQConfig{
		BaseURL:   server.URL + "/cgi-bin/musicu.fcg",
		LyricsURL: server.URL + "/lyric/fcgi-bin/fcg_query_lyric_new.fcg",
		Client:    server.Client(),
	})

	turns, err := client.Lyrics(context.Background(), "001h8nyY1MeB2V")
	if err != nil {
		t.Fatalf("Lyrics returned error: %v", err)
	}

	if !requestedLegacyLyrics {
		t.Fatal("expected public lyric endpoint fallback")
	}
	if len(turns) != 2 {
		t.Fatalf("Turns length = %d", len(turns))
	}
	if turns[0].Text != "Took the breath from my open mouth" {
		t.Fatalf("First turn = %#v", turns[0])
	}
}
