package musicagent

import (
	"testing"

	"claudio-fm/server/internal/contracts"
)

func TestNarrateUsesConfirmedOutcome(t *testing.T) {
	t.Run("named song fulfillment", func(t *testing.T) {
		got := Narrate(Decision{BehaviorMode: "named_song_fulfillment"}, Outcome{
			SelectedTrack: contracts.StaticTrack{
				Title:  "晴天",
				Artist: "周杰伦",
			},
		})

		want := "找到 晴天 - 周杰伦，现在接上。"
		if got != want {
			t.Fatalf("Narrate() = %q, want %q", got, want)
		}
	})

	t.Run("candidate negotiation", func(t *testing.T) {
		got := Narrate(Decision{BehaviorMode: "candidate_negotiation"}, Outcome{
			Options: []contracts.StaticTrack{{Title: "晴天", Artist: "周杰伦"}},
		})

		want := "我找到了几个版本，你挑一个开始。"
		if got != want {
			t.Fatalf("Narrate() = %q, want %q", got, want)
		}
	})
}
