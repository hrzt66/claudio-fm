package music

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"claudio-fm/server/internal/contracts"
)

const defaultQQMusicuURL = "https://u.y.qq.com/cgi-bin/musicu.fcg"
const defaultQQLyricsURL = "https://c.y.qq.com/lyric/fcgi-bin/fcg_query_lyric_new.fcg"

type Track struct {
	Title      string  `json:"title"`
	Artist     string  `json:"artist"`
	SongMid    string  `json:"songmid"`
	MediaMid   string  `json:"mediaMid,omitempty"`
	Album      string  `json:"album,omitempty"`
	CoverURL   string  `json:"coverUrl,omitempty"`
	SourceURL  string  `json:"sourceUrl,omitempty"`
	PreviewURL string  `json:"previewUrl,omitempty"`
	Duration   float64 `json:"duration,omitempty"`
}

type QQConfig struct {
	BaseURL   string
	LyricsURL string
	Cookie    string
	Client    *http.Client
}

type QQClient struct {
	baseURL   string
	lyricsURL string
	cookie    string
	client    *http.Client
}

func NewQQClient(config QQConfig) *QQClient {
	baseURL := strings.TrimSpace(config.BaseURL)
	if baseURL == "" {
		baseURL = defaultQQMusicuURL
	}
	lyricsURL := strings.TrimSpace(config.LyricsURL)
	if lyricsURL == "" {
		lyricsURL = defaultQQLyricsURL
	}
	client := config.Client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	return &QQClient{baseURL: baseURL, lyricsURL: lyricsURL, cookie: config.Cookie, client: client}
}

func (c *QQClient) Search(ctx context.Context, query string, limit int) ([]Track, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, errors.New("qq music search query is empty")
	}
	if limit <= 0 {
		limit = 5
	}

	body := map[string]any{
		"comm": commonPayload(),
		"req_1": map[string]any{
			"module": "music.search.SearchCgiService",
			"method": "DoSearchForQQMusicDesktop",
			"param": map[string]any{
				"query":        query,
				"num_per_page": limit,
				"page_num":     1,
				"search_type":  0,
			},
		},
	}
	var response searchResponse
	if err := c.do(ctx, body, &response); err != nil {
		return nil, err
	}
	songs := response.Req1.Data.Body.Song.List
	tracks := make([]Track, 0, len(songs))
	for _, song := range songs {
		track := normalizeSong(song)
		if track.Title == "" || track.SongMid == "" {
			continue
		}
		tracks = append(tracks, track)
	}
	return tracks, nil
}

func (c *QQClient) PlayURL(ctx context.Context, track Track) (string, error) {
	songMid := strings.TrimSpace(track.SongMid)
	if songMid == "" {
		return "", errors.New("qq music songmid is empty")
	}
	mediaMid := firstNonEmpty(track.MediaMid, songMid)
	filename := "C400" + mediaMid + ".m4a"
	uin := firstNonEmpty(cookieValue(c.cookie, "uin"), "0")
	guid := firstNonEmpty(cookieValue(c.cookie, "ts_uid"), "10000")

	body := map[string]any{
		"comm": playURLPayload(uin),
		"req_0": map[string]any{
			"module": "vkey.GetVkeyServer",
			"method": "CgiGetVkey",
			"param": map[string]any{
				"guid":      guid,
				"songmid":   []string{songMid},
				"songtype":  []int{0},
				"uin":       uin,
				"loginflag": 1,
				"platform":  "20",
				"filename":  []string{filename},
			},
		},
	}
	var response playURLResponse
	if err := c.do(ctx, body, &response); err != nil {
		return "", err
	}
	if len(response.Req0.Data.MidURLInfo) == 0 {
		return "", errors.New("qq music play url response has no track info")
	}
	purl := strings.TrimSpace(response.Req0.Data.MidURLInfo[0].Purl)
	if purl == "" {
		return "", fmt.Errorf("qq music play url is empty, result %d", response.Req0.Data.MidURLInfo[0].Result)
	}
	baseURL := "https://ws.stream.qqmusic.qq.com/"
	if len(response.Req0.Data.Sip) > 0 && strings.TrimSpace(response.Req0.Data.Sip[0]) != "" {
		baseURL = response.Req0.Data.Sip[0]
	}
	return strings.TrimRight(baseURL, "/") + "/" + strings.TrimLeft(purl, "/"), nil
}

