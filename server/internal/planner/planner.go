package planner

import (
	"context"
	"hash/fnv"
	"strings"
	"time"

	"claudio-fm/server/internal/brain"
	"claudio-fm/server/internal/contracts"
	"claudio-fm/server/internal/musicagent"
	"claudio-fm/server/internal/music"
)

type Service struct {
	brain      brain.Planner
	music      MusicResolver
	musicAgent MusicAgent
}

type ServiceOptions struct {
	Brain      brain.Planner
	Music      MusicResolver
	MusicAgent MusicAgent
}

type MusicResolver interface {
	Search(ctx context.Context, query string, limit int) ([]music.Track, error)
	Lyrics(ctx context.Context, songMid string) ([]contracts.Turn, error)
	PlayURL(ctx context.Context, track music.Track) (string, error)
}

type MusicAgent interface {
	Run(ctx context.Context, req musicagent.Request) (musicagent.Result, error)
}

func NewService(brainPlanner brain.Planner) Service {
	return Service{brain: brainPlanner}
}

func NewServiceWithOptions(options ServiceOptions) Service {
	return Service{brain: options.Brain, music: options.Music, musicAgent: options.MusicAgent}
}

func (s Service) BuildEpisode(ctx context.Context, profile contracts.Profile, now time.Time) contracts.Episode {
	episode := BuildEpisode(profile, now)
	if s.brain == nil {
		return s.resolveMusic(ctx, episode)
	}
	plan, err := s.brain.PlanEpisode(ctx, profile, now)
	if err != nil {
		return s.resolveMusic(ctx, episode)
	}
	episode = episodeFromBrainPlan(episode, plan)
	return s.resolveMusic(ctx, episode)
}

func (s Service) BuildChatResponse(ctx context.Context, profile contracts.Profile, message string, now time.Time) contracts.ChatResponse {
	return s.BuildChatResponseWithSession(ctx, profile, message, contracts.MemoryContext{}, contracts.MusicSessionState{}, now)
}

func (s Service) BuildChatResponseWithMemory(ctx context.Context, profile contracts.Profile, message string, memory contracts.MemoryContext, now time.Time) contracts.ChatResponse {
	return s.BuildChatResponseWithSession(ctx, profile, message, memory, contracts.MusicSessionState{}, now)
}

func (s Service) BuildChatResponseWithSession(ctx context.Context, profile contracts.Profile, message string, memory contracts.MemoryContext, session contracts.MusicSessionState, now time.Time) contracts.ChatResponse {
	if s.musicAgent != nil {
		result, err := s.musicAgent.Run(ctx, musicagent.Request{
			Profile: profile,
			Message: message,
			Memory:  memory,
			Session: session,
			Now:     now,
		})
		if err == nil && strings.TrimSpace(result.Response.Reply) != "" {
			result.Response.Actions = mergeChatActions(result.Response.Actions, parseChatActions(profile, message, now))
			if shouldUseBrainQueueForChat(message, result.Response.Actions) {
				queue := s.BuildMusicQueue(ctx, profile, memory, now, 3)
				if len(queue.Tracks) > 0 {
					result.Response.Actions = songActionsFromTracks(queue.Tracks)
				}
			}
			result.Response.Episode = s.resolveMusic(ctx, BuildEpisode(profile, now))
			return result.Response
		}
	}
	if chatPlanner, ok := s.brain.(brain.ChatPlanner); ok {
		response, err := chatPlanner.PlanChat(ctx, profile, message, memory, now)
		if err == nil && strings.TrimSpace(response.Reply) != "" {
			if shouldUseBrainQueueForChat(message, response.Actions) {
				queue := s.BuildMusicQueue(ctx, profile, memory, now, 3)
				if len(queue.Tracks) > 0 {
					response.Actions = songActionsFromTracks(queue.Tracks)
				}
			}
			response.Actions = mergeChatActions(response.Actions, parseChatActions(profile, message, now))
			response.Episode = s.resolveMusic(ctx, BuildEpisode(profile, now))
			return response
		}
	}
	response := BuildChatResponseWithMemory(profile, message, memory, now)
	if shouldUseBrainQueueForChat(message, response.Actions) {
		queue := s.BuildMusicQueue(ctx, profile, memory, now, 3)
		if len(queue.Tracks) > 0 {
			response.Actions = songActionsFromTracks(queue.Tracks)
			response.Reply = actionAwareReply(message, memory, response.Actions)
		}
	}
	response.Episode = s.resolveMusic(ctx, response.Episode)
	return response
}

