package state

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"claudio-fm/server/internal/contracts"
)

type ConversationStore struct {
	root        string
	loc         *time.Location
	preferences []string
	mu          sync.Mutex
}

func NewConversationStore(root string, loc *time.Location, preferences []string) *ConversationStore {
	if loc == nil {
		loc = time.Local
	}
	return &ConversationStore{root: root, loc: loc, preferences: append([]string(nil), preferences...)}
}

func (s *ConversationStore) AppendMessage(ctx context.Context, msg contracts.ConversationMessage) error {
	return s.AppendMessages(ctx, []contracts.ConversationMessage{msg})
}

func (s *ConversationStore) AppendMessages(ctx context.Context, messages []contracts.ConversationMessage) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	byDate := map[string][]contracts.ConversationMessage{}
	for _, msg := range messages {
		if err := ctx.Err(); err != nil {
			return err
		}
		date := strings.TrimSpace(msg.Date)
		if date == "" {
			date = dateFromTimestamp(msg.Time, s.loc)
		}
		if date == "" {
			date = time.Now().In(s.loc).Format("2006-01-02")
		}
		msg.Date = date
		byDate[date] = append(byDate[date], msg)
	}

	for date, dayMessages := range byDate {
		day, err := s.loadDayUnlocked(date)
		if err != nil {
			return err
		}
		day.Date = date
		day.Messages = append(day.Messages, dayMessages...)
		sortMessages(day.Messages)
		day.UpdatedAt = time.Now().In(s.loc).Format(time.RFC3339)
		if err := s.saveDayUnlocked(day); err != nil {
			return err
		}
	}
	return nil
}

