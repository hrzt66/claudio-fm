package calendar

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultFeishuBaseURL = "https://open.feishu.cn"

type Event struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	StartsAt    string `json:"startsAt"`
	EndsAt      string `json:"endsAt"`
	Timezone    string `json:"timezone,omitempty"`
}

type FeishuConfig struct {
	BaseURL         string
	UserAccessToken string
	Client          *http.Client
}

type FeishuClient struct {
	baseURL         string
	userAccessToken string
	client          *http.Client
}

func NewFeishuClient(config FeishuConfig) *FeishuClient {
	baseURL := strings.TrimRight(config.BaseURL, "/")
	if baseURL == "" {
		baseURL = defaultFeishuBaseURL
	}
	client := config.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &FeishuClient{
		baseURL:         baseURL,
		userAccessToken: config.UserAccessToken,
		client:          client,
	}
}

func (c *FeishuClient) Events(ctx context.Context, calendarID string, start time.Time, end time.Time) ([]Event, error) {
	calendarID = strings.TrimSpace(calendarID)
	if calendarID == "" {
		return nil, errors.New("feishu calendar id is empty")
	}
	if strings.TrimSpace(c.userAccessToken) == "" {
		return nil, errors.New("feishu user access token is empty")
	}

	endpoint, err := url.Parse(c.baseURL + "/open-apis/calendar/v4/calendars/" + url.PathEscape(calendarID) + "/events")
	if err != nil {
		return nil, err
	}
	query := endpoint.Query()
	query.Set("start_time", fmt.Sprintf("%d", start.Unix()))
	query.Set("end_time", fmt.Sprintf("%d", end.Unix()))
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.userAccessToken)
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var body feishuEventsResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("feishu request failed: %s code=%d msg=%s", resp.Status, body.Code, body.Msg)
	}
	if body.Code != 0 {
		return nil, fmt.Errorf("feishu returned code %d: %s", body.Code, body.Msg)
	}

	events := make([]Event, 0, len(body.Data.Items))
	for _, item := range body.Data.Items {
		events = append(events, Event{
			ID:          item.EventID,
			Title:       item.Summary,
			Description: item.Description,
			StartsAt:    firstNonEmpty(item.StartTime.Timestamp, item.StartTime.Date),
			EndsAt:      firstNonEmpty(item.EndTime.Timestamp, item.EndTime.Date),
			Timezone:    firstNonEmpty(item.StartTime.Timezone, item.EndTime.Timezone),
		})
	}
	return events, nil
}

type feishuEventsResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		Items []struct {
			EventID     string     `json:"event_id"`
			Summary     string     `json:"summary"`
			Description string     `json:"description"`
			StartTime   feishuTime `json:"start_time"`
			EndTime     feishuTime `json:"end_time"`
		} `json:"items"`
	} `json:"data"`
}

type feishuTime struct {
	Date      string `json:"date"`
	Timestamp string `json:"timestamp"`
	Timezone  string `json:"timezone"`
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
