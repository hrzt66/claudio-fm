package musicagent

func Narrate(decision Decision, outcome Outcome) string {
	switch decision.BehaviorMode {
	case "named_song_fulfillment":
		if outcome.SelectedTrack.Title != "" {
			return "找到 " + outcome.SelectedTrack.Title + " - " + firstNonEmpty(outcome.SelectedTrack.Artist, "Unknown artist") + "，现在接上。"
		}
		return "这首我没接到可播放版本，我给你留在当前这首上。"
	case "candidate_negotiation":
		return "我找到了几个版本，你挑一个开始。"
	case "corrective_feedback":
		return "收到，我把刺耳的边缘收掉一点，顺着现在这条线往下调。"
	case "continuation":
		return "好，我顺着这股气质往下接，不打断你。"
	default:
		return "收到，我来接这段。"
	}
}
