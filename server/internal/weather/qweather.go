package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Current struct {
	Location   string  `json:"location"`
	Text       string  `json:"text"`
	TempC      float64 `json:"tempC"`
	FeelsLikeC float64 `json:"feelsLikeC"`
	Humidity   float64 `json:"humidity"`
	PrecipMM   float64 `json:"precipMM"`
	Wind       string  `json:"wind"`
	ObservedAt string  `json:"observedAt"`
	UpdatedAt  string  `json:"updatedAt"`
}

type Forecast struct {
	Location  string  `json:"location"`
	Date      string  `json:"date"`
	TextDay   string  `json:"textDay"`
	TextNight string  `json:"textNight"`
	TempMaxC  float64 `json:"tempMaxC"`
	TempMinC  float64 `json:"tempMinC"`
	WindDay   string  `json:"windDay"`
	UpdatedAt string  `json:"updatedAt"`
}

type QWeatherConfig struct {
	APIKey string
	Host   string
	Client *http.Client
}

type QWeatherClient struct {
	apiKey string
	host   string
	client *http.Client
}

func NewQWeatherClient(config QWeatherConfig) *QWeatherClient {
	host := strings.TrimRight(config.Host, "/")
	client := config.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &QWeatherClient{apiKey: config.APIKey, host: host, client: client}
}

func (c *QWeatherClient) Now(ctx context.Context, location string) (Current, error) {
	location = strings.TrimSpace(location)
	if location == "" {
		return Current{}, errors.New("weather location is empty")
	}
	if strings.TrimSpace(c.apiKey) == "" {
		return Current{}, errors.New("qweather api key is empty")
	}
	if strings.TrimSpace(c.host) == "" {
		return Current{}, errors.New("qweather api host is empty; copy your API Host from QWeather Console - Settings")
	}

	endpoint, err := url.Parse(c.host + "/v7/weather/now")
	if err != nil {
		return Current{}, err
	}
	query := endpoint.Query()
	query.Set("location", location)
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return Current{}, err
	}
	req.Header.Set("X-QW-Api-Key", c.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return Current{}, err
	}
	defer resp.Body.Close()

	var body qWeatherNowResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return Current{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Current{}, fmt.Errorf("qweather request failed: %s code=%s", resp.Status, body.Code)
	}
	if body.Code != "" && body.Code != "200" {
		return Current{}, fmt.Errorf("qweather returned code %s", body.Code)
	}
	return Current{
		Location:   location,
		Text:       body.Now.Text,
		TempC:      parseFloat(body.Now.Temp),
		FeelsLikeC: parseFloat(body.Now.FeelsLike),
		Humidity:   parseFloat(body.Now.Humidity),
		PrecipMM:   parseFloat(body.Now.Precip),
		Wind:       formatWind(body.Now.WindDir, body.Now.WindScale),
		ObservedAt: body.Now.ObsTime,
		UpdatedAt:  body.UpdateTime,
	}, nil
}

func (c *QWeatherClient) Tomorrow(ctx context.Context, location string) (Forecast, error) {
	location = strings.TrimSpace(location)
	if location == "" {
		return Forecast{}, errors.New("weather location is empty")
	}
	if strings.TrimSpace(c.apiKey) == "" {
		return Forecast{}, errors.New("qweather api key is empty")
	}
	if strings.TrimSpace(c.host) == "" {
		return Forecast{}, errors.New("qweather api host is empty; copy your API Host from QWeather Console - Settings")
	}

	endpoint, err := url.Parse(c.host + "/v7/weather/3d")
	if err != nil {
		return Forecast{}, err
	}
	query := endpoint.Query()
	query.Set("location", location)
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return Forecast{}, err
	}
	req.Header.Set("X-QW-Api-Key", c.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return Forecast{}, err
	}
	defer resp.Body.Close()

	var body qWeatherForecastResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return Forecast{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Forecast{}, fmt.Errorf("qweather request failed: %s code=%s", resp.Status, body.Code)
	}
	if body.Code != "" && body.Code != "200" {
		return Forecast{}, fmt.Errorf("qweather returned code %s", body.Code)
	}
	if len(body.Daily) < 2 {
		return Forecast{}, errors.New("qweather forecast missing tomorrow")
	}
	tomorrow := body.Daily[1]
	return Forecast{
		Location:  location,
		Date:      tomorrow.FxDate,
		TextDay:   tomorrow.TextDay,
		TextNight: tomorrow.TextNight,
		TempMaxC:  parseFloat(tomorrow.TempMax),
		TempMinC:  parseFloat(tomorrow.TempMin),
		WindDay:   formatWind(tomorrow.WindDirDay, tomorrow.WindScaleDay),
		UpdatedAt: body.UpdateTime,
	}, nil
}

type qWeatherNowResponse struct {
	Code       string `json:"code"`
	UpdateTime string `json:"updateTime"`
	Now        struct {
		ObsTime   string `json:"obsTime"`
		Temp      string `json:"temp"`
		FeelsLike string `json:"feelsLike"`
		Text      string `json:"text"`
		WindDir   string `json:"windDir"`
		WindScale string `json:"windScale"`
		Humidity  string `json:"humidity"`
		Precip    string `json:"precip"`
	} `json:"now"`
}

type qWeatherForecastResponse struct {
	Code       string `json:"code"`
	UpdateTime string `json:"updateTime"`
	Daily      []struct {
		FxDate       string `json:"fxDate"`
		TextDay      string `json:"textDay"`
		TextNight    string `json:"textNight"`
		TempMax      string `json:"tempMax"`
		TempMin      string `json:"tempMin"`
		WindDirDay   string `json:"windDirDay"`
		WindScaleDay string `json:"windScaleDay"`
	} `json:"daily"`
}

func parseFloat(value string) float64 {
	number, _ := strconv.ParseFloat(value, 64)
	return number
}

func formatWind(direction string, scale string) string {
	direction = strings.TrimSpace(direction)
	scale = strings.TrimSpace(scale)
	if direction == "" {
		return scale
	}
	if scale == "" {
		return direction
	}
	return direction + " " + scale + "级"
}
