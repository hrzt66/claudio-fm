package planner

import (
	"context"
	"strings"
	"testing"
	"time"

	"claudio-fm/server/internal/brain"
	"claudio-fm/server/internal/contracts"
	"claudio-fm/server/internal/music"
	"claudio-fm/server/internal/musicagent"
)

func TestBuildEpisodeUsesProfileAndPlaylist(t *testing.T) {
	profile := contracts.Profile{
		Summary: "Quiet electronic, folk texture.",
		Playlists: []contracts.Playlist{{
			Name: "Focus",
			Tracks: []contracts.StaticTrack{{
				Title:  "Soft Static",
				Artist: "Local Adapter",
			}},
		}, {
			Name: "喜欢",
			Tracks: []contracts.StaticTrack{{
				Title:  "世界赠予我的",
				Artist: "王菲",
			}},
		}},
	}

	episode := BuildEpisode(profile, time.Date(2026, 5, 7, 9, 0, 0, 0, time.UTC))
	if episode.Title != "Morning Signal" {
		t.Fatalf("Title = %q", episode.Title)
	}
	if episode.Music.Static.Title != "世界赠予我的" {
		t.Fatalf("Track title = %q", episode.Music.Static.Title)
	}
	if len(episode.Turns) < 3 {
		t.Fatalf("Turns length = %d", len(episode.Turns))
	}
}

func TestServiceResolvesProfileTrackThroughMusicWithoutBrain(t *testing.T) {
	profile := contracts.Profile{
		Summary: "Quiet electronic, folk texture.",
		Playlists: []contracts.Playlist{{
			Name: "喜欢",
			Tracks: []contracts.StaticTrack{{
				Title:  "世界赠予我的",
				Artist: "王菲",
			}},
		}},
	}
	service := NewServiceWithOptions(ServiceOptions{
		Music: fakeMusic{
			tracks: []music.Track{{
				Title:     "世界赠予我的",
				Artist:    "王菲",
				SongMid:   "003GReDQ3DSJcJ",
				MediaMid:  "0020p9qd3grcYs",
				SourceURL: "https://y.qq.com/n/ryqq/songDetail/003GReDQ3DSJcJ",
				Duration:  244,
			}},
			playURL: "https://ws.stream.qqmusic.qq.com/C4000020p9qd3grcYs.m4a?guid=10000&vkey=test",
			turns:   []contracts.Turn{{Start: 1, End: 5, Text: "世界赠予我的"}},
		},
	})

	episode := service.BuildEpisode(context.Background(), profile, time.Date(2026, 5, 7, 9, 0, 0, 0, time.UTC))

	if episode.Music.Source != "qqMusic" {
		t.Fatalf("Music source = %q", episode.Music.Source)
	}
	if episode.Music.Static.PreviewURL == "" {
		t.Fatal("expected QQ preview URL")
	}
	if episode.Music.Static.Title != "世界赠予我的" {
		t.Fatalf("Track title = %q", episode.Music.Static.Title)
	}
}

func TestBuildDailyPlanReturnsThreeSlots(t *testing.T) {
	plan := BuildDailyPlan(time.Date(2026, 5, 7, 9, 0, 0, 0, time.UTC))
	if plan.Date != "2026-05-07" {
		t.Fatalf("Date = %q", plan.Date)
	}
	if len(plan.Items) != 3 {
		t.Fatalf("Items length = %d", len(plan.Items))
	}
}

func TestMusicSlotForTime(t *testing.T) {
	tests := []struct {
		name string
		hour int
		want string
	}{
		{name: "midnight default", hour: 0, want: "default"},
		{name: "early default", hour: 5, want: "default"},
		{name: "default", hour: 6, want: "default"},
		{name: "morning", hour: 7, want: "morning"},
		{name: "late morning", hour: 11, want: "morning"},
		{name: "noon afternoon", hour: 12, want: "afternoon"},
		{name: "late afternoon", hour: 17, want: "afternoon"},
		{name: "evening night", hour: 18, want: "night"},
		{name: "night", hour: 20, want: "night"},
		{name: "late night", hour: 23, want: "night"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MusicSlotForTime(time.Date(2026, 5, 8, tt.hour, 0, 0, 0, time.UTC))
			if got != tt.want {
				t.Fatalf("MusicSlotForTime(%d:00) = %q, want %q", tt.hour, got, tt.want)
			}
		})
	}
}

