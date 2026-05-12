package musicagent

import (
	"testing"

	"claudio-fm/server/internal/contracts"
)

func TestInterpretRecognizesNamedSongAndChoiceFollowUp(t *testing.T) {
	tests := []struct {
		name    string
		message string
		session contracts.MusicSessionState
		want    string
	}{
		{
			name:    "named song",
			message: "放周杰伦的《晴天》",
			want:    "play_named_song",
		},
		{
			name:    "candidate follow-up",
			message: "第二个",
			session: contracts.MusicSessionState{OpenDecision: &contracts.PendingDecision{Kind: "track_choice"}},
			want:    "choose_candidate",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Interpret(tt.message, tt.session)
			if got.Intent != tt.want {
				t.Fatalf("Intent = %q, want %q", got.Intent, tt.want)
			}
		})
	}
}
