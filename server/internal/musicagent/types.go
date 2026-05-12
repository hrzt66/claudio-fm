package musicagent

import "claudio-fm/server/internal/contracts"

type Interpretation struct {
	Intent          string
	BehaviorMode    string
	RequiresSearch  bool
	NeedsChoice     bool
	Query           string
	RequestedTitle  string
	RequestedArtist string
	ConstraintDelta []contracts.MusicConstraint
}

type ToolStep string

const (
	StepReadSession           ToolStep = "read_session_state"
	StepReadCurrentQueue      ToolStep = "read_current_queue"
	StepSearchTracks          ToolStep = "search_tracks"
	StepResolvePlayURL        ToolStep = "resolve_play_url"
	StepInsertTrack           ToolStep = "insert_track"
	StepRefreshQueue          ToolStep = "refresh_queue"
	StepUpdateConstraints     ToolStep = "update_constraints"
	StepOpenCandidateDecision ToolStep = "open_candidate_decision"
	StepClearOpenDecision     ToolStep = "clear_open_decision"
)

type Decision struct {
	Intent           string
	BehaviorMode     string
	Mission          string
	Constraints      []contracts.MusicConstraint
	ToolPlan         []ToolStep
	NeedsChoice      bool
	FallbackStrategy string
}

type Outcome struct {
	SelectedTrack contracts.StaticTrack
	Options       []contracts.StaticTrack
}
