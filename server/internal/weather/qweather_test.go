package weather

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestQWeatherClientNowRequestsHeaderAuthAndNormalizesWeather(t *testing.T) {
	var captured struct {
		Path   string
		Query  string
		APIKey string
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.Path = r.URL.Path
		captured.Query = r.URL.Query().Get("location")
		captured.APIKey = r.Header.Get("X-QW-Api-Key")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code":       "200",
			"updateTime": "2026-05-07T22:00+08:00",
			"now": map[string]any{
				"obsTime":   "2026-05-07T21:58+08:00",
				"temp":      "22",
				"feelsLike": "21",
				"text":      "多云",
				"windDir":   "东南风",
				"windScale": "3",
				"humidity":  "71",
				"precip":    "0.0",
			},
		})
	}))
	defer server.Close()

	client := NewQWeatherClient(QWeatherConfig{
		APIKey: "test-key",
		Host:   server.URL,
		Client: server.Client(),
	})

	current, err := client.Now(context.Background(), "101020100")
	if err != nil {
		t.Fatalf("Now returned error: %v", err)
	}

	if captured.Path != "/v7/weather/now" {
		t.Fatalf("Path = %q", captured.Path)
	}
	if captured.Query != "101020100" {
		t.Fatalf("location = %q", captured.Query)
	}
	if captured.APIKey != "test-key" {
		t.Fatalf("API key = %q", captured.APIKey)
	}
	if current.Text != "多云" {
		t.Fatalf("Text = %q", current.Text)
	}
	if current.TempC != 22 {
		t.Fatalf("TempC = %v", current.TempC)
	}
	if current.Humidity != 71 {
		t.Fatalf("Humidity = %v", current.Humidity)
	}
	if current.Wind != "东南风 3级" {
		t.Fatalf("Wind = %q", current.Wind)
	}
}

func TestQWeatherClientTomorrowRequestsThreeDayForecast(t *testing.T) {
	var captured struct {
		Path   string
		Query  string
		APIKey string
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.Path = r.URL.Path
		captured.Query = r.URL.Query().Get("location")
		captured.APIKey = r.Header.Get("X-QW-Api-Key")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code":       "200",
			"updateTime": "2026-05-07T22:00+08:00",
			"daily": []map[string]any{
				{"fxDate": "2026-05-07", "textDay": "多云", "textNight": "晴", "tempMax": "25", "tempMin": "18", "windDirDay": "东南风", "windScaleDay": "3"},
				{"fxDate": "2026-05-08", "textDay": "小雨", "textNight": "阴", "tempMax": "23", "tempMin": "17", "windDirDay": "东北风", "windScaleDay": "2"},
			},
		})
	}))
	defer server.Close()

	client := NewQWeatherClient(QWeatherConfig{
		APIKey: "test-key",
		Host:   server.URL,
		Client: server.Client(),
	})

	forecast, err := client.Tomorrow(context.Background(), "101020100")
	if err != nil {
		t.Fatalf("Tomorrow returned error: %v", err)
	}

	if captured.Path != "/v7/weather/3d" {
		t.Fatalf("Path = %q", captured.Path)
	}
	if captured.Query != "101020100" {
		t.Fatalf("location = %q", captured.Query)
	}
	if captured.APIKey != "test-key" {
		t.Fatalf("API key = %q", captured.APIKey)
	}
	if forecast.TextDay != "小雨" || forecast.TempMaxC != 23 || forecast.TempMinC != 17 {
		t.Fatalf("Forecast = %#v", forecast)
	}
	if forecast.WindDay != "东北风 2级" {
		t.Fatalf("WindDay = %q", forecast.WindDay)
	}
}