func (s *ConversationStore) Day(ctx context.Context, date string) (contracts.ConversationDay, error) {
	if err := ctx.Err(); err != nil {
		return contracts.ConversationDay{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	day, err := s.loadDayUnlocked(date)
	if err != nil {
		return contracts.ConversationDay{}, err
	}
	sortMessages(day.Messages)
	return day, nil
}

func (s *ConversationStore) Today(ctx context.Context, now time.Time) (contracts.ConversationDay, error) {
	return s.Recent(ctx, now, 24*time.Hour)
}

func (s *ConversationStore) Recent(ctx context.Context, now time.Time, window time.Duration) (contracts.ConversationDay, error) {
	if err := ctx.Err(); err != nil {
		return contracts.ConversationDay{}, err
	}
	if window <= 0 {
		window = 24 * time.Hour
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	current := now.In(s.loc)
	start := current.Add(-window)
	messages := []contracts.ConversationMessage{}
	for date := start; !date.After(current); date = date.AddDate(0, 0, 1) {
		day, err := s.loadDayUnlocked(date.Format("2006-01-02"))
		if err != nil {
			return contracts.ConversationDay{}, err
		}
		for _, message := range visibleMessages(day.Messages) {
			messageTime, err := time.Parse(time.RFC3339, message.Time)
			if err != nil {
				continue
			}
			localMessageTime := messageTime.In(s.loc)
			if localMessageTime.Before(start) || localMessageTime.After(current) {
				continue
			}
			messages = append(messages, message)
		}
	}
	sortMessages(messages)
	return contracts.ConversationDay{
		Date:     current.Format("2006-01-02"),
		Messages: messages,
	}, nil
}

func (s *ConversationStore) MemoryContext(ctx context.Context, now time.Time, days int) (contracts.MemoryContext, error) {
	if days < 1 {
		days = 1
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	current := now.In(s.loc)
	today := messagesInWindowUnlocked(s, current, 24*time.Hour)

	recent := make([]contracts.DaySummary, 0, days)
	for offset := 1; offset <= days; offset++ {
		if err := ctx.Err(); err != nil {
			return contracts.MemoryContext{}, err
		}
		date := current.AddDate(0, 0, -offset).Format("2006-01-02")
		day, err := s.loadDayUnlocked(date)
		if err != nil {
			return contracts.MemoryContext{}, err
		}
		summary := summarizeDay(day)
		if summary == "" {
			continue
		}
		recent = append(recent, contracts.DaySummary{Date: date, Summary: summary, Signals: extractSignals(day)})
	}

	return contracts.MemoryContext{
		Today:       today,
		Recent:      recent,
		Preferences: append([]string(nil), s.preferences...),
	}, nil
}

func (s *ConversationStore) ClaimSlot(ctx context.Context, date string, key string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	day, err := s.loadDayUnlocked(date)
	if err != nil {
		return false, err
	}
	day.Date = date
	if day.Slots == nil {
		day.Slots = map[string]string{}
	}
	if _, exists := day.Slots[key]; exists {
		return false, nil
	}
	day.Slots[key] = "claimed"
	day.UpdatedAt = time.Now().In(s.loc).Format(time.RFC3339)
	if err := s.saveDayUnlocked(day); err != nil {
		return false, err
	}
	return true, nil
}

func (s *ConversationStore) loadDayUnlocked(date string) (contracts.ConversationDay, error) {
	path := s.dayPath(date)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return contracts.ConversationDay{Date: date, Messages: []contracts.ConversationMessage{}, Slots: map[string]string{}}, nil
	}
	if err != nil {
		return contracts.ConversationDay{}, err
	}
	if len(data) == 0 {
		return contracts.ConversationDay{Date: date, Messages: []contracts.ConversationMessage{}, Slots: map[string]string{}}, nil
	}
	var day contracts.ConversationDay
	if err := json.Unmarshal(data, &day); err != nil {
		return contracts.ConversationDay{}, err
	}
	if day.Date == "" {
		day.Date = date
	}
	if day.Messages == nil {
		day.Messages = []contracts.ConversationMessage{}
	}
	if day.Slots == nil {
		day.Slots = map[string]string{}
	}
	return day, nil
}

func (s *ConversationStore) saveDayUnlocked(day contracts.ConversationDay) error {
	if err := os.MkdirAll(s.root, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(day, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.dayPath(day.Date), append(data, '\n'), 0o644)
}

func (s *ConversationStore) dayPath(date string) string {
	return filepath.Join(s.root, date+".json")
}

func dateFromTimestamp(value string, loc *time.Location) string {
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return ""
	}
	return parsed.In(loc).Format("2006-01-02")
}

func sortMessages(messages []contracts.ConversationMessage) {
	sort.SliceStable(messages, func(i, j int) bool {
		return messages[i].Time < messages[j].Time
	})
}

func visibleMessages(messages []contracts.ConversationMessage) []contracts.ConversationMessage {
	visible := make([]contracts.ConversationMessage, 0, len(messages))
	for _, message := range messages {
		if message.Role == "system" || message.Kind == "system" {
			continue
		}
		visible = append(visible, message)
	}
	return visible
}

func messagesInWindowUnlocked(s *ConversationStore, current time.Time, window time.Duration) []contracts.ConversationMessage {
	start := current.Add(-window)
	messages := []contracts.ConversationMessage{}
	for date := start; !date.After(current); date = date.AddDate(0, 0, 1) {
		day, err := s.loadDayUnlocked(date.Format("2006-01-02"))
		if err != nil {
			continue
		}
		for _, message := range visibleMessages(day.Messages) {
			messageTime, err := time.Parse(time.RFC3339, message.Time)
			if err != nil {
				continue
			}
			localMessageTime := messageTime.In(s.loc)
			if localMessageTime.Before(start) || localMessageTime.After(current) {
				continue
			}
			messages = append(messages, message)
		}
	}
	sortMessages(messages)
	return messages
}

func summarizeDay(day contracts.ConversationDay) string {
	parts := make([]string, 0, len(day.Messages))
	for _, message := range visibleMessages(day.Messages) {
		text := strings.TrimSpace(message.Text)
		if text == "" {
			continue
		}
		parts = append(parts, text)
	}
	summary := strings.Join(parts, " ")
	if len([]rune(summary)) > 240 {
		runes := []rune(summary)
		summary = string(runes[:240])
	}
	return summary
}

func extractSignals(day contracts.ConversationDay) []string {
	signals := make([]string, 0, 4)
	for _, message := range day.Messages {
		if len(signals) >= 4 {
			break
		}
		if message.Kind == "song" || message.Role == "user" {
			text := strings.TrimSpace(message.Text)
			if text != "" {
				signals = append(signals, text)
			}
		}
	}
	return signals
}