func TestServiceBuildMusicQueueSanitizesBrainTracksAndFillsFromCandidates(t *testing.T) {
	profile := contracts.Profile{Playlists: []contracts.Playlist{{
		Name: "喜欢",
		Tracks: []contracts.StaticTrack{{
			Title:     "世界赠予我的",
			Artist:    "王菲",
			SourceURL: "local://faye",
		}, {
			Title:  "我不难过",
			Artist: "孙燕姿",
		}},
	}}}
	service := NewServiceWithOptions(ServiceOptions{
		Brain: fakeBrain{
			queue: contracts.MusicQueue{
				Slot: "ignored",
				Tracks: []contracts.StaticTrack{{
					Title:  " unknown ",
					Artist: " nobody ",
				}, {
					Title:  " 我不难过 ",
					Artist: " 孙燕姿 ",
				}, {
					Title:  "世界赠予我的",
					Artist: "王菲",
				}, {
					Title:  "我不难过",
					Artist: "孙燕姿",
				}},
				Reason: "brain order",
			},
		},
	})

	queue := service.BuildMusicQueue(context.Background(), profile, contracts.MemoryContext{}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC), 3)

	if queue.Slot != "afternoon" {
		t.Fatalf("Slot = %q", queue.Slot)
	}
	if queue.CurrentIndex != 0 {
		t.Fatalf("CurrentIndex = %d", queue.CurrentIndex)
	}
	if queue.Reason != "brain order" {
		t.Fatalf("Reason = %q", queue.Reason)
	}
	got := trackTitles(queue.Tracks)
	want := []string{"我不难过", "世界赠予我的", "世界赠予我的"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("Tracks = %#v, want titles %#v", queue.Tracks, want)
	}
	if queue.Tracks[1].SourceURL != "local://faye" {
		t.Fatalf("expected sanitized track to use candidate metadata, got %#v", queue.Tracks[1])
	}
}

func TestServiceBuildMusicQueueFallsBackDeterministicallyWhenBrainFails(t *testing.T) {
	profile := contracts.Profile{Playlists: []contracts.Playlist{{
		Name: "喜欢",
		Tracks: []contracts.StaticTrack{{
			Title:  "世界赠予我的",
			Artist: "王菲",
		}, {
			Title:  "一程山路",
			Artist: "毛不易",
		}},
	}}}
	service := NewServiceWithOptions(ServiceOptions{
		Brain: fakeBrain{queueErr: context.DeadlineExceeded},
	})

	queue := service.BuildMusicQueue(context.Background(), profile, contracts.MemoryContext{}, time.Date(2026, 5, 8, 21, 0, 0, 0, time.UTC), 5)

	if queue.Slot != "night" {
		t.Fatalf("Slot = %q", queue.Slot)
	}
	if queue.CurrentIndex != 0 {
		t.Fatalf("CurrentIndex = %d", queue.CurrentIndex)
	}
	if !strings.Contains(strings.ToLower(queue.Reason), "fallback") {
		t.Fatalf("Reason = %q", queue.Reason)
	}
	if len(queue.Tracks) != 5 {
		t.Fatalf("Tracks = %#v", queue.Tracks)
	}
	allowed := map[string]bool{
		"世界赠予我的": true,
		"一程山路":   true,
	}
	for _, track := range queue.Tracks {
		if !allowed[track.Title] {
			t.Fatalf("unexpected fallback track: %#v", queue.Tracks)
		}
	}
}

func TestServiceBuildMusicQueueFallbackExcludesRemotePlaylists(t *testing.T) {
	profile := contracts.Profile{Playlists: []contracts.Playlist{{
		Name:   "Remote",
		Source: "qqMusic",
		Tracks: []contracts.StaticTrack{{
			Title:  "Remote Song",
			Artist: "Remote Artist",
		}},
	}, {
		Name:   "Local Explicit",
		Source: "LOCAL",
		Tracks: []contracts.StaticTrack{{
			Title:  "Local One",
			Artist: "Local Artist",
		}},
	}, {
		Name: "Local Blank",
		Tracks: []contracts.StaticTrack{{
			Title:  "Local Two",
			Artist: "Local Artist",
		}},
	}}}
	service := NewServiceWithOptions(ServiceOptions{
		Brain: fakeBrain{queueErr: context.DeadlineExceeded},
	})

	queue := service.BuildMusicQueue(context.Background(), profile, contracts.MemoryContext{}, time.Date(2026, 5, 8, 12, 0, 0, 0, time.UTC), 3)

	if len(queue.Tracks) != 3 {
		t.Fatalf("Tracks = %#v", queue.Tracks)
	}
	allowed := map[string]bool{"Local One": true, "Local Two": true}
	for _, track := range queue.Tracks {
		if !allowed[track.Title] {
			t.Fatalf("Tracks = %#v", queue.Tracks)
		}
	}
}

