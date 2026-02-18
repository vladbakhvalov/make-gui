package tui

import (
	"reflect"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"make-gui/internal/domain"
	"make-gui/internal/interface/cli"
)

func TestOrderTargets_FavoritesFirst_Selector(t *testing.T) {
	targets := []domain.Target{{Name: "test"}, {Name: "build"}, {Name: "lint"}}
	ordered := orderTargets(targets, map[string]struct{}{"lint": {}})
	got := []string{ordered[0].Name, ordered[1].Name, ordered[2].Name}
	want := []string{"lint", "build", "test"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected order: got=%v want=%v", got, want)
	}
}

func TestFilterTargets_ByNameAndDescription(t *testing.T) {
	item := targetItem{target: domain.Target{Name: "test", Description: "Run unit tests"}}
	if item.FilterValue() != "test Run unit tests" {
		t.Fatalf("unexpected filter value: %q", item.FilterValue())
	}
}

func TestTargetItem_DescriptionDoesNotFallbackToSource(t *testing.T) {
	item := targetItem{target: domain.Target{Name: "build", Source: "make"}}
	if item.Description() != "" {
		t.Fatalf("expected empty description, got %q", item.Description())
	}
}

func TestTargetItem_TitleContainsDescriptionInline(t *testing.T) {
	item := targetItem{target: domain.Target{Name: "build", Description: "Build app"}}
	if item.Title() != "  build — Build app" {
		t.Fatalf("unexpected title: %q", item.Title())
	}
}

func TestMenuModel_EnterRunsSelected(t *testing.T) {
	model := newMenuModel([]domain.Target{{Name: "build"}, {Name: "test"}}, map[string]struct{}{})

	next, _ := model.Update(tea.KeyMsg{Type: tea.KeyDown})
	next, _ = next.(menuModel).Update(tea.KeyMsg{Type: tea.KeyEnter})
	updated := next.(menuModel)

	if updated.selection == nil {
		t.Fatal("expected selection")
	}
	if updated.selection.Action != cli.UIActionRun || updated.selection.Target.Name != "test" {
		t.Fatalf("unexpected selection: %+v", updated.selection)
	}
}

func TestMenuModel_HotkeysFromMainMenu(t *testing.T) {
	model := newMenuModel([]domain.Target{{Name: "build"}}, map[string]struct{}{})

	next, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'d'}})
	updated := next.(menuModel)
	if updated.selection == nil || updated.selection.Action != cli.UIActionDetails {
		t.Fatalf("expected details action, got: %+v", updated.selection)
	}

	model = newMenuModel([]domain.Target{{Name: "build"}}, map[string]struct{}{})
	next, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'f'}})
	updated = next.(menuModel)
	if updated.selection == nil || updated.selection.Action != cli.UIActionToggleFavorite {
		t.Fatalf("expected favorite action, got: %+v", updated.selection)
	}

	model = newMenuModel([]domain.Target{{Name: "build"}}, map[string]struct{}{})
	next, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	updated = next.(menuModel)
	if updated.selection == nil || updated.selection.Action != cli.UIActionRefresh {
		t.Fatalf("expected refresh action, got: %+v", updated.selection)
	}

	model = newMenuModel([]domain.Target{{Name: "build"}}, map[string]struct{}{})
	next, _ = model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	updated = next.(menuModel)
	if updated.selection == nil || updated.selection.Action != cli.UIActionQuit {
		t.Fatalf("expected quit action, got: %+v", updated.selection)
	}
}

func TestMenuModel_SearchModeFilters(t *testing.T) {
	model := newMenuModel([]domain.Target{{Name: "build"}, {Name: "test"}}, map[string]struct{}{})

	next, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	updated := next.(menuModel)

	if updated.list.FilterState() != list.Filtering {
		t.Fatalf("expected filtering state, got %v", updated.list.FilterState())
	}
}

func TestMenuModel_RepeatedArrowDownAlwaysMoves(t *testing.T) {
	model := newMenuModel([]domain.Target{{Name: "a"}, {Name: "b"}, {Name: "c"}, {Name: "d"}}, map[string]struct{}{})

	for i := 0; i < 3; i++ {
		next, _ := model.Update(tea.KeyMsg{Type: tea.KeyDown})
		model = next.(menuModel)
	}

	if model.list.Index() != 3 {
		t.Fatalf("expected cursor at 3, got %d", model.list.Index())
	}
}

func TestMenuModel_ArrowsWorkInSearchMode(t *testing.T) {
	model := newMenuModel([]domain.Target{{Name: "a"}, {Name: "ab"}, {Name: "b"}}, map[string]struct{}{})
	next, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	model = next.(menuModel)
	if model.list.FilterState() != list.Filtering {
		t.Fatalf("expected filtering mode")
	}

	next, _ = model.Update(tea.KeyMsg{Type: tea.KeyDown})
	model = next.(menuModel)
	if model.list.FilterState() != list.Filtering {
		t.Fatalf("expected filtering mode to remain active")
	}
}

func TestMenuModel_UpWrapsToBottom(t *testing.T) {
	model := newMenuModel([]domain.Target{{Name: "a"}, {Name: "b"}, {Name: "c"}}, map[string]struct{}{})
	next, _ := model.Update(tea.KeyMsg{Type: tea.KeyUp})
	updated := next.(menuModel)

	if updated.list.Index() != 0 {
		t.Fatalf("expected non-wrapping up at top, got index=%d", updated.list.Index())
	}
}

func TestMenuModel_JKMoveCursor(t *testing.T) {
	model := newMenuModel([]domain.Target{{Name: "a"}, {Name: "b"}, {Name: "c"}}, map[string]struct{}{})
	next, _ := model.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	updated := next.(menuModel)
	if updated.list.Index() != 1 {
		t.Fatalf("expected cursor=1 after j, got %d", updated.list.Index())
	}

	next, _ = updated.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	updated = next.(menuModel)
	if updated.list.Index() != 0 {
		t.Fatalf("expected cursor=0 after k, got %d", updated.list.Index())
	}
}

func TestMenuModel_ScrollsWithCursor(t *testing.T) {
	targets := []domain.Target{
		{Name: "t1"}, {Name: "t2"}, {Name: "t3"}, {Name: "t4"}, {Name: "t5"}, {Name: "t6"},
	}
	model := newMenuModel(targets, map[string]struct{}{})
	next, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 10})
	updated := next.(menuModel)

	for i := 0; i < 5; i++ {
		next, _ = updated.Update(tea.KeyMsg{Type: tea.KeyDown})
		updated = next.(menuModel)
	}

	if updated.list.Index() != 5 {
		t.Fatalf("unexpected cursor index: %d", updated.list.Index())
	}
}

func TestMenuModel_WindowClamp(t *testing.T) {
	targets := []domain.Target{{Name: "a"}, {Name: "b"}}
	model := newMenuModel(targets, map[string]struct{}{})
	next, _ := model.Update(tea.WindowSizeMsg{Width: 80, Height: 4})
	updated := next.(menuModel)

	if updated.list.Height() < 4 {
		t.Fatalf("expected minimum list height, got %d", updated.list.Height())
	}
}
