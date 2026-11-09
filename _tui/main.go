package main

import (
	"fmt"
	"io"
	"os"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type item struct {
	name   string
	status Status
}

func (i item) FilterValue() string { return i.name }

type itemDelegate struct{}

func (d itemDelegate) Height() int                             { return 1 }
func (d itemDelegate) Spacing() int                            { return 0 }
func (d itemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(item)
	if !ok {
		return
	}
	str := i.status.Emoji() + " " + i.name
	if index == m.Index() {
		fmt.Fprint(w, selectedItemStyle.Render("▶ "+str))
		return
	}
	fmt.Fprint(w, statusStyles[i.status].Render(str))
}

// action is a stow invocation bound to a key.
type action struct {
	flag  string
	label string
}

var actions = map[string]action{
	"i":     {"-Sn", "preview stow"},
	"enter": {"-Sn", "preview stow"},
	"p":     {"-Sn", "preview stow"},
	"a":     {"-S", "stow"},
	"d":     {"-Dn", "preview remove"},
	"x":     {"-D", "remove"},
	"r":     {"-R", "restow"},
	"R":     {"-Rn", "preview restow"},
}

// Previews (dry-run): i/⏎ stow, d remove, R restow.
const helpText = "a stow • x remove • r restow • i/⏎ d R preview • ^u/^d scroll • / filter • esc close • q quit"

type stowFinishedMsg struct {
	name   string
	output string
}

type model struct {
	list     list.Model
	output   viewport.Model
	choice   string // package shown in the output panel ("" = panel closed)
	title    string
	text     string // raw stow output, re-wrapped on resize
	running  bool
	quitting bool
	width    int
	height   int
}

func newModel(items []list.Item) model {
	l := list.New(items, itemDelegate{}, 40, 24)
	l.Title = "⭐ Arquivos Ponto"
	l.SetShowHelp(false)
	l.Styles.Title = titleStyle
	l.Styles.PaginationStyle = paginationStyle
	return model{list: l, output: viewport.New(0, 0)}
}

func (m model) Init() tea.Cmd { return nil }

// layout sizes the list and the output panel to fit the terminal exactly,
// so long stow output scrolls inside the panel instead of overflowing.
func (m *model) layout() {
	if m.width == 0 {
		return
	}
	frameW, frameH := borderStyle.GetFrameSize()
	bodyH := max(m.height-1-frameH, 3) // 1 line for help

	if m.choice == "" {
		m.list.SetSize(max(m.width-frameW, 20), bodyH)
		return
	}

	listW := min(30, (m.width-2*frameW)/2)
	m.list.SetSize(listW, bodyH)

	m.output.Width = max(m.width-listW-2*frameW, 10)
	m.output.Height = max(bodyH-2, 1) // title + blank line
	m.output.SetContent(lipgloss.NewStyle().Width(m.output.Width).Render(m.text))
}

func (m *model) refreshStatus(name string) tea.Cmd {
	for i, li := range m.list.Items() {
		if it, ok := li.(item); ok && it.name == name {
			it.status = CalculateStatus(name)
			return m.list.SetItem(i, it)
		}
	}
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout()
		return m, nil

	case stowFinishedMsg:
		m.running = false
		m.text = msg.output
		m.layout()
		m.output.GotoTop()
		return m, m.refreshStatus(msg.name)

	case tea.KeyMsg:
		if m.list.FilterState() == list.Filtering {
			break
		}
		key := msg.String()
		switch key {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "esc":
			if m.choice != "" {
				m.choice = ""
				m.layout()
				return m, nil
			}
		case "ctrl+d":
			m.output.HalfPageDown()
			return m, nil
		case "ctrl+u":
			m.output.HalfPageUp()
			return m, nil
		}
		if act, ok := actions[key]; ok {
			return m.startStow(act)
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) startStow(act action) (tea.Model, tea.Cmd) {
	it, ok := m.list.SelectedItem().(item)
	if !ok || m.running {
		return m, nil
	}
	m.running = true
	m.choice = it.name
	m.title = fmt.Sprintf("%s — %s", it.name, act.label)
	m.text = act.label + "..."
	m.layout()
	return m, func() tea.Msg {
		return stowFinishedMsg{name: it.name, output: runStow(act.flag, it.name)}
	}
}

func (m model) View() string {
	if m.quitting {
		return quitTextStyle.Render("👋 Até mais")
	}
	if m.width == 0 {
		return ""
	}
	body := borderStyle.Render(lipgloss.NewStyle().Width(m.list.Width()).MaxWidth(m.list.Width()).Render(m.list.View()))
	if m.choice != "" {
		panel := lipgloss.JoinVertical(lipgloss.Left,
			outputTitleStyle.MaxWidth(m.output.Width).Render(m.title),
			"",
			outputTextStyle.Render(m.output.View()))
		body = lipgloss.JoinHorizontal(lipgloss.Top, body, borderStyle.Render(panel))
	}
	help := keyHelpStyle.MaxWidth(m.width).Render(helpText)
	return lipgloss.JoinVertical(lipgloss.Left, body, help)
}

func main() {
	if !stowAvailable {
		fmt.Println("Error: GNU Stow is not installed or not in PATH.")
		fmt.Println("Please install stow: sudo apt install stow  (or equivalent for your distro)")
		os.Exit(1)
	}

	if os.Getenv("HELP_DEBUG") != "" {
		f, err := tea.LogToFile("debug.log", "debug")
		if err != nil {
			fmt.Println("Couldn't open a file for logging:", err)
			os.Exit(1)
		}
		defer f.Close()
	}

	var items []list.Item
	for _, tool := range ListArquivosPontoTools() {
		items = append(items, item{name: tool, status: CalculateStatus(tool)})
	}

	if _, err := tea.NewProgram(newModel(items), tea.WithAltScreen()).Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
