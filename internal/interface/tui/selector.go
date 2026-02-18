package tui

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"make-gui/internal/domain"
	"make-gui/internal/interface/cli"
)

type Selector struct {
	out       io.Writer
	in        io.Reader
	favorites FavoritesStore
}

func NewSelector() Selector {
	return Selector{
		out:       os.Stdout,
		in:        os.Stdin,
		favorites: NewFileFavoritesStore(),
	}
}

func (s Selector) SelectTarget(targets []domain.Target, workingDir string) (cli.UISelection, error) {
	if len(targets) == 0 {
		return cli.UISelection{}, errors.New("no targets found")
	}

	favoriteSet, err := s.favorites.Load(workingDir)
	if err != nil {
		return cli.UISelection{}, fmt.Errorf("load favorites: %w", err)
	}

	orderedTargets := orderTargets(targets, favoriteSet)

	model := newMenuModel(orderedTargets, favoriteSet)
	program := tea.NewProgram(model, tea.WithInput(s.in), tea.WithOutput(s.out), tea.WithAltScreen())

	finalModel, err := program.Run()
	if err != nil {
		return cli.UISelection{}, fmt.Errorf("interactive selection failed: %w", err)
	}

	menu, ok := finalModel.(menuModel)
	if !ok {
		return cli.UISelection{}, errors.New("unexpected menu model type")
	}
	if menu.selection == nil {
		return cli.UISelection{Action: cli.UIActionQuit}, nil
	}

	return *menu.selection, nil
}

func (s Selector) ToggleFavorite(workingDir, target string) error {
	favoriteSet, err := s.favorites.Load(workingDir)
	if err != nil {
		return fmt.Errorf("load favorites: %w", err)
	}

	if _, ok := favoriteSet[target]; ok {
		delete(favoriteSet, target)
	} else {
		favoriteSet[target] = struct{}{}
	}

	if err := s.favorites.Save(workingDir, favoriteSet); err != nil {
		return fmt.Errorf("save favorites: %w", err)
	}

	return nil
}

func (s Selector) ShowTargetDetails(target domain.Target, runCommand string) {
	fmt.Fprintln(s.out, "--- details ---")
	fmt.Fprintf(s.out, "target: %s\n", target.Name)
	if strings.TrimSpace(target.Description) != "" {
		fmt.Fprintf(s.out, "description: %s\n", target.Description)
	}
	if strings.TrimSpace(target.Source) != "" {
		fmt.Fprintf(s.out, "source: %s\n", target.Source)
	}
	fmt.Fprintf(s.out, "command: %s\n", runCommand)
	fmt.Fprintln(s.out, "press Enter to return...")
	_, _ = bufio.NewReader(s.in).ReadString('\n')
}

func (s Selector) ShowRunning(target string) {
	fmt.Fprintf(s.out, "running target: %s...\n", target)
}

func (s Selector) AppendLog(stream domain.OutputStream, line string) {
	if strings.TrimSpace(line) == "" {
		return
	}
	fmt.Fprintf(s.out, "[%s] %s\n", stream, line)
}

func (s Selector) ShowCompleted(status string, exitCode int) {
	fmt.Fprintf(s.out, "status: %s\n", status)
	fmt.Fprintf(s.out, "exit code: %d\n", exitCode)
}

func orderTargets(targets []domain.Target, favorites map[string]struct{}) []domain.Target {
	ordered := make([]domain.Target, len(targets))
	copy(ordered, targets)

	sort.SliceStable(ordered, func(i, j int) bool {
		_, fi := favorites[ordered[i].Name]
		_, fj := favorites[ordered[j].Name]
		if fi != fj {
			return fi
		}
		return ordered[i].Name < ordered[j].Name
	})

	return ordered
}

type menuModel struct {
	list      list.Model
	selection *cli.UISelection
}