func (s Service) BuildMusicQueue(ctx context.Context, profile contracts.Profile, memory contracts.MemoryContext, now time.Time, count int) contracts.MusicQueue {
	slot := MusicSlotForTime(now)
	candidates := queueCandidates(profile.Playlists)
	if queuePlanner, ok := s.brain.(brain.QueuePlanner); ok {
		queue, err := queuePlanner.PlanMusicQueue(ctx, profile, memory, slot, count, now)
		if err == nil {
			queue = sanitizeMusicQueue(queue, candidates, slot, count)
			if len(queue.Tracks) > 0 {
				return queue
			}
		}
	}
	return fallbackMusicQueue(candidates, slot, count)
}

func MusicSlotForTime(now time.Time) string {
	hour := now.Hour()
	switch {
	case hour >= 7 && hour < 12:
		return "morning"
	case hour >= 12 && hour < 18:
		return "afternoon"
	case hour >= 18 && hour < 24:
		return "night"
	default:
		return "default"
	}
}

func queueCandidates(playlists []contracts.Playlist) []contracts.StaticTrack {
	candidates := []contracts.StaticTrack{}
	seen := map[string]bool{}
	for _, playlist := range playlists {
		if source := strings.TrimSpace(playlist.Source); source != "" && !strings.EqualFold(source, "local") {
			continue
		}
		for _, track := range playlist.Tracks {
			key := trackKey(track)
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			candidates = append(candidates, track)
		}
	}
	return candidates
}

func sanitizeMusicQueue(queue contracts.MusicQueue, candidates []contracts.StaticTrack, slot string, count int) contracts.MusicQueue {
	if count <= 0 {
		count = len(queue.Tracks)
	}
	byKey := map[string]contracts.StaticTrack{}
	for _, candidate := range candidates {
		key := trackKey(candidate)
		if key != "" {
			byKey[key] = candidate
		}
	}

	used := map[string]bool{}
	tracks := make([]contracts.StaticTrack, 0, count)
	for _, track := range queue.Tracks {
		key := trackKey(track)
		candidate, ok := byKey[key]
		if !ok || used[key] {
			continue
		}
		tracks = append(tracks, candidate)
		used[key] = true
		if len(tracks) >= count {
			break
		}
	}

	if len(candidates) > 0 {
		for offset := 0; len(tracks) < count; offset++ {
			candidate := candidates[offset%len(candidates)]
			key := trackKey(candidate)
			if key == "" {
				continue
			}
			if used[key] && len(used) < len(candidates) {
				continue
			}
			if !used[key] {
				used[key] = true
			}
			tracks = append(tracks, candidate)
		}
	}

	reason := strings.TrimSpace(queue.Reason)
	if reason == "" {
		reason = "Local playlist queue."
	}
	return contracts.MusicQueue{
		Slot:         slot,
		GeneratedAt:  queue.GeneratedAt,
		UpdatedAt:    queue.UpdatedAt,
		CurrentIndex: 0,
		Tracks:       tracks,
		Reason:       reason,
	}
}

