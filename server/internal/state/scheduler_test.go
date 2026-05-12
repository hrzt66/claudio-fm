package state_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"claudio-fm/server/internal/contracts"
	"claudio-fm/server/internal/state"
)

func TestSchedulerGeneratesDueMorningMessagesOnce(t *testing.T) {
	dir := t.TempDir()
	loc := time.FixedZone("CST", 8*60*60)
	store := state.NewConversationStore(dir, loc, []string{"Quiet electronic."})
	generator := state.StaticGenerator{}
	scheduler := state.NewScheduler(store, generator, loc)
	now := time.Date(2026, 5, 8, 7, 3, 0, 0, loc)
	if err := scheduler.Tick(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	if err := scheduler.Tick(context.Background(), now); err != nil {
		t.Fatal(err)
	}
	day, err := store.Day(context.Background(), "2026-05-08")
	if err != nil {
		t.Fatal(err)
	}
	if len(day.Messages) != 2 {
		t.Fatalf("expected weather and song once, got %#v", day.Messages)
	}
}

func TestSchedulerGeneratesTomorrowWeatherAtNinePM(t *testing.T) {
	dir := t.TempDir()
	loc := time.FixedZone("CST", 8*60*60)
	store := state.NewConversationStore(dir, loc, nil)
	scheduler := state.NewScheduler(store, state.StaticGenerator{}, loc)
	if err := scheduler.Tick(context.Background(), time.Date(2026, 5, 8, 21, 1, 0, 0, loc)); err != nil {
		t.Fatal(err)
	}
	day, _ := store.Day(context.Background(), "2026-05-08")
	if !hasKindAtSlot(day.Messages, "weather_tomorrow", "21:00") {
		t.Fatalf("messages = %#v", day.Messages)
	}
}

func TestSchedulerBackfillsSameDayUnsentSlots(t *testing.T) {
	dir := t.TempDir()
	loc := time.FixedZone("CST", 8*60*60)
	store := state.NewConversationStore(dir, loc, nil)
	scheduler := state.NewScheduler(store, state.StaticGenerator{}, loc)

	if err := scheduler.Tick(context.Background(), time.Date(2026, 5, 8, 7, 45, 0, 0, loc)); err != nil {
		t.Fatal(err)
	}
	day, err := store.Day(context.Background(), "2026-05-08")
	if err != nil {
		t.Fatal(err)
	}
	if len(day.Messages) != 2 {
		t.Fatalf("expected missed 07:00 slots to be generated once, got %#v", day.Messages)
	}
}

func TestProfileGeneratorUsesDifferentSongsBySlot(t *testing.T) {
	generator := state.ProfileGenerator{
		Profile: contracts.Profile{Playlists: []contracts.Playlist{{
			Name: "喜欢",
			Tracks: []contracts.StaticTrack{
				{Title: "世界赠予我的", Artist: "王菲"},
				{Title: "一程山路", Artist: "毛不易"},
				{Title: "Anchor", Artist: "Novo Amor"},
			},
		}}},
	}
	loc := time.FixedZone("CST", 8*60*60)

	morning, err := generator.Generate(context.Background(), "song", "07:00", time.Date(2026, 5, 8, 7, 0, 0, 0, loc))
	if err != nil {
		t.Fatal(err)
	}
	night, err := generator.Generate(context.Background(), "song", "21:30", time.Date(2026, 5, 8, 21, 30, 0, 0, loc))
	if err != nil {
		t.Fatal(err)
	}

	if morning.Text == night.Text {
		t.Fatalf("expected slot-specific song messages, got %q", morning.Text)
	}
	if morning.Meta["title"] == "" || night.Meta["title"] == "" {
		t.Fatalf("missing song metadata: %#v %#v", morning.Meta, night.Meta)
	}
}

func TestProfileGeneratorUsesWeatherProvider(t *testing.T) {
	generator := state.ProfileGenerator{
		Weather: fakeWeather{
			current:  contracts.WeatherCurrent{Text: "多云", TempC: 22, Wind: "东南风 3级"},
			forecast: contracts.WeatherForecast{TextDay: "小雨", TempMaxC: 23, TempMinC: 17, WindDay: "东北风 2级"},
		},
		Location: "101020100",
	}
	loc := time.FixedZone("CST", 8*60*60)

	today, err := generator.Generate(context.Background(), "weather_today", "07:00", time.Date(2026, 5, 8, 7, 0, 0, 0, loc))
	if err != nil {
		t.Fatal(err)
	}
	tomorrow, err := generator.Generate(context.Background(), "weather_tomorrow", "21:00", time.Date(2026, 5, 8, 21, 0, 0, 0, loc))
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(today.Text, "多云") || !strings.Contains(today.Text, "22") {
		t.Fatalf("today text = %q", today.Text)
	}
	if !strings.Contains(tomorrow.Text, "小雨") || !strings.Contains(tomorrow.Text, "23") {
		t.Fatalf("tomorrow text = %q", tomorrow.Text)
	}
}

func hasKindAtSlot(messages []contracts.ConversationMessage, kind string, slot string) bool {
	for _, message := range messages {
		if message.Kind == kind && message.Meta["slot"] == slot {
			return true
		}
	}
	return false
}

type fakeWeather struct {
	current  contracts.WeatherCurrent
	forecast contracts.WeatherForecast
}

func (f fakeWeather) Now(context.Context, string) (contracts.WeatherCurrent, error) {
	return f.current, nil
}

func (f fakeWeather) Tomorrow(context.Context, string) (contracts.WeatherForecast, error) {
	return f.forecast, nil
}
