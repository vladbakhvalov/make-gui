package tui

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
)

const favoritesFileName = ".make-menu.json"

type FavoritesStore interface {
	Load(workingDir string) (map[string]struct{}, error)
	Save(workingDir string, favorites map[string]struct{}) error
}

type fileFavoritesStore struct{}

func NewFileFavoritesStore() FavoritesStore {
	return fileFavoritesStore{}
}

type favoritesFile struct {
	Favorites []string `json:"favorites"`
}

func (s fileFavoritesStore) Load(workingDir string) (map[string]struct{}, error) {
	path := favoritesFilePath(workingDir)
	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return map[string]struct{}{}, nil
		}
		return nil, err
	}

	var payload favoritesFile
	if err := json.Unmarshal(content, &payload); err != nil {
		return nil, err
	}

	set := make(map[string]struct{}, len(payload.Favorites))
	for _, item := range payload.Favorites {
		if item == "" {
			continue
		}
		set[item] = struct{}{}
	}

	return set, nil
}

func (s fileFavoritesStore) Save(workingDir string, favorites map[string]struct{}) error {
	path := favoritesFilePath(workingDir)

	items := make([]string, 0, len(favorites))
	for target := range favorites {
		items = append(items, target)
	}
	sort.Strings(items)

	payload := favoritesFile{Favorites: items}
	bytes, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}

	bytes = append(bytes, '\n')
	return os.WriteFile(path, bytes, 0o644)
}

func favoritesFilePath(workingDir string) string {
	base := workingDir
	if base == "" {
		base = "."
	}
	return filepath.Join(base, favoritesFileName)
}