func fallbackMusicQueue(candidates []contracts.StaticTrack, slot string, count int) contracts.MusicQueue {
	if count <= 0 {
		count = len(candidates)
	}
	tracks := selectSlotRecommendations(candidates, slot, count)
	return contracts.MusicQueue{
		Slot:         slot,
		CurrentIndex: 0,
		Tracks:       tracks,
		Reason:       "fallback queue from local playlist candidates",
	}
}

func trackKey(track contracts.StaticTrack) string {
	title := strings.ToLower(strings.TrimSpace(track.Title))
	artist := strings.ToLower(strings.TrimSpace(track.Artist))
	if title == "" || artist == "" {
		return ""
	}
	return title + "\x00" + artist
}

func BuildEpisode(profile contracts.Profile, now time.Time) contracts.Episode {
	title := "Late Signal"
	tagline := "A small broadcast for the part of you still awake."
	if now.Hour() >= 5 && now.Hour() < 12 {
		title = "Morning Signal"
		tagline = "A small broadcast for focused work."
	} else if now.Hour() >= 12 && now.Hour() < 18 {
		title = "Afternoon Signal"
		tagline = "A steady signal for the middle of the day."
	}

	track := contracts.StaticTrack{
		Title:     "Soft Static",
		Artist:    "Local Adapter",
		SourceURL: "",
	}
	if profileTrack, ok := selectProfileTrack(profile.Playlists); ok {
		track = profileTrack
	}

	preference := firstSentence(profile.Summary)
	turns := []contracts.Turn{
		{Who: "Mira", Start: 0, End: 5, Text: "This is Memory FM, tuned through your local Claudio signal."},
		{Who: "Mira", Start: 5, End: 12, Text: "I found a track that fits the shape of your listening habits."},
		{Who: "Mira", Start: 12, End: 21, Text: "Today we are keeping close to " + preference},
		{Who: "Mira", Start: 21, End: 30, Text: "No rush. Let the next few minutes arrive one line at a time."},
	}

	return contracts.Episode{
		Station:   "Memory FM",
		Frequency: "FM 87.6",
		Title:     title,
		Tagline:   tagline,
		Host:      contracts.Host{Name: "Mira", Initials: "M"},
		Music:     contracts.Music{Source: "local", Static: track},
		Duration:  38,
		Turns:     turns,
		Plan:      BuildDailyPlan(now).Items,
	}
}

func episodeFromBrainPlan(base contracts.Episode, plan brain.Plan) contracts.Episode {
	base.Tagline = firstNonEmpty(plan.Reason, base.Tagline)
	base.Music = contracts.Music{Source: "brain", Static: plan.Play}
	if base.Music.Static.Title == "" {
		base.Music.Static.Title = "Soft Static"
	}
	if base.Music.Static.Artist == "" {
		base.Music.Static.Artist = "Claudio"
	}

	turns := make([]contracts.Turn, 0, len(plan.Say))
	start := 0.0
	for _, line := range plan.Say {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		end := start + 6
		turns = append(turns, contracts.Turn{Who: base.Host.Name, Start: start, End: end, Text: line})
		start = end
	}
	if len(turns) > 0 {
		base.Turns = turns
		base.Duration = start + 8
	}
	return base
}