func TestServiceBuildMusicQueueDeduplicatesCandidatesBeforeRepeating(t *testing.T) {
	profile := contracts.Profile{Playlists: []contracts.Playlist{{
		Name: "Local",
		Tracks: []contracts.StaticTrack{{
			Title:      "Echo",
			Artist:     "First Artist",
			PreviewURL: "local://first",
		}, {
			Title:      " echo ",
			Artist:     " first artist ",
			PreviewURL: "local://duplicate",
		}, {
			Title:  "Second",
			Artist: "Artist",
		}},
	}}}
	service := NewServiceWithOptions(ServiceOptions{
		Brain: fakeBrain{queueErr: context.DeadlineExceeded},
	})

	queue := service.BuildMusicQueue(context.Background(), profile, contracts.MemoryContext{}, time.Date(2026, 5, 8, 12, 0, 0, 0, time.UTC), 4)

	if len(queue.Tracks) != 4 {
		t.Fatalf("Tracks = %#v", queue.Tracks)
	}
	allowed := map[string]bool{"Echo": true, "Second": true}
	for _, track := range queue.Tracks {
		if !allowed[track.Title] {
			t.Fatalf("Tracks = %#v", queue.Tracks)
		}
	}
	for _, track := range queue.Tracks {
		if track.Title == "Echo" && track.PreviewURL != "local://first" {
			t.Fatalf("expected first duplicate metadata to be preserved, got %#v", queue.Tracks)
		}
	}
}

func TestServiceBuildMusicQueueBrainFailureWithEmptyCandidatesReturnsEmptyQueue(t *testing.T) {
	profile := contracts.Profile{Playlists: []contracts.Playlist{{
		Name:   "Remote",
		Source: "remote",
		Tracks: []contracts.StaticTrack{{
			Title:  "Remote Song",
			Artist: "Remote Artist",
		}},
	}}}
	service := NewServiceWithOptions(ServiceOptions{
		Brain: fakeBrain{queueErr: context.DeadlineExceeded},
	})

	queue := service.BuildMusicQueue(context.Background(), profile, contracts.MemoryContext{}, time.Date(2026, 5, 8, 12, 0, 0, 0, time.UTC), 3)

	if len(queue.Tracks) != 0 {
		t.Fatalf("Tracks = %#v, want empty", queue.Tracks)
	}
	if queue.Slot != "afternoon" {
		t.Fatalf("Slot = %q", queue.Slot)
	}
	if queue.CurrentIndex != 0 {
		t.Fatalf("CurrentIndex = %d", queue.CurrentIndex)
	}
}

func TestBuildChatResponseUsesMemoryContextForHumanReply(t *testing.T) {
	profile := contracts.Profile{Summary: "Quiet electronic."}
	memory := contracts.MemoryContext{
		Today:       []contracts.ConversationMessage{{Role: "user", Kind: "chat", Text: "下午容易散。"}},
		Preferences: []string{"Focus means lyric-light songs."},
	}
	response := BuildChatResponseWithMemory(profile, "那现在听什么？", memory, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))
	if response.Reply == "" {
		t.Fatal("expected reply")
	}
	if !strings.Contains(response.Reply, "下午") {
		t.Fatalf("reply should refer to memory, got %q", response.Reply)
	}
}

func TestBuildChatResponseReturnsPlaybackActions(t *testing.T) {
	response := BuildChatResponseWithMemory(contracts.Profile{}, "暂停一下", contracts.MemoryContext{}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))

	if len(response.Actions) != 1 {
		t.Fatalf("Actions = %#v", response.Actions)
	}
	if response.Actions[0].Type != "player_pause" {
		t.Fatalf("Action = %#v", response.Actions[0])
	}
}

