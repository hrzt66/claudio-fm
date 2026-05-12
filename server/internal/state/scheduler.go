package state

import (
	"context"
	"fmt"
	"strings"
	"time"

	"claudio-fm/server/internal/contracts"
)

type MessageGenerator interface {
	Generate(ctx context.Context, kind string, slot string, now time.Time) (contracts.ConversationMessage, error)
}

type StaticGenerator struct{}

func (StaticGenerator) Generate(ctx context.Context, kind string, slot string, now time.Time) (contracts.ConversationMessage, error) {
	if err := ctx.Err(); err != nil {
		return contracts.ConversationMessage{}, err
	}

	local := now
	date := local.Format("2006-01-02")
	text := fallbackMessage(kind)
	return contracts.ConversationMessage{
		ID:   fmt.Sprintf("%s-%s-%s", local.Format(time.RFC3339), kind, slot),
		Date: date,
		Time: local.Format(time.RFC3339),
		Role: "brain",
		Kind: kind,
		Text: text,
		Meta: map[string]string{"slot": slot, "status": "sent"},
	}, nil
}

type WeatherProvider interface {
	Now(ctx context.Context, location string) (contracts.WeatherCurrent, error)
	Tomorrow(ctx context.Context, location string) (contracts.WeatherForecast, error)
}

type ProfileGenerator struct {
	Profile  contracts.Profile
	Weather  WeatherProvider
	Location string
}

func (g ProfileGenerator) Generate(ctx context.Context, kind string, slot string, now time.Time) (contracts.ConversationMessage, error) {
	if err := ctx.Err(); err != nil {
		return contracts.ConversationMessage{}, err
	}
	local := now
	date := local.Format("2006-01-02")
	message := contracts.ConversationMessage{
		ID:   fmt.Sprintf("%s-%s-%s", local.Format(time.RFC3339), kind, slot),
		Date: date,
		Time: local.Format(time.RFC3339),
		Role: "brain",
		Kind: kind,
		Meta: map[string]string{"slot": slot, "status": "sent"},
	}

	switch kind {
	case "weather_today":
		message.Text = g.todayWeatherText(ctx)
	case "weather_tomorrow":
		message.Text = g.tomorrowWeatherText(ctx)
	case "song":
		track, reason := g.trackForSlot(slot)
		message.Text = fmt.Sprintf("%s 我给你放《%s》 - %s。", reason, track.Title, track.Artist)
		message.Meta["title"] = track.Title
		message.Meta["artist"] = track.Artist
		message.Meta["sourceUrl"] = track.SourceURL
		message.Meta["previewUrl"] = track.PreviewURL
		message.Meta["reason"] = reason
	default:
		message.Text = fallbackMessage(kind)
	}
	return message, nil
}

func (g ProfileGenerator) todayWeatherText(ctx context.Context) string {
	if g.Weather == nil {
		return fallbackMessage("weather_today")
	}
	current, err := g.Weather.Now(ctx, firstNonEmpty(g.Location, "101020100"))
	if err != nil {
		return fallbackMessage("weather_today")
	}
	wind := strings.TrimSpace(current.Wind)
	if wind != "" {
		wind = "，" + wind
	}
	return fmt.Sprintf("早上好。今天%s，%.0f 度左右%s。出门不用急，按这个天气把节奏放稳一点。", current.Text, current.TempC, wind)
}

func (g ProfileGenerator) tomorrowWeatherText(ctx context.Context) string {
	if g.Weather == nil {
		return fallbackMessage("weather_tomorrow")
	}
	forecast, err := g.Weather.Tomorrow(ctx, firstNonEmpty(g.Location, "101020100"))
	if err != nil {
		return fallbackMessage("weather_tomorrow")
	}
	wind := strings.TrimSpace(forecast.WindDay)
	if wind != "" {
		wind = "，" + wind
	}
	return fmt.Sprintf("睡前给明天留个小提醒：白天%s，%.0f 到 %.0f 度%s。明早出门前照这个准备就好。", forecast.TextDay, forecast.TempMinC, forecast.TempMaxC, wind)
}

func (g ProfileGenerator) trackForSlot(slot string) (contracts.StaticTrack, string) {
	tracks := profileTracks(g.Profile)
	if len(tracks) == 0 {
		return contracts.StaticTrack{Title: "Soft Static", Artist: "Local Adapter"}, slotReason(slot)
	}
	index := slotIndex(slot, len(tracks))
	return tracks[index], slotReason(slot)
}