func (s Service) resolveMusic(ctx context.Context, episode contracts.Episode) contracts.Episode {
	if s.music == nil {
		return episode
	}
	query := strings.TrimSpace(strings.Join([]string{episode.Music.Static.Title, episode.Music.Static.Artist}, " "))
	if query == "" {
		return episode
	}
	tracks, err := s.music.Search(ctx, query, 1)
	if err != nil || len(tracks) == 0 {
		return episode
	}
	track := tracks[0]
	episode.Music = contracts.Music{
		Source: "qqMusic",
		Static: contracts.StaticTrack{
			Title:     firstNonEmpty(track.Title, episode.Music.Static.Title),
			Artist:    firstNonEmpty(track.Artist, episode.Music.Static.Artist),
			SongMid:   track.SongMid,
			MediaMid:  track.MediaMid,
			SourceURL: track.SourceURL,
		},
	}
	if track.PreviewURL != "" {
		episode.Music.Static.PreviewURL = track.PreviewURL
	} else if url, err := s.music.PlayURL(ctx, track); err == nil {
		episode.Music.Static.PreviewURL = url
	}
	if track.Duration > 0 {
		episode.Duration = track.Duration
	}
	if track.SongMid == "" {
		return episode
	}
	turns, err := s.music.Lyrics(ctx, track.SongMid)
	if err != nil || len(turns) == 0 {
		return episode
	}
	for idx := range turns {
		if turns[idx].Who == "" {
			turns[idx].Who = firstNonEmpty(track.Artist, episode.Host.Name)
		}
	}
	episode.Turns = turns
	if turns[len(turns)-1].End > 0 && track.Duration <= 0 {
		episode.Duration = turns[len(turns)-1].End
	}
	return episode
}

func BuildDailyPlan(now time.Time) contracts.DailyPlan {
	return contracts.DailyPlan{
		Date: now.Format("2006-01-02"),
		Items: []contracts.PlanItem{
			{Time: "07:00", Title: "Morning Signal", Reason: "Start focused and low-friction."},
			{Time: "14:00", Title: "Afternoon Reset", Reason: "Keep momentum without adding noise."},
			{Time: "21:30", Title: "Night Exhale", Reason: "Wind down with softer edges."},
		},
	}
}

func selectProfileTrack(playlists []contracts.Playlist) (contracts.StaticTrack, bool) {
	for _, playlist := range playlists {
		if strings.EqualFold(strings.TrimSpace(playlist.Name), "focus") {
			continue
		}
		if len(playlist.Tracks) > 0 {
			return playlist.Tracks[0], true
		}
	}
	for _, playlist := range playlists {
		if len(playlist.Tracks) > 0 {
			return playlist.Tracks[0], true
		}
	}
	return contracts.StaticTrack{}, false
}

func BuildChatResponse(profile contracts.Profile, message string, now time.Time) contracts.ChatResponse {
	return BuildChatResponseWithMemory(profile, message, contracts.MemoryContext{}, now)
}

func BuildChatResponseWithMemory(profile contracts.Profile, message string, memory contracts.MemoryContext, now time.Time) contracts.ChatResponse {
	episode := BuildEpisode(profile, now)
	actions := parseChatActions(profile, message, now)
	reply := actionAwareReply(message, memory, actions)
	return contracts.ChatResponse{Reply: reply, Episode: episode, Actions: actions}
}

func shouldUseBrainQueueForChat(message string, actions []contracts.ChatAction) bool {
	if !multipleSongRecommendationIntent(strings.ToLower(strings.TrimSpace(message))) {
		return false
	}
	for _, action := range actions {
		if action.Type == "recommend_song" && strings.TrimSpace(action.Params["query"]) == "" {
			return true
		}
	}
	return len(actions) == 0
}

func songActionsFromTracks(tracks []contracts.StaticTrack) []contracts.ChatAction {
	actions := make([]contracts.ChatAction, 0, len(tracks))
	seen := map[string]bool{}
	for _, track := range tracks {
		key := trackKey(track)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		params := map[string]string{
			"query":  strings.TrimSpace(strings.Join([]string{track.Artist, track.Title}, " ")),
			"title":  strings.TrimSpace(track.Title),
			"artist": strings.TrimSpace(track.Artist),
		}
		actions = append(actions, contracts.ChatAction{Type: "recommend_song", Params: params})
	}
	return actions
}

