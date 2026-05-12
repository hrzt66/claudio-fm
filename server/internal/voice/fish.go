package voice

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultFishBaseURL = "https://api.fish.audio"
const defaultFishModel = "s2-pro"

type Audio struct {
	Bytes       []byte
	ContentType string
}

type FishConfig struct {
	APIKey      string
	BaseURL     string
	Model       string
	ReferenceID string
	Timeout     time.Duration
	Client      *http.Client
}

type FishClient struct {
	apiKey      string
	baseURL     string
	model       string
	referenceID string
	client      *http.Client
}

func NewFishClient(config FishConfig) *FishClient {
	baseURL := strings.TrimRight(config.BaseURL, "/")
	if baseURL == "" {
		baseURL = defaultFishBaseURL
	}
	model := config.Model
	if model == "" {
		model = defaultFishModel
	}
	client := config.Client
	if client == nil {
		timeout := config.Timeout
		if timeout == 0 {
			timeout = 240 * time.Second
		}
		client = &http.Client{Timeout: timeout}
	}
	return &FishClient{
		apiKey:      config.APIKey,
		baseURL:     baseURL,
		model:       model,
		referenceID: config.ReferenceID,
		client:      client,
	}
}

func (c *FishClient) Synthesize(ctx context.Context, text string) (Audio, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Audio{}, errors.New("tts text is empty")
	}
	if strings.TrimSpace(c.apiKey) == "" {
		return Audio{}, errors.New("fish audio api key is empty")
	}

	payload := map[string]any{
		"text":   text,
		"format": "mp3",
	}
	if c.referenceID != "" {
		payload["reference_id"] = c.referenceID
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return Audio{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/tts", bytes.NewReader(body))
	if err != nil {
		return Audio{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("model", c.model)

	resp, err := c.client.Do(req)
	if err != nil {
		return Audio{}, err
	}
	defer resp.Body.Close()

	audioBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return Audio{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Audio{}, fmt.Errorf("fish audio request failed: %s: %s", resp.Status, strings.TrimSpace(string(audioBytes)))
	}
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "audio/mpeg"
	}
	return Audio{Bytes: audioBytes, ContentType: contentType}, nil
}
