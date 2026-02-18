package tui

import (
	"path/filepath"
	"reflect"
	"testing"

	"make-gui/internal/domain"
)

func TestFileFavoritesStore_SaveAndLoad(t *testing.T) {
	tmp := t.TempDir()
	store := NewFileFavoritesStore()

	set := map[string]struct{}{
		"build": {},
		"test":  {},
	}

	if err := store.Save(tmp, set); err != nil {
		t.Fatalf("save favorites: %v", err)
	}

	loaded, err := store.Load(tmp)
	if err != nil {
		t.Fatalf("load favorites: %v", err)
	}

	if !reflect.DeepEqual(loaded, set) {
		t.Fatalf("unexpected loaded favorites: got=%v want=%v", loaded, set)
	}
}

func TestFileFavoritesStore_LoadMissingFile(t *testing.T) {
	tmp := t.TempDir()
	store := NewFileFavoritesStore()

	loaded, err := store.Load(tmp)
	if err != nil {
		t.Fatalf("load favorites: %v", err)
	}
	if len(loaded) != 0 {
		t.Fatalf("expected empty favorites, got=%v", loaded)
	}
}

func TestOrderTargets_FavoritesFirst(t *testing.T) {
	targets := []domain.Target{
		{Name: "test"},
		{Name: "build"},
		{Name: "lint"},
	}

	favorites := map[string]struct{}{"lint": {}}
	ordered := orderTargets(targets, favorites)

	got := []string{ordered[0].Name, ordered[1].Name, ordered[2].Name}
	want := []string{"lint", "build", "test"}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected order: got=%v want=%v", got, want)
	}
}

func TestFavoritesFilePath(t *testing.T) {
	got := favoritesFilePath("/tmp/project")
	want := filepath.Join("/tmp/project", favoritesFileName)
	if got != want {
		t.Fatalf("unexpected path: got=%s want=%s", got, want)
	}
}