func parseChatActions(profile contracts.Profile, message string, now time.Time) []contracts.ChatAction {
	text := strings.ToLower(strings.TrimSpace(message))
	actions := []contracts.ChatAction{}
	add := func(actionType string, params map[string]string) {
		for _, action := range actions {
			if action.Type == actionType && sameParams(action.Params, params) {
				return
			}
		}
		actions = append(actions, contracts.ChatAction{Type: actionType, Params: params})
	}

	if containsAny(text, "暂停", "停一下", "pause") {
		add("player_pause", nil)
	}
	if containsAny(text, "播放", "继续放", "开始放", "play") && !containsAny(text, "播放列表") {
		add("player_play", nil)
	}
	if containsAny(text, "重播", "重新播放", "再来一遍", "replay") {
		add("player_replay", nil)
	}
	if containsAny(text, "切到音乐", "打开音乐", "音乐列表", "music") || isMusicTabReference(text) {
		add("switch_mode", map[string]string{"mode": "music"})
	}
	if containsAny(text, "切到播客", "切到广播", "打开广播", "broadcast") {
		add("switch_mode", map[string]string{"mode": "broadcast"})
	}
	if containsAny(text, "切到brain", "切到 brain", "打开brain", "打开 brain") {
		add("switch_mode", map[string]string{"mode": "brain"})
	}
	if query, title, artist, ok := requestedSong(message); ok {
		params := map[string]string{"query": query}
		if title != "" {
			params["title"] = title
		}
		if artist != "" {
			params["artist"] = artist
		}
		add("recommend_song", params)
	}
	if multipleSongRecommendationIntent(text) {
		// Leave multi-song selection to the chat planner / music queue path.
	} else if containsAny(text, "换一首", "推荐", "来一首", "放一首") {
		add("recommend_song", map[string]string{"mood": recommendationMood(text)})
	}
	if containsAny(text, "记住", "记一下", "以后") {
		add("remember_preference", map[string]string{"text": strings.TrimSpace(message)})
	}
	if containsAny(text, "今天天气", "今天的天气", "today weather") {
		add("weather_today", nil)
	}
	if containsAny(text, "明天天气", "明天的天气", "tomorrow weather") {
		add("weather_tomorrow", nil)
	}
	return actions
}

func mergeChatActions(primary []contracts.ChatAction, fallback []contracts.ChatAction) []contracts.ChatAction {
	merged := append([]contracts.ChatAction{}, primary...)
	for _, action := range fallback {
		if action.Type == "recommend_song" && hasRequestedSongAction(merged) {
			continue
		}
		exists := false
		for _, existing := range merged {
			if existing.Type == action.Type && sameParams(existing.Params, action.Params) {
				exists = true
				break
			}
		}
		if !exists {
			merged = append(merged, action)
		}
	}
	return merged
}

func multipleSongRecommendationIntent(text string) bool {
	hasRecommend := strings.Contains(text, "推荐") || strings.Contains(text, "来点") || strings.Contains(text, "recommend")
	hasSongs := strings.Contains(text, "歌") || strings.Contains(text, "song") || strings.Contains(text, "music")
	hasSeveral := strings.Contains(text, "几首") || strings.Contains(text, "几支") || strings.Contains(text, "一些") || strings.Contains(text, "several") || strings.Contains(text, "some")
	return hasRecommend && (hasSongs || hasSeveral) && hasSeveral
}

func hasRequestedSongAction(actions []contracts.ChatAction) bool {
	for _, action := range actions {
		if action.Type == "recommend_song" && strings.TrimSpace(action.Params["query"]) != "" {
			return true
		}
	}
	return false
}

func isPlaceholderTrack(title string, artist string) bool {
	return strings.EqualFold(strings.TrimSpace(title), "Soft Static") && strings.EqualFold(strings.TrimSpace(artist), "Local Adapter")
}

func selectSlotRecommendations(candidates []contracts.StaticTrack, slot string, count int) []contracts.StaticTrack {
	if count <= 0 || len(candidates) == 0 {
		return nil
	}
	pool := slotCandidates(candidates, slot)
	if len(pool) == 0 {
		pool = candidates
	}
	if len(pool) == 0 {
		return nil
	}
	start := slotSeed(slot, len(pool))
	tracks := make([]contracts.StaticTrack, 0, count)
	for idx := 0; len(tracks) < count; idx++ {
		tracks = append(tracks, pool[(start+idx)%len(pool)])
	}
	return tracks
}

