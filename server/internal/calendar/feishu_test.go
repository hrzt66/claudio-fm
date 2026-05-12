package calendar

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFeishuClientEventsRequestsCalendarListAndNormalizesEvents(t *testing.T) {
	var captured struct {
		Path          string
		Authorization string
		StartTime     string
		EndTime       string
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.Path = r.URL.Path
		captured.Authorization = r.Header.Get("Authorization")
		captured.StartTime = r.URL.Query().Get("start_time")
		captured.EndTime = r.URL.Query().Get("end_time")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code": 0,
			"data": map[string]any{
				"items": []map[string]any{{
					"event_id":    "evt_1",
					"summary":     "产品评审",
					"description": "确认电台日程接入",
					"start_time": map[string]string{
						"timestamp": "1778122800",
						"timezone":  "Asia/Shanghai",
					},
					"end_time": map[string]string{
						"timestamp": "1778126400",
						"timezone":  "Asia/Shanghai",
					},
				}},
			},
		})
	}))
	defer server.Close()

	client := NewFeishuClient(FeishuConfig{
		BaseURL:         server.URL,
		UserAccessToken: "user-token",
		Client:          server.Client(),
	})

	start := time.Unix(1778083200, 0)
	end := time.Unix(1778169599, 0)
	events, err := client.Events(context.Background(), "primary", start, end)
	if err != nil {
		t.Fatalf("Events returned error: %v", err)
	}

	if captured.Path != "/open-apis/calendar/v4/calendars/primary/events" {
		t.Fatalf("Path = %q", captured.Path)
	}
	if captured.Authorization != "Bearer user-token" {
		t.Fatalf("Authorization = %q", captured.Authorization)
	}
	if captured.StartTime != "1778083200" || captured.EndTime != "1778169599" {
		t.Fatalf("time range = %q %q", captured.StartTime, captured.EndTime)
	}
	if len(events) != 1 {
		t.Fatalf("Events length = %d", len(events))
	}
	if events[0].Title != "产品评审" {
		t.Fatalf("Title = %q", events[0].Title)
	}
	if events[0].StartsAt != "1778122800" || events[0].Timezone != "Asia/Shanghai" {
		t.Fatalf("Event = %#v", events[0])
	}
}
