package contracts

type Host struct {
	Name     string `json:"name"`
	Initials string `json:"initials"`
}

type StaticTrack struct {
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	SongMid    string `json:"songmid,omitempty"`
	MediaMid   string `json:"mediaMid,omitempty"`
	PreviewURL string `json:"previewUrl"`
	SourceURL  string `json:"sourceUrl"`
}

type Music struct {
	Source string      `json:"source"`
	Static StaticTrack `json:"static"`
}

type MusicQueue struct {
	Slot         string        `json:"slot"`
	GeneratedAt  string        `json:"generatedAt"`
	UpdatedAt    string        `json:"updatedAt"`
	CurrentIndex int           `json:"currentIndex"`
	Tracks       []StaticTrack `json:"tracks"`
	Reason       string        `json:"reason,omitempty"`
}

type MusicQueueResponse struct {
	Queue        MusicQueue  `json:"queue"`
	CurrentTrack StaticTrack `json:"currentTrack"`
}

type MusicQueueRequest struct {
	Queue MusicQueue `json:"queue"`
}

type MusicQueueTrackRequest struct {
	Track StaticTrack `json:"track"`
}

type MusicConstraint struct {
	Type      string `json:"type"`
	Value     string `json:"value"`
	Source    string `json:"source,omitempty"`
	ExpiresAt string `json:"expiresAt,omitempty"`
}

type PendingDecision struct {
	Kind      string        `json:"kind"`
	Prompt    string        `json:"prompt"`
	Options   []StaticTrack `json:"options,omitempty"`
	CreatedAt string        `json:"createdAt,omitempty"`
}

type TrackFeedback struct {
	Track   StaticTrack `json:"track"`
	Verdict string      `json:"verdict"`
	Reason  string      `json:"reason,omitempty"`
	At      string      `json:"at,omitempty"`
}

type MusicSessionState struct {
	CurrentMission    string            `json:"currentMission"`
	ActiveConstraints []MusicConstraint `json:"activeConstraints,omitempty"`
	InteractionMode   string            `json:"interactionMode,omitempty"`
	CurrentQueueID    string            `json:"currentQueueId,omitempty"`
	CurrentQueueSlot  string            `json:"currentQueueSlot,omitempty"`
	CurrentTrack      StaticTrack       `json:"currentTrack"`
	RecentAccepted    []TrackFeedback   `json:"recentAccepted,omitempty"`
	RecentRejected    []TrackFeedback   `json:"recentRejected,omitempty"`
	OpenDecision      *PendingDecision  `json:"openDecision,omitempty"`
	LastBehaviorMode  string            `json:"lastBehaviorMode,omitempty"`
	LastAgentTurnAt   string            `json:"lastAgentTurnAt,omitempty"`
	UpdatedAt         string            `json:"updatedAt,omitempty"`
}

type Turn struct {
	Who   string  `json:"who"`
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Text  string  `json:"text"`
}

type PlanItem struct {
	Time   string `json:"time"`
	Title  string `json:"title"`
	Reason string `json:"reason"`
}

type Episode struct {
	Station   string     `json:"station"`
	Frequency string     `json:"frequency"`
	Title     string     `json:"title"`
	Tagline   string     `json:"tagline"`
	Host      Host       `json:"host"`
	Music     Music      `json:"music"`
	Duration  float64    `json:"duration"`
	Turns     []Turn     `json:"turns"`
	Plan      []PlanItem `json:"plan,omitempty"`
}

type Playlist struct {
	Name   string        `json:"name"`
	Source string        `json:"source"`
	Tracks []StaticTrack `json:"tracks"`
}

type Profile struct {
	Summary   string     `json:"summary"`
	Routines  string     `json:"routines"`
	MoodRules string     `json:"moodRules"`
	Playlists []Playlist `json:"playlists"`
}

type DailyPlan struct {
	Date  string     `json:"date"`
	Items []PlanItem `json:"items"`
}

type ChatRequest struct {
	Message         string `json:"message"`
	DisplayLanguage string `json:"displayLanguage,omitempty"`
}

type ChatResponse struct {
	Reply        string            `json:"reply"`
	Episode      Episode           `json:"episode"`
	Actions      []ChatAction      `json:"actions,omitempty"`
	BehaviorMode string            `json:"behaviorMode,omitempty"`
	SessionState MusicSessionState `json:"sessionState,omitempty"`
}

type ChatAction struct {
	Type   string            `json:"type"`
	Params map[string]string `json:"params,omitempty"`
}

type ConversationMessage struct {
	ID   string            `json:"id"`
	Date string            `json:"date"`
	Time string            `json:"time"`
	Role string            `json:"role"`
	Kind string            `json:"kind"`
	Text string            `json:"text"`
	Meta map[string]string `json:"meta,omitempty"`
}

type ConversationDay struct {
	Date      string                `json:"date"`
	Messages  []ConversationMessage `json:"messages"`
	Summaries []string              `json:"summaries,omitempty"`
	Slots     map[string]string     `json:"slots,omitempty"`
	UpdatedAt string                `json:"updatedAt"`
}

type MemoryContext struct {
	Today           []ConversationMessage `json:"today"`
	Recent          []DaySummary          `json:"recent"`
	Preferences     []string              `json:"preferences"`
	DisplayLanguage string                `json:"displayLanguage,omitempty"`
}

type DaySummary struct {
	Date    string   `json:"date"`
	Summary string   `json:"summary"`
	Signals []string `json:"signals,omitempty"`
}

type WeatherCurrent struct {
	Text  string  `json:"text"`
	TempC float64 `json:"tempC"`
	Wind  string  `json:"wind"`
}

type WeatherForecast struct {
	TextDay  string  `json:"textDay"`
	TempMaxC float64 `json:"tempMaxC"`
	TempMinC float64 `json:"tempMinC"`
	WindDay  string  `json:"windDay"`
}

type Health struct {
	Service string            `json:"service"`
	Status  string            `json:"status"`
	Checks  map[string]string `json:"checks,omitempty"`
}
