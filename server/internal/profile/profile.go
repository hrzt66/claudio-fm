package profile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"claudio-fm/server/internal/contracts"
)

func Load(root string) (contracts.Profile, error) {
	summary, err := readTrimmed(filepath.Join(root, "taste.md"))
	if err != nil {
		return contracts.Profile{}, err
	}
	routines, err := readTrimmed(filepath.Join(root, "routines.md"))
	if err != nil {
		return contracts.Profile{}, err
	}
	moodRules, err := readTrimmed(filepath.Join(root, "mood-rules.md"))
	if err != nil {
		return contracts.Profile{}, err
	}
	playlists, err := readPlaylists(filepath.Join(root, "playlists.json"))
	if err != nil {
		return contracts.Profile{}, err
	}

	return contracts.Profile{
		Summary:   summary,
		Routines:  routines,
		MoodRules: moodRules,
		Playlists: playlists,
	}, nil
}

func readTrimmed(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func readPlaylists(path string) ([]contracts.Playlist, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var playlists []contracts.Playlist
	if err := json.Unmarshal(data, &playlists); err != nil {
		return nil, err
	}
	return playlists, nil
}
