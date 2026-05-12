package musicagent

import (
	"testing"

	"claudio-fm/server/internal/contracts"
)

func TestBuildDecisionCreatesToolPlansForCoreBehaviors(t *testing.T) {
	t.Run("named song", func(t *testing.T) {
		got := BuildDecision(Interpretation{
			Intent:         "play_named_song",
			BehaviorMode:   "named_song_fulfillment",
			RequiresSearch: true,
		}, contracts.MusicSessionState{})

		if got.Mission != "fulfill requested song" {
			t.Fatalf("Mission = %q", got.Mission)
		}
		want := []ToolStep{StepSearchTracks, StepResolvePlayURL, StepInsertTrack}
		assertToolPlan(t, got.ToolPlan, want)
		if got.FallbackStrategy != "offer_nearest_match" {
			t.Fatalf("FallbackStrategy = %q", got.FallbackStrategy)
		}
	})

	t.Run("refine current music", func(t *testing.T) {
		session := contracts.MusicSessionState{
			CurrentMission: "keep a soft night queue",
			ActiveConstraints: []contracts.MusicConstraint{{
				Type:  "exclude_language",
				Value: "zh",
			}},
		}
		interp := Interpretation{
			Intent:       "refine_current_music",
			BehaviorMode: "corrective_feedback",
			ConstraintDelta: []contracts.MusicConstraint{{
				Type:  "intensity",
				Value: "softer",
			}},
		}

		got := BuildDecision(interp, session)

		if got.Mission != session.CurrentMission {
			t.Fatalf("Mission = %q", got.Mission)
		}
		want := []ToolStep{StepUpdateConstraints, StepRefreshQueue}
		assertToolPlan(t, got.ToolPlan, want)
		if len(got.Constraints) != 2 {
			t.Fatalf("Constraints = %#v", got.Constraints)
		}
	})
}

func assertToolPlan(t *testing.T, got []ToolStep, want []ToolStep) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("ToolPlan length = %d, want %d (%#v)", len(got), len(want), got)
	}
	for idx := range want {
		if got[idx] != want[idx] {
			t.Fatalf("ToolPlan[%d] = %q, want %q", idx, got[idx], want[idx])
		}
	}
}