func TestBuildChatResponseReturnsModeAndRecommendationActions(t *testing.T) {
	response := BuildChatResponseWithMemory(contracts.Profile{}, "切到音乐，换一首轻一点的", contracts.MemoryContext{}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))

	if len(response.Actions) != 2 {
		t.Fatalf("Actions = %#v", response.Actions)
	}
	if response.Actions[0].Type != "switch_mode" || response.Actions[0].Params["mode"] != "music" {
		t.Fatalf("First action = %#v", response.Actions[0])
	}
	if response.Actions[1].Type != "recommend_song" || response.Actions[1].Params["mood"] != "light" {
		t.Fatalf("Second action = %#v", response.Actions[1])
	}
}

func TestBuildChatResponseRecognizesMusicTabLabel(t *testing.T) {
	for _, message := range []string{"音乐", "音乐这个 tab", "音乐页", "切到音乐"} {
		response := BuildChatResponseWithMemory(contracts.Profile{}, message, contracts.MemoryContext{}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))

		if len(response.Actions) != 1 {
			t.Fatalf("%q Actions = %#v", message, response.Actions)
		}
		if response.Actions[0].Type != "switch_mode" || response.Actions[0].Params["mode"] != "music" {
			t.Fatalf("%q Action = %#v", message, response.Actions[0])
		}
	}
}

func TestBuildChatResponseReturnsRequestedSongQuery(t *testing.T) {
	response := BuildChatResponseWithMemory(contracts.Profile{}, "我想听周杰伦的晴天", contracts.MemoryContext{}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))

	if len(response.Actions) != 1 {
		t.Fatalf("Actions = %#v", response.Actions)
	}
	if response.Actions[0].Type != "recommend_song" {
		t.Fatalf("Action = %#v", response.Actions[0])
	}
	if response.Actions[0].Params["query"] != "周杰伦 晴天" {
		t.Fatalf("Query = %#v", response.Actions[0].Params)
	}
}

func TestBuildChatResponseReturnsBracketedRequestedSongQuery(t *testing.T) {
	response := BuildChatResponseWithMemory(contracts.Profile{}, "转到陈奕迅《爱情转移》", contracts.MemoryContext{}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))

	if len(response.Actions) != 1 {
		t.Fatalf("Actions = %#v", response.Actions)
	}
	if response.Actions[0].Type != "recommend_song" {
		t.Fatalf("Action = %#v", response.Actions[0])
	}
	if response.Actions[0].Params["query"] != "陈奕迅 爱情转移" {
		t.Fatalf("Query = %#v", response.Actions[0].Params)
	}
}

func TestServiceUsesBrainChatPlannerWhenConfigured(t *testing.T) {
	profile := contracts.Profile{Summary: "Quiet electronic."}
	service := NewServiceWithOptions(ServiceOptions{
		Brain: fakeBrain{
			chat: contracts.ChatResponse{
				Reply: "好，我交给音乐页。",
				Actions: []contracts.ChatAction{{
					Type:   "switch_mode",
					Params: map[string]string{"mode": "music"},
				}},
			},
		},
	})

	response := service.BuildChatResponseWithMemory(context.Background(), profile, "切到音乐", contracts.MemoryContext{}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))

	if response.Reply != "好，我交给音乐页。" {
		t.Fatalf("Reply = %q", response.Reply)
	}
	if len(response.Actions) != 1 || response.Actions[0].Type != "switch_mode" {
		t.Fatalf("Actions = %#v", response.Actions)
	}
}