func (c *QQClient) Lyrics(ctx context.Context, songMid string) ([]contracts.Turn, error) {
	songMid = strings.TrimSpace(songMid)
	if songMid == "" {
		return nil, errors.New("qq music songmid is empty")
	}

	body := map[string]any{
		"comm": commonPayload(),
		"req_1": map[string]any{
			"module": "music.musichallSong.PlayLyricInfo",
			"method": "GetPlayLyricInfo",
			"param": map[string]any{
				"songMID":       songMid,
				"qrc":           0,
				"roma":          0,
				"trans":         0,
				"crypt":         0,
				"ct":            6,
				"cv":            80600,
				"interval":      0,
				"lrc_t":         0,
				"qrc_t":         0,
				"trans_t":       0,
				"roma_t":        0,
				"type":          0,
				"format":        "json",
				"outCharset":    "utf-8",
				"needNewCode":   0,
				"platform":      "yqq.json",
				"loginUin":      0,
				"hostUin":       0,
				"notice":        0,
				"inCharset":     "utf8",
				"nobase64":      1,
				"songmid":       songMid,
				"musicid":       0,
				"songtype":      0,
				"callback":      "",
				"jsonpCallback": "",
			},
		},
	}
	var response lyricsResponse
	if err := c.do(ctx, body, &response); err != nil {
		return nil, err
	}
	turns := ParseLRC(response.Req1.Data.Lyric)
	if len(turns) > 0 {
		return turns, nil
	}
	return c.publicLyrics(ctx, songMid)
}

func (c *QQClient) publicLyrics(ctx context.Context, songMid string) ([]contracts.Turn, error) {
	params := url.Values{
		"format":      {"json"},
		"nobase64":    {"1"},
		"songmid":     {songMid},
		"g_tk":        {"5381"},
		"loginUin":    {"0"},
		"hostUin":     {"0"},
		"inCharset":   {"utf8"},
		"outCharset":  {"utf-8"},
		"notice":      {"0"},
		"platform":    {"yqq.json"},
		"needNewCode": {"0"},
	}
	endpoint := strings.TrimRight(c.lyricsURL, "?")
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Referer", "https://y.qq.com/")
	req.Header.Set("User-Agent", "Mozilla/5.0 ClaudioFM/1.0")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("qq music public lyrics request failed: %s: %s", resp.Status, strings.TrimSpace(string(respBody)))
	}

	var response publicLyricsResponse
	if err := json.Unmarshal(respBody, &response); err != nil {
		return nil, err
	}
	return ParseLRC(response.Lyric), nil
}

func (c *QQClient) do(ctx context.Context, payload any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Referer", "https://y.qq.com/")
	req.Header.Set("Origin", "https://y.qq.com")
	req.Header.Set("User-Agent", "Mozilla/5.0 ClaudioFM/1.0")
	if c.cookie != "" {
		req.Header.Set("Cookie", c.cookie)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("qq music request failed: %s: %s", resp.Status, strings.TrimSpace(string(respBody)))
	}
	return json.Unmarshal(respBody, out)
}

func commonPayload() map[string]any {
	return map[string]any{
		"ct":       11,
		"cv":       80600,
		"format":   "json",
		"platform": "yqq.json",
		"uin":      0,
	}
}

func playURLPayload(uin string) map[string]any {
	numericUIN, _ := strconv.Atoi(uin)
	return map[string]any{
		"ct":       20,
		"cv":       0,
		"format":   "json",
		"platform": "yqq.json",
		"uin":      numericUIN,
	}
}