func slotCandidates(candidates []contracts.StaticTrack, slot string) []contracts.StaticTrack {
	preferred := make([]contracts.StaticTrack, 0, len(candidates))
	fallback := make([]contracts.StaticTrack, 0, len(candidates))
	for _, track := range candidates {
		if isPlaceholderTrack(track.Title, track.Artist) {
			continue
		}
		if trackMatchesSlot(track, slot) {
			preferred = append(preferred, track)
		} else {
			fallback = append(fallback, track)
		}
	}
	if len(preferred) > 0 {
		return preferred
	}
	return fallback
}

func trackMatchesSlot(track contracts.StaticTrack, slot string) bool {
	text := strings.ToLower(strings.TrimSpace(track.Title + " " + track.Artist))
	switch slot {
	case "morning":
		return containsAny(text, "focus", "weightless", "experience", "daylight", "river flows in you", "kiss the rain", "yiruma", "ludovico", "marconi", "sunset lover")
	case "afternoon":
		return containsAny(text, "世界赠予我的", "一程山路", "我不难过", "淘汰", "遇见", "用背脊唱情歌", "anchor", "方大同", "孙燕姿", "林家谦", "novo amor", "陈奕迅")
	case "night":
		return containsAny(text, "late night", "sleep", "night", "space song", "aruarian dance", "after dark", "apocalypse", "mr.kitty", "beach house", "nujabes", "joe hisaishi", "max richter")
	default:
		return false
	}
}

func slotSeed(slot string, length int) int {
	if length <= 1 {
		return 0
	}
	hasher := fnv.New32a()
	_, _ = hasher.Write([]byte(slot))
	return int(hasher.Sum32() % uint32(length))
}

func requestedSong(message string) (query string, title string, artist string, ok bool) {
	value := strings.TrimSpace(message)
	if before, rest, found := strings.Cut(value, "《"); found {
		if song, _, closed := strings.Cut(rest, "》"); closed {
			artist = cleanupArtistPrefix(before)
			title = strings.TrimSpace(song)
			if title != "" {
				return strings.TrimSpace(strings.Join(nonEmptyPlanner(artist, title), " ")), title, artist, true
			}
		}
	}
	prefixes := []string{"我想听", "想听", "我要听", "要听", "播放", "转到", "切到", "放一下", "放首", "放"}
	for _, prefix := range prefixes {
		if !strings.HasPrefix(value, prefix) {
			continue
		}
		rest := strings.TrimSpace(strings.TrimPrefix(value, prefix))
		rest = strings.Trim(rest, "。.!！?？ ")
		if rest == "" || strings.Contains(rest, "一首") || isModeLabel(rest) {
			continue
		}
		if before, after, found := strings.Cut(rest, "的"); found && strings.TrimSpace(before) != "" && strings.TrimSpace(after) != "" {
			artist = strings.TrimSpace(before)
			title = strings.TrimSpace(after)
			return strings.TrimSpace(artist + " " + title), title, artist, true
		}
		return rest, rest, "", true
	}
	return "", "", "", false
}

func isModeLabel(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "音乐", "music", "广播", "播客", "broadcast", "brain":
		return true
	default:
		return false
	}
}

func cleanupArtistPrefix(value string) string {
	value = strings.TrimSpace(value)
	prefixes := []string{"好，", "好,", "转回", "转到", "切到", "播放", "我想听", "想听", "我要听", "要听", "放一下", "放首", "放", "听"}
	for _, prefix := range prefixes {
		value = strings.TrimSpace(strings.TrimPrefix(value, prefix))
	}
	return strings.Trim(value, "，,；;：: ")
}