func TestServiceUsesMusicAgentWhenConfigured(t *testing.T) {
	profile := contracts.Profile{Summary: "Quiet electronic."}
	service := NewServiceWithOptions(ServiceOptions{
		MusicAgent: fakeMusicAgent{
			result: musicagent.Result{
				Response: contracts.ChatResponse{
					Reply: "我顺着这条线给你接一首更轻的。",
					Actions: []contracts.ChatAction{{
						Type:   "recommend_song",
						Params: map[string]string{"query": "王菲 世界赠予我的"},
					}},
					BehaviorMode: "continuation",
					SessionState: contracts.MusicSessionState{
						CurrentMission:   "continue current queue",
						LastBehaviorMode: "continuation",
					},
				},
			},
		},
	})

	response := service.BuildChatResponseWithSession(context.Background(), profile, "来首轻一点的", contracts.MemoryContext{}, contracts.MusicSessionState{}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))

	if response.Reply != "我顺着这条线给你接一首更轻的。" {
		t.Fatalf("Reply = %q", response.Reply)
	}
	if len(response.Actions) != 1 || response.Actions[0].Type != "recommend_song" {
		t.Fatalf("Actions = %#v", response.Actions)
	}
	if response.BehaviorMode != "continuation" {
		t.Fatalf("BehaviorMode = %q", response.BehaviorMode)
	}
	if response.SessionState.CurrentMission != "continue current queue" {
		t.Fatalf("SessionState = %#v", response.SessionState)
	}
}

func TestServiceUsesBrainQueueForMultiSongChatRecommendations(t *testing.T) {
	profile := contracts.Profile{Playlists: []contracts.Playlist{{
		Name: "喜欢",
		Tracks: []contracts.StaticTrack{{
			Title:  "世界赠予我的",
			Artist: "王菲",
		}, {
			Title:  "用背脊唱情歌",
			Artist: "林家谦",
		}, {
			Title:  "遇见",
			Artist: "孙燕姿",
		}, {
			Title:  "Sunset Lover",
			Artist: "Petit Biscuit",
		}},
	}}}
	service := NewServiceWithOptions(ServiceOptions{
		Brain: fakeBrain{
			chat: contracts.ChatResponse{
				Reply: "傍晚这段给你三首低光、有余温的。",
				Actions: []contracts.ChatAction{{
					Type:   "recommend_song",
					Params: map[string]string{"mood": "light"},
				}},
			},
			queue: contracts.MusicQueue{
				Tracks: []contracts.StaticTrack{{
					Title:  "用背脊唱情歌",
					Artist: "林家谦",
				}, {
					Title:  "Sunset Lover",
					Artist: "Petit Biscuit",
				}, {
					Title:  "遇见",
					Artist: "孙燕姿",
				}},
			},
		},
	})

	response := service.BuildChatResponseWithMemory(context.Background(), profile, "帮我推荐几首歌", contracts.MemoryContext{}, time.Date(2026, 5, 8, 18, 0, 0, 0, time.UTC))

	expected := []string{"林家谦 用背脊唱情歌", "Petit Biscuit Sunset Lover", "孙燕姿 遇见"}
	if len(response.Actions) != len(expected) {
		t.Fatalf("Actions = %#v", response.Actions)
	}
	for idx, query := range expected {
		if response.Actions[idx].Params["query"] != query {
			t.Fatalf("Actions = %#v", response.Actions)
		}
	}
}

func TestServiceBackfillsRuleActionsWhenBrainOmitsThem(t *testing.T) {
	service := NewServiceWithOptions(ServiceOptions{
		Brain: fakeBrain{
			chat: contracts.ChatResponse{Reply: "好，我切过去。"},
		},
	})

	response := service.BuildChatResponseWithMemory(context.Background(), contracts.Profile{}, "音乐", contracts.MemoryContext{}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))

	if response.Reply != "好，我切过去。" {
		t.Fatalf("Reply = %q", response.Reply)
	}
	if len(response.Actions) != 1 {
		t.Fatalf("Actions = %#v", response.Actions)
	}
	if response.Actions[0].Type != "switch_mode" || response.Actions[0].Params["mode"] != "music" {
		t.Fatalf("Action = %#v", response.Actions[0])
	}
}

func TestServiceDoesNotAddGenericMoodWhenBrainReturnsRequestedSongs(t *testing.T) {
	service := NewServiceWithOptions(ServiceOptions{
		Brain: fakeBrain{
			chat: contracts.ChatResponse{
				Reply: "给你三首。",
				Actions: []contracts.ChatAction{{
					Type:   "recommend_song",
					Params: map[string]string{"query": "王菲 世界赠予我的"},
				}, {
					Type:   "recommend_song",
					Params: map[string]string{"query": "毛不易 一程山路"},
				}, {
					Type:   "recommend_song",
					Params: map[string]string{"query": "孙燕姿 我不难过"},
				}},
			},
		},
	})

	response := service.BuildChatResponseWithMemory(context.Background(), contracts.Profile{}, "帮我推荐几首歌", contracts.MemoryContext{}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))

	if len(response.Actions) != 3 {
		t.Fatalf("Actions = %#v", response.Actions)
	}
	for _, action := range response.Actions {
		if action.Params["mood"] != "" {
			t.Fatalf("Actions should not include generic mood fallback: %#v", response.Actions)
		}
	}
}