type searchResponse struct {
	Req1 struct {
		Data struct {
			Body struct {
				Song struct {
					List []qqSong `json:"list"`
				} `json:"song"`
			} `json:"body"`
		} `json:"data"`
	} `json:"req_1"`
}

type qqSong struct {
	Title    string `json:"title"`
	Name     string `json:"name"`
	Mid      string `json:"mid"`
	SongMid  string `json:"songmid"`
	Interval int    `json:"interval"`
	File     struct {
		MediaMid string `json:"media_mid"`
	} `json:"file"`
	Album struct {
		Title string `json:"title"`
		Name  string `json:"name"`
		Mid   string `json:"mid"`
	} `json:"album"`
	Singer []struct {
		Name string `json:"name"`
	} `json:"singer"`
}

type lyricsResponse struct {
	Req1 struct {
		Data struct {
			Lyric string `json:"lyric"`
		} `json:"data"`
	} `json:"req_1"`
}

type publicLyricsResponse struct {
	Lyric string `json:"lyric"`
}

type playURLResponse struct {
	Req0 struct {
		Data struct {
			Sip        []string `json:"sip"`
			MidURLInfo []struct {
				Purl   string `json:"purl"`
				Result int    `json:"result"`
			} `json:"midurlinfo"`
		} `json:"data"`
	} `json:"req_0"`
}

func normalizeSong(song qqSong) Track {
	songMid := firstNonEmpty(song.Mid, song.SongMid)
	artistNames := make([]string, 0, len(song.Singer))
	for _, singer := range song.Singer {
		if singer.Name != "" {
			artistNames = append(artistNames, singer.Name)
		}
	}
	return Track{
		Title:     firstNonEmpty(song.Title, song.Name),
		Artist:    strings.Join(artistNames, " / "),
		SongMid:   songMid,
		MediaMid:  song.File.MediaMid,
		Album:     firstNonEmpty(song.Album.Title, song.Album.Name),
		CoverURL:  albumCoverURL(song.Album.Mid),
		SourceURL: songDetailURL(songMid),
		Duration:  float64(song.Interval),
	}
}

func albumCoverURL(albumMid string) string {
	if albumMid == "" {
		return ""
	}
	return "https://y.gtimg.cn/music/photo_new/T002R300x300M000" + albumMid + ".jpg"
}

func songDetailURL(songMid string) string {
	if songMid == "" {
		return ""
	}
	return "https://y.qq.com/n/ryqq/songDetail/" + songMid
}

var lrcTimestampPattern = regexp.MustCompile(`\[(\d+):(\d{2})(?:\.(\d{1,3}))?\]`)

func ParseLRC(value string) []contracts.Turn {
	var timed []contracts.Turn
	for _, rawLine := range strings.Split(strings.ReplaceAll(value, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		matches := lrcTimestampPattern.FindAllStringSubmatch(line, -1)
		if len(matches) == 0 {
			continue
		}
		text := strings.TrimSpace(lrcTimestampPattern.ReplaceAllString(line, ""))
		if text == "" {
			continue
		}
		for _, match := range matches {
			start, ok := parseLRCTimestamp(match)
			if !ok {
				continue
			}
			timed = append(timed, contracts.Turn{Start: start, Text: text})
		}
	}
	for idx := range timed {
		if idx+1 < len(timed) {
			timed[idx].End = timed[idx+1].Start
		} else {
			timed[idx].End = timed[idx].Start + 4
		}
	}
	return timed
}

func parseLRCTimestamp(match []string) (float64, bool) {
	minutes, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, false
	}
	seconds, err := strconv.Atoi(match[2])
	if err != nil {
		return 0, false
	}
	fraction := 0.0
	if len(match) > 3 && match[3] != "" {
		scale := 1.0
		for range match[3] {
			scale *= 10
		}
		value, err := strconv.Atoi(match[3])
		if err != nil {
			return 0, false
		}
		fraction = float64(value) / scale
	}
	return float64(minutes*60+seconds) + fraction, true
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func cookieValue(cookie string, name string) string {
	for _, part := range strings.Split(cookie, ";") {
		key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if ok && key == name {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
