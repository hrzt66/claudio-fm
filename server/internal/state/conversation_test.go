package state_test

import (
	"context"
	"testing"
	"time"

	"claudio-fm/server/internal/contracts"
	"claudio-fm/server/internal/state"
)

func TestConversationStoreAppendsMessagesByLocalDay(t *testing.T) {
	dir := t.TempDir()
	store := state.NewConversationStore(dir, time.FixedZone("CST", 8*60*60), nil)
	msg := contracts.ConversationMessage{
		ID:   "m1",
		Date: "2026-05-08",
		Time: "2026-05-08T09:00:00+08:00",
		Role: "user",
		Kind: "chat",
		Text: "今天下午有点散。",
	}

	if err := store.AppendMessage(context.Background(), msg); err != nil {
		t.Fatal(err)
	}
	day, err := store.Day(context.Background(), "2026-05-08")
	if err != nil {
		t.Fatal(err)
	}
	if len(day.Messages) != 1 || day.Messages[0].Text != "今天下午有点散。" {
		t.Fatalf("messages = %#v", day.Messages)
	}
}

func TestConversationStoreMemoryContextIncludesTodayAndRecentPreferences(t *testing.T) {
	dir := t.TempDir()
	loc := time.FixedZone("CST", 8*60*60)
	prefs := []string{"Quiet electronic.", "Focus means lyric-light songs."}
	store := state.NewConversationStore(dir, loc, prefs)
	_ = store.AppendMessage(context.Background(), contracts.ConversationMessage{
		ID:   "today-1",
		Date: "2026-05-08",
		Time: "2026-05-08T10:00:00+08:00",
		Role: "user",
		Kind: "chat",
		Text: "下午容易散。",
	})
	_ = store.AppendMessage(context.Background(), contracts.ConversationMessage{
		ID:   "old-1",
		Date: "2026-05-07",
		Time: "2026-05-07T14:00:00+08:00",
		Role: "brain",
		Kind: "song",
		Text: "下午放轻一点。",
	})

	ctx, err := store.MemoryContext(context.Background(), time.Date(2026, 5, 8, 12, 0, 0, 0, loc), 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(ctx.Today) != 2 || ctx.Today[0].Text != "下午放轻一点。" || ctx.Today[1].Text != "下午容易散。" {
		t.Fatalf("today = %#v", ctx.Today)
	}
	if len(ctx.Recent) != 1 || ctx.Recent[0].Date != "2026-05-07" {
		t.Fatalf("recent = %#v", ctx.Recent)
	}
	if len(ctx.Preferences) != 2 {
		t.Fatalf("preferences = %#v", ctx.Preferences)
	}
}

func TestConversationStoreRecentWindowReadsPreviousTwentyFourHours(t *testing.T) {
	dir := t.TempDir()
	loc := time.FixedZone("CST", 8*60*60)
	store := state.NewConversationStore(dir, loc, nil)
	messages := []contracts.ConversationMessage{
		{
			ID:   "too-old",
			Date: "2026-05-07",
			Time: "2026-05-07T08:59:00+08:00",
			Role: "user",
			Kind: "chat",
			Text: "这条已经超过 24 小时。",
		},
		{
			ID:   "yesterday",
			Date: "2026-05-07",
			Time: "2026-05-07T09:30:00+08:00",
			Role: "user",
			Kind: "chat",
			Text: "昨天上午还在这个窗口里。",
		},
		{
			ID:   "today",
			Date: "2026-05-08",
			Time: "2026-05-08T08:30:00+08:00",
			Role: "brain",
			Kind: "chat",
			Text: "今天早上的回复。",
		},
	}
	if err := store.AppendMessages(context.Background(), messages); err != nil {
		t.Fatal(err)
	}

	day, err := store.Recent(context.Background(), time.Date(2026, 5, 8, 9, 0, 0, 0, loc), 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}

	if day.Date != "2026-05-08" {
		t.Fatalf("Date = %q", day.Date)
	}
	if len(day.Messages) != 2 {
		t.Fatalf("messages = %#v", day.Messages)
	}
	if day.Messages[0].ID != "yesterday" || day.Messages[1].ID != "today" {
		t.Fatalf("messages order = %#v", day.Messages)
	}
}

func TestConversationStoreClaimSlotIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	store := state.NewConversationStore(dir, time.FixedZone("CST", 8*60*60), nil)

	claimed, err := store.ClaimSlot(context.Background(), "2026-05-08", "2026-05-08:song:14:00")
	if err != nil || !claimed {
		t.Fatalf("first claim = %v %v", claimed, err)
	}
	claimed, err = store.ClaimSlot(context.Background(), "2026-05-08", "2026-05-08:song:14:00")
	if err != nil || claimed {
		t.Fatalf("second claim = %v %v", claimed, err)
	}
}
