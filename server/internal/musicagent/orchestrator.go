package musicagent

import (
	"context"
	"strings"
	"time"

	"claudio-fm/server/internal/contracts"
)

type Request struct {
	Profile contracts.Profile
	Message string
	Memory  contracts.MemoryContext
	Session contracts.MusicSessionState
	Now     time.Time
}

type Result struct {
	Decision     Decision
	Response     contracts.ChatResponse
	SessionState contracts.MusicSessionState
}

type Orchestrator struct{}

func NewOrchestrator() Orchestrator {
	return Orchestrator{}
}

func (o Orchestrator) Run(_ context.Context, req Request) (Result, error) {
	interp := Interpret(req.Message, req.Session)
	decision := BuildDecision(interp, req.Session)
	session := advanceSession(req.Session, decision, interp, req.Now)

	response := contracts.ChatResponse{
		Reply:        projectReply(req.Message, decision, interp, session),
		Actions:      projectActions(interp, decision),
		BehaviorMode: decision.BehaviorMode,
		SessionState: session,
	}

	return Result{
		Decision:     decision,
		Response:     response,
		SessionState: session,
	}, nil
}

func projectReply(message string, decision Decision, interp Interpretation, session contracts.MusicSessionState) string {
	switch decision.BehaviorMode {
	case "named_song_fulfillment":
		return "好，我把这首接上。"
	case "corrective_feedback":
		return Narrate(decision, Outcome{})
	case "continuation":
		return Narrate(decision, Outcome{})
	case "candidate_negotiation":
		return "我先按你选的这个来接。"
	default:
		if strings.TrimSpace(message) == "" {
			return "收到，我来接这段。"
		}
		if session.CurrentMission != "" {
			return "我记着这条线，继续按这个方向来。"
		}
		if interp.Intent == "ordinary_chat" {
			return "收到，我来接这段。"
		}
		return "收到，我来接这段。"
	}
}

func projectActions(interp Interpretation, decision Decision) []contracts.ChatAction {
	switch decision.BehaviorMode {
	case "named_song_fulfillment":
		params := map[string]string{
			"query": interp.Query,
		}
		if interp.RequestedTitle != "" {
			params["title"] = interp.RequestedTitle
		}
		if interp.RequestedArtist != "" {
			params["artist"] = interp.RequestedArtist
		}
		return []contracts.ChatAction{
			{Type: "switch_mode", Params: map[string]string{"mode": "music"}},
			{Type: "recommend_song", Params: params},
		}
	case "corrective_feedback":
		return []contracts.ChatAction{
			{Type: "switch_mode", Params: map[string]string{"mode": "music"}},
			{Type: "recommend_song", Params: map[string]string{"mood": projectedMood(decision)}},
		}
	case "continuation":
		return []contracts.ChatAction{
			{Type: "switch_mode", Params: map[string]string{"mode": "music"}},
			{Type: "recommend_song", Params: map[string]string{"mood": projectedMood(decision)}},
		}
	default:
		return nil
	}
}

func projectedMood(decision Decision) string {
	for _, constraint := range decision.Constraints {
		if constraint.Type == "energy" && constraint.Value == "clearer" {
			return "focus"
		}
		if constraint.Type == "intensity" && constraint.Value == "softer" {
			return "light"
		}
	}
	if decision.BehaviorMode == "continuation" {
		return "light"
	}
	return "light"
}

func advanceSession(session contracts.MusicSessionState, decision Decision, interp Interpretation, now time.Time) contracts.MusicSessionState {
	next := session
	next.LastBehaviorMode = decision.BehaviorMode
	next.LastAgentTurnAt = now.UTC().Format(time.RFC3339)
	next.UpdatedAt = next.LastAgentTurnAt

	switch decision.BehaviorMode {
	case "named_song_fulfillment":
		next.CurrentMission = "fulfill requested song"
		next.InteractionMode = "music"
		next.OpenDecision = nil
		next.CurrentTrack = contracts.StaticTrack{
			Title:  interp.RequestedTitle,
			Artist: interp.RequestedArtist,
		}
	case "corrective_feedback":
		next.CurrentMission = firstNonEmpty(session.CurrentMission, "refine current listening direction")
		next.InteractionMode = "radio"
		next.ActiveConstraints = appendConstraints(session.ActiveConstraints, interp.ConstraintDelta...)
	case "continuation":
		next.CurrentMission = firstNonEmpty(session.CurrentMission, "continue current queue")
		next.InteractionMode = "radio"
	case "candidate_negotiation":
		next.OpenDecision = nil
	}

	return next
}