func nonEmptyPlanner(values ...string) []string {
	result := []string{}
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			result = append(result, strings.TrimSpace(value))
		}
	}
	return result
}

func actionAwareReply(message string, memory contracts.MemoryContext, actions []contracts.ChatAction) string {
	if len(actions) == 0 {
		return fallbackChatReply(message, memory)
	}
	if multipleRequestedSongActions(actions) {
		return "给你收一组三首歌，先从这里挑一首开始。"
	}
	parts := []string{}
	for _, action := range actions {
		switch action.Type {
		case "player_pause":
			parts = append(parts, "我先帮你暂停。")
		case "player_play":
			parts = append(parts, "好，我继续播放。")
		case "player_replay":
			parts = append(parts, "好，这段重新来一遍。")
		case "switch_mode":
			parts = append(parts, "我把界面切过去。")
		case "recommend_song":
			parts = append(parts, "我给你换一个更合适的推荐。")
		case "remember_preference":
			parts = append(parts, "我记下来了。")
		case "weather_today":
			parts = append(parts, "我把今天的天气放进来。")
		case "weather_tomorrow":
			parts = append(parts, "我把明天的天气放进来。")
		}
	}
	if len(parts) == 0 {
		return fallbackChatReply(message, memory)
	}
	return strings.Join(parts, "")
}

func multipleRequestedSongActions(actions []contracts.ChatAction) bool {
	count := 0
	for _, action := range actions {
		if action.Type == "recommend_song" && strings.TrimSpace(action.Params["query"]) != "" {
			count++
		}
	}
	return count > 1
}

func fallbackChatReply(message string, memory contracts.MemoryContext) string {
	message = strings.TrimSpace(message)
	latestUser := latestUserMemory(memory.Today)
	preference := firstNonEmpty(memory.Preferences...)
	if message == "" {
		if latestUser != "" {
			return "我还记着你刚才说的：" + latestUser + "。下一段我会放轻一点，让它更容易进入。"
		}
		return "我在，先把频道放轻一点。下一首会贴近一点，不打扰你。"
	}
	if latestUser != "" {
		return "我记着你说的：" + latestUser + "。这一段我会收住一点，选轻、稳、容易跟上的声音。"
	}
	if preference != "" {
		return "这和你平时偏好的“" + preference + "”很接近。我会按这个方向把下一段调得更贴身一点。"
	}
	return "收到。我会按你刚才的感觉来调，保持轻一点，也更容易待在里面。"
}

func latestUserMemory(messages []contracts.ConversationMessage) string {
	for idx := len(messages) - 1; idx >= 0; idx-- {
		msg := messages[idx]
		if msg.Role == "user" && strings.TrimSpace(msg.Text) != "" {
			return strings.TrimSpace(msg.Text)
		}
	}
	return ""
}

func containsAny(value string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(value, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}

func isMusicTabReference(value string) bool {
	normalized := strings.Trim(value, " \t\n\r。.!！?？")
	if normalized == "音乐" {
		return true
	}
	return strings.Contains(normalized, "音乐") && containsAny(normalized, "tab", "标签", "页", "面板")
}

func recommendationMood(value string) string {
	switch {
	case containsAny(value, "专注", "focus"):
		return "focus"
	case containsAny(value, "晚上", "夜", "睡", "night"):
		return "night"
	case containsAny(value, "重置", "恢复", "reset"):
		return "reset"
	default:
		return "light"
	}
}

func sameParams(left map[string]string, right map[string]string) bool {
	if len(left) != len(right) {
		return false
	}
	for key, value := range left {
		if right[key] != value {
			return false
		}
	}
	return true
}

func firstSentence(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "quiet focus."
	}
	for _, sep := range []string{".", "\n"} {
		if idx := strings.Index(value, sep); idx >= 0 {
			return strings.TrimSpace(value[:idx]) + "."
		}
	}
	return value + "."
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