func newMenuModel(targets []domain.Target, favorites map[string]struct{}) menuModel {
	items := make([]list.Item, 0, len(targets))
	for _, target := range targets {
		_, isFavorite := favorites[target.Name]
		items = append(items, targetItem{target: target, favorite: isFavorite})
	}

	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = false

	lst := list.New(items, delegate, 0, 0)
	lst.Title = "Use the arrow keys to navigate: ↓ ↑ → ←  and / toggles search"
	lst.SetShowHelp(true)
	lst.SetShowStatusBar(true)
	lst.SetFilteringEnabled(true)
	lst.DisableQuitKeybindings()

	return menuModel{list: lst}
}

func (m menuModel) Init() tea.Cmd {
	return nil
}

func (m menuModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch keyMsg := msg.(type) {
	case tea.WindowSizeMsg:
		height := keyMsg.Height - 2
		if height < 4 {
			height = 4
		}
		m.list.SetSize(keyMsg.Width, height)
		return m, nil
	case tea.KeyMsg:
		if keyMsg.Type == tea.KeyCtrlC {
			m.selection = &cli.UISelection{Action: cli.UIActionQuit}
			return m, tea.Quit
		}

		if m.list.FilterState() == list.Filtering {
			var cmd tea.Cmd
			m.list, cmd = m.list.Update(msg)
			return m, cmd
		}

		switch keyMsg.String() {
		case "q":
			m.selection = &cli.UISelection{Action: cli.UIActionQuit}
			return m, tea.Quit
		case "enter":
			target, ok := m.selectedTarget()
			if !ok {
				return m, nil
			}
			m.selection = &cli.UISelection{Action: cli.UIActionRun, Target: target}
			return m, tea.Quit
		case "d":
			target, ok := m.selectedTarget()
			if !ok {
				return m, nil
			}
			m.selection = &cli.UISelection{Action: cli.UIActionDetails, Target: target}
			return m, tea.Quit
		case "f":
			target, ok := m.selectedTarget()
			if !ok {
				return m, nil
			}
			m.selection = &cli.UISelection{Action: cli.UIActionToggleFavorite, Target: target}
			return m, tea.Quit
		case "r":
			target, ok := m.selectedTarget()
			if !ok {
				m.selection = &cli.UISelection{Action: cli.UIActionRefresh}
			} else {
				m.selection = &cli.UISelection{Action: cli.UIActionRefresh, Target: target}
			}
			return m, tea.Quit
		case "j":
			keyMsg = tea.KeyMsg{Type: tea.KeyDown}
		case "k":
			keyMsg = tea.KeyMsg{Type: tea.KeyUp}
		}

		var cmd tea.Cmd
		m.list, cmd = m.list.Update(keyMsg)
		return m, cmd
	}

	// Forward all other messages (filter matches, spinner ticks, etc.) to the list.
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m menuModel) View() string {
	var b strings.Builder
	b.WriteString(m.list.View())
	b.WriteString("\n")
	b.WriteString("Hotkeys: Enter run | d details | f favorite | r refresh | q quit")
	if m.list.FilterState() == list.Filtering {
		b.WriteString(" | Search mode: type text, Enter apply, Esc cancel")
	}

	return b.String()
}

func (m menuModel) selectedTarget() (domain.Target, bool) {
	if len(m.list.Items()) == 0 {
		return domain.Target{}, false
	}
	item, ok := m.list.SelectedItem().(targetItem)
	if !ok {
		return domain.Target{}, false
	}
	return item.target, true
}

type targetItem struct {
	target   domain.Target
	favorite bool
}

func (i targetItem) Title() string {
	prefix := "  "
	if i.favorite {
		prefix = "★ "
	}
	title := prefix + i.target.Name
	if strings.TrimSpace(i.target.Description) != "" {
		title += " — " + i.target.Description
	}
	return title
}

func (i targetItem) Description() string {
	return ""
}

func (i targetItem) FilterValue() string {
	return i.target.Name + " " + i.target.Description
}
