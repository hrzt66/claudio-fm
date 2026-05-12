package musicagent

import (
	"strings"

	"claudio-fm/server/internal/contracts"
)

func BuildDecision(interp Interpretation, session contracts.MusicSessionState) Decision {
	switch interp.Intent {
	case "play_named_song":
		return Decision{
			Intent:           interp.Intent,
			BehaviorMode:     interp.BehaviorMode,
			Mission:          "fulfill requested song",
			Constraints:      appendConstraints(nil, session.ActiveConstraints...),
			ToolPlan:         []ToolStep{StepSearchTracks, StepResolvePlayURL, StepInsertTrack},
			NeedsChoice:      interp.NeedsChoice,
			FallbackStrategy: "offer_nearest_match",
		}
	case "choose_candidate":
		return Decision{
			Intent:           interp.Intent,
			BehaviorMode:     interp.BehaviorMode,
			Mission:          firstNonEmpty(session.CurrentMission, "resolve candidate choice"),
			Constraints:      appendConstraints(nil, session.ActiveConstraints...),
			ToolPlan:         []ToolStep{StepClearOpenDecision, StepResolvePlayURL, StepInsertTrack},
			FallbackStrategy: "keep_current_track",
		}
	case "refine_current_music":
		return Decision{
			Intent:           interp.Intent,
			BehaviorMode:     interp.BehaviorMode,
			Mission:          firstNonEmpty(session.CurrentMission, "refine current listening direction"),
			Constraints:      appendConstraints(session.ActiveConstraints, interp.ConstraintDelta...),
			ToolPlan:         []ToolStep{StepUpdateConstraints, StepRefreshQueue},
			FallbackStrategy: "keep_current_track",
		}
	case "continue_current_flow":
		return Decision{
			Intent:           interp.Intent,
			BehaviorMode:     interp.BehaviorMode,
			Mission:          firstNonEmpty(session.CurrentMission, "continue current queue"),
			Constraints:      appendConstraints(nil, session.ActiveConstraints...),
			ToolPlan:         []ToolStep{StepReadCurrentQueue, StepRefreshQueue},
			FallbackStrategy: "fallback_local_queue",
		}
	default:
		return Decision{
			Intent:       interp.Intent,
			BehaviorMode: interp.BehaviorMode,
			Mission:      firstNonEmpty(session.CurrentMission),
			Constraints:  appendConstraints(nil, session.ActiveConstraints...),
			NeedsChoice:  interp.NeedsChoice,
		}
	}
}

func appendConstraints(base []contracts.MusicConstraint, extras ...contracts.MusicConstraint) []contracts.MusicConstraint {
	combined := make([]contracts.MusicConstraint, 0, len(base)+len(extras))
	for _, constraint := range base {
		if strings.TrimSpace(constraint.Type) == "" && strings.TrimSpace(constraint.Value) == "" {
			continue
		}
		combined = append(combined, constraint)
	}
	for _, constraint := range extras {
		if strings.TrimSpace(constraint.Type) == "" && strings.TrimSpace(constraint.Value) == "" {
			continue
		}
		combined = append(combined, constraint)
	}
	return combined
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