func profileTracks(profile contracts.Profile) []contracts.StaticTrack {
	tracks := []contracts.StaticTrack{}
	for _, playlist := range profile.Playlists {
		if strings.EqualFold(strings.TrimSpace(playlist.Name), "focus") {
			continue
		}
		tracks = append(tracks, playlist.Tracks...)
	}
	if len(tracks) > 0 {
		return tracks
	}
	for _, playlist := range profile.Playlists {
		tracks = append(tracks, playlist.Tracks...)
	}
	return tracks
}

func slotIndex(slot string, length int) int {
	if length <= 0 {
		return 0
	}
	switch slot {
	case "07:00":
		return 0 % length
	case "11:30":
		return 3 % length
	case "14:00":
		return 6 % length
	case "18:30":
		return 9 % length
	case "21:30":
		return 12 % length
	default:
		return 0
	}
}

func slotReason(slot string) string {
	switch slot {
	case "07:00":
		return "早上先不把你推得太猛，醒神就好。"
	case "11:30":
		return "午前给一点亮度，把上午的尾巴接住。"
	case "14:00":
		return "下午容易散，这首更适合把注意力慢慢收回来。"
	case "18:30":
		return "傍晚适合换一口气，从工作里退出来一点。"
	case "21:30":
		return "晚上我会把边缘磨软一点，让房间安静下来。"
	default:
		return "现在给你一首轻一点的。"
	}
}

type Scheduler struct {
	store     *ConversationStore
	generator MessageGenerator
	loc       *time.Location
}

func NewScheduler(store *ConversationStore, generator MessageGenerator, loc *time.Location) Scheduler {
	if loc == nil {
		loc = time.Local
	}
	if generator == nil {
		generator = StaticGenerator{}
	}
	return Scheduler{store: store, generator: generator, loc: loc}
}

func (s Scheduler) Tick(ctx context.Context, now time.Time) error {
	local := now.In(s.loc)
	for _, due := range dueSlots(local) {
		if err := ctx.Err(); err != nil {
			return err
		}
		key := fmt.Sprintf("%s:%s:%s", local.Format("2006-01-02"), due.kind, due.slot)
		claimed, err := s.store.ClaimSlot(ctx, local.Format("2006-01-02"), key)
		if err != nil {
			return err
		}
		if !claimed {
			continue
		}
		message, err := s.generator.Generate(ctx, due.kind, due.slot, local)
		if err != nil {
			return err
		}
		if err := s.store.AppendMessage(ctx, message); err != nil {
			return err
		}
	}
	return nil
}

func (s Scheduler) Start(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = time.Minute
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		_ = s.Tick(ctx, time.Now().In(s.loc))
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				_ = s.Tick(ctx, now)
			}
		}
	}()
}

type scheduledMessage struct {
	slot string
	kind string
}

func dueSlots(now time.Time) []scheduledMessage {
	schedule := []scheduledMessage{
		{slot: "07:00", kind: "weather_today"},
		{slot: "07:00", kind: "song"},
		{slot: "11:30", kind: "song"},
		{slot: "14:00", kind: "song"},
		{slot: "18:30", kind: "song"},
		{slot: "21:00", kind: "weather_tomorrow"},
		{slot: "21:30", kind: "song"},
	}

	minutesNow := now.Hour()*60 + now.Minute()
	due := make([]scheduledMessage, 0, len(schedule))
	for _, item := range schedule {
		slotTime, err := time.Parse("15:04", item.slot)
		if err != nil {
			continue
		}
		minutesSlot := slotTime.Hour()*60 + slotTime.Minute()
		if minutesNow >= minutesSlot {
			due = append(due, item)
		}
	}
	return due
}

func fallbackMessage(kind string) string {
	switch kind {
	case "weather_today":
		return "早上好。今天先按轻一点的节奏来，出门前看一眼天气会安心。"
	case "weather_tomorrow":
		return "明天的天气先记一笔，睡前把出门要带的东西放顺手。"
	case "song":
		return "给现在放一首轻一点的歌，把注意力慢慢收回来。"
	default:
		return "我在这里，给今天留一条温和的提醒。"
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
