package musicagent

import (
	"strings"

	"claudio-fm/server/internal/contracts"
)

func Interpret(message string, session contracts.MusicSessionState) Interpretation {
	text := strings.TrimSpace(message)
	normalized := strings.ToLower(text)

	if session.OpenDecision != nil && (containsChoiceIndex(normalized) || normalized == "这个" || normalized == "this one") {
		return Interpretation{
			Intent:       "choose_candidate",
			BehaviorMode: "candidate_negotiation",
		}
	}

	if query, title, artist, ok := requestedSong(text); ok {
		return Interpretation{
			Intent:          "play_named_song",
			BehaviorMode:    "named_song_fulfillment",
			RequiresSearch:  true,
			Query:           query,
			RequestedTitle:  title,
			RequestedArtist: artist,
		}
	}

	if containsAny(normalized, "太吵", "太飘", "不要中文", "更清醒") {
		return Interpretation{
			Intent:          "refine_current_music",
			BehaviorMode:    "corrective_feedback",
			ConstraintDelta: extractConstraintDelta(normalized),
		}
	}

	if containsAny(normalized, "继续", "顺着放", "再来一首") {
		return Interpretation{
			Intent:       "continue_current_flow",
			BehaviorMode: "continuation",
		}
	}

	return Interpretation{
		Intent:       "ordinary_chat",
		BehaviorMode: "chat_only",
	}
}

func containsChoiceIndex(text string) bool {
	return containsAny(text, "第一个", "第二个", "第三个", "第1个", "第2个", "第3个", "1", "2", "3")
}

func extractConstraintDelta(text string) []contracts.MusicConstraint {
	constraints := []contracts.MusicConstraint{}
	if containsAny(text, "太吵") {
		constraints = append(constraints, contracts.MusicConstraint{Type: "intensity", Value: "softer", Source: "user_feedback"})
	}
	if containsAny(text, "太飘") {
		constraints = append(constraints, contracts.MusicConstraint{Type: "grounding", Value: "more_concrete", Source: "user_feedback"})
	}
	if containsAny(text, "不要中文") {
		constraints = append(constraints, contracts.MusicConstraint{Type: "exclude_language", Value: "zh", Source: "user_feedback"})
	}
	if containsAny(text, "更清醒") {
		constraints = append(constraints, contracts.MusicConstraint{Type: "energy", Value: "clearer", Source: "user_feedback"})
	}
	return constraints
}

func requestedSong(message string) (query string, title string, artist string, ok bool) {
	value := strings.TrimSpace(message)
	if before, rest, found := strings.Cut(value, "《"); found {
		if song, _, closed := strings.Cut(rest, "》"); closed {
			artist = cleanupArtistPrefix(before)
			title = strings.TrimSpace(song)
			if title != "" {
				return strings.TrimSpace(strings.Join(nonEmptyValues(artist, title), " ")), title, artist, true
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

func containsAny(value string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(value, strings.ToLower(needle)) {
			return true
		}
	}
	return false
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

func nonEmptyValues(values ...string) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			result = append(result, strings.TrimSpace(value))
		}
	}
	return result
}
