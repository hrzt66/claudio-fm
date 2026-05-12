package voice

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

type Synthesizer interface {
	Synthesize(ctx context.Context, text string) (Audio, error)
}

type CachedAudio struct {
	URL         string `json:"url"`
	ContentType string `json:"contentType"`
}

type CacheSynthesizer struct {
	synthesizer Synthesizer
	dir         string
	urlPrefix   string
}

func NewCacheSynthesizer(synthesizer Synthesizer, dir string, urlPrefix string) *CacheSynthesizer {
	return &CacheSynthesizer{
		synthesizer: synthesizer,
		dir:         dir,
		urlPrefix:   strings.TrimRight(urlPrefix, "/"),
	}
}

func (c *CacheSynthesizer) SynthesizeURL(ctx context.Context, text string) (CachedAudio, error) {
	if c.synthesizer == nil {
		return CachedAudio{}, errors.New("tts synthesizer is not configured")
	}
	text = strings.TrimSpace(text)
	if text == "" {
		return CachedAudio{}, errors.New("tts text is empty")
	}
	if err := os.MkdirAll(c.dir, 0o755); err != nil {
		return CachedAudio{}, err
	}

	fileName := hashText(text) + ".mp3"
	filePath := filepath.Join(c.dir, fileName)
	if _, err := os.Stat(filePath); err == nil {
		return CachedAudio{URL: c.urlPrefix + "/" + fileName, ContentType: "audio/mpeg"}, nil
	}

	audio, err := c.synthesizer.Synthesize(ctx, text)
	if err != nil {
		return CachedAudio{}, err
	}
	if err := os.WriteFile(filePath, audio.Bytes, 0o644); err != nil {
		return CachedAudio{}, err
	}
	return CachedAudio{URL: c.urlPrefix + "/" + fileName, ContentType: audio.ContentType}, nil
}

func hashText(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}