func TestServiceDoesNotAppendFallbackSongsWhenBrainReturnsRequestedSongs(t *testing.T) {
	service := NewServiceWithOptions(ServiceOptions{
		Brain: fakeBrain{
			chat: contracts.ChatResponse{
				Reply: "给你三首。",
				Actions: []contracts.ChatAction{{
					Type:   "recommend_song",
					Params: map[string]string{"query": "毛不易 一程山路"},
				}, {
					Type:   "recommend_song",
					Params: map[string]string{"query": "Beach House Space Song"},
				}, {
					Type:   "recommend_song",
					Params: map[string]string{"query": "Nujabes Aruarian Dance"},
				}},
			},
		},
	})
	profile := contracts.Profile{Playlists: []contracts.Playlist{{
		Name: "喜欢",
		Tracks: []contracts.StaticTrack{{
			Title:  "世界赠予我的",
			Artist: "王菲",
		}, {
			Title:  "我不难过",
			Artist: "孙燕姿",
		}},
	}}}

	response := service.BuildChatResponseWithMemory(context.Background(), profile, "帮我推荐几首歌", contracts.MemoryContext{}, time.Date(2026, 5, 8, 18, 0, 0, 0, time.UTC))

	if len(response.Actions) != 3 {
		t.Fatalf("Actions = %#v", response.Actions)
	}
}

func TestServiceFallsBackToRuleActionsWhenBrainChatPlannerFails(t *testing.T) {
	service := NewServiceWithOptions(ServiceOptions{
		Brain: fakeBrain{chatErr: context.DeadlineExceeded},
	})

	response := service.BuildChatResponseWithMemory(context.Background(), contracts.Profile{}, "暂停一下", contracts.MemoryContext{}, time.Date(2026, 5, 8, 14, 0, 0, 0, time.UTC))

	if len(response.Actions) != 1 || response.Actions[0].Type != "player_pause" {
		t.Fatalf("Actions = %#v", response.Actions)
	}
}

func TestServiceUsesBrainPlanWhenConfigured(t *testing.T) {
	profile := contracts.Profile{Summary: "Quiet electronic, folk texture."}
	service := NewService(fakeBrain{
		plan: brain.Plan{
			Say: []string{"早安，频道已经调好。", "下一首会轻一点。"},
			Play: contracts.StaticTrack{
				Title:  "Real Track",
				Artist: "Real Artist",
			},
			Reason: "fits morning focus",
			Segue:  "soft landing",
		},
	})

	episode := service.BuildEpisode(context.Background(), profile, time.Date(2026, 5, 7, 9, 0, 0, 0, time.UTC))

	if episode.Music.Source != "brain" {
		t.Fatalf("Music source = %q", episode.Music.Source)
	}
	if episode.Music.Static.Title != "Real Track" {
		t.Fatalf("Track title = %q", episode.Music.Static.Title)
	}
	if len(episode.Turns) != 2 {
		t.Fatalf("Turns length = %d", len(episode.Turns))
	}
	if episode.Turns[0].Text != "早安，频道已经调好。" {
		t.Fatalf("First turn = %q", episode.Turns[0].Text)
	}
	if episode.Tagline != "fits morning focus" {
		t.Fatalf("Tagline = %q", episode.Tagline)
	}
}

func TestServiceResolvesBrainTrackThroughMusic(t *testing.T) {
	profile := contracts.Profile{Summary: "Quiet electronic, folk texture."}
	service := NewServiceWithOptions(ServiceOptions{
		Brain: fakeBrain{
			plan: brain.Plan{
				Say: []string{"早安，频道已经调好。"},
				Play: contracts.StaticTrack{
					Title:  "慢慢喜欢你",
					Artist: "莫文蔚",
				},
				Reason: "fits morning focus",
			},
		},
		Music: fakeMusic{
			tracks: []music.Track{{
				Title:     "慢慢喜欢你",
				Artist:    "莫文蔚",
				SongMid:   "001Qu4I30eVFYb",
				MediaMid:  "003RMaRI1iFoYd",
				SourceURL: "https://y.qq.com/n/ryqq/songDetail/001Qu4I30eVFYb",
				Duration:  220,
			}},
			playURL: "https://ws.stream.qqmusic.qq.com/C400003RMaRI1iFoYd.m4a?guid=10000&vkey=test",
			turns:   []contracts.Turn{{Start: 3.98, End: 6.76, Text: "书里总爱写到喜出望外的傍晚"}},
		},
	})

	episode := service.BuildEpisode(context.Background(), profile, time.Date(2026, 5, 7, 9, 0, 0, 0, time.UTC))

	if episode.Music.Source != "qqMusic" {
		t.Fatalf("Music source = %q", episode.Music.Source)
	}
	if episode.Music.Static.SourceURL != "https://y.qq.com/n/ryqq/songDetail/001Qu4I30eVFYb" {
		t.Fatalf("SourceURL = %q", episode.Music.Static.SourceURL)
	}
	if episode.Music.Static.SongMid != "001Qu4I30eVFYb" {
		t.Fatalf("SongMid = %q", episode.Music.Static.SongMid)
	}
	if episode.Music.Static.MediaMid != "003RMaRI1iFoYd" {
		t.Fatalf("MediaMid = %q", episode.Music.Static.MediaMid)
	}
	if episode.Music.Static.PreviewURL != "https://ws.stream.qqmusic.qq.com/C400003RMaRI1iFoYd.m4a?guid=10000&vkey=test" {
		t.Fatalf("PreviewURL = %q", episode.Music.Static.PreviewURL)
	}
	if episode.Duration != 220 {
		t.Fatalf("Duration = %v", episode.Duration)
	}
	if episode.Turns[0].Who != "莫文蔚" || episode.Turns[0].Text != "书里总爱写到喜出望外的傍晚" {
		t.Fatalf("First turn = %#v", episode.Turns[0])
	}
}

func TestServiceFallsBackWhenBrainFails(t *testing.T) {
	profile := contracts.Profile{Summary: "Quiet electronic, folk texture."}
	service := NewService(fakeBrain{err: context.DeadlineExceeded})

	episode := service.BuildEpisode(context.Background(), profile, time.Date(2026, 5, 7, 9, 0, 0, 0, time.UTC))

	if episode.Music.Source != "local" {
		t.Fatalf("Music source = %q", episode.Music.Source)
	}
	if episode.Title != "Morning Signal" {
		t.Fatalf("Title = %q", episode.Title)
	}
}

type fakeBrain struct {
	plan     brain.Plan
	err      error
	chat     contracts.ChatResponse
	chatErr  error
	queue    contracts.MusicQueue
	queueErr error
}

func (f fakeBrain) PlanEpisode(context.Context, contracts.Profile, time.Time) (brain.Plan, error) {
	return f.plan, f.err
}

func (f fakeBrain) PlanChat(context.Context, contracts.Profile, string, contracts.MemoryContext, time.Time) (contracts.ChatResponse, error) {
	return f.chat, f.chatErr
}

func (f fakeBrain) PlanMusicQueue(context.Context, contracts.Profile, contracts.MemoryContext, string, int, time.Time) (contracts.MusicQueue, error) {
	return f.queue, f.queueErr
}

func trackTitles(tracks []contracts.StaticTrack) []string {
	titles := make([]string, 0, len(tracks))
	for _, track := range tracks {
		titles = append(titles, track.Title)
	}
	return titles
}

type fakeMusic struct {
	tracks  []music.Track
	turns   []contracts.Turn
	playURL string
	err     error
}

type fakeMusicAgent struct {
	result musicagent.Result
	err    error
}

func (f fakeMusicAgent) Run(context.Context, musicagent.Request) (musicagent.Result, error) {
	return f.result, f.err
}

func (f fakeMusic) Search(context.Context, string, int) ([]music.Track, error) {
	return f.tracks, f.err
}

func (f fakeMusic) Lyrics(context.Context, string) ([]contracts.Turn, error) {
	return f.turns, f.err
}

func (f fakeMusic) PlayURL(context.Context, music.Track) (string, error) {
	return f.playURL, f.err
}
