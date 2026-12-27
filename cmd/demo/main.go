// Command demo opens the other demos from one list. Each demo is a program of
// its own, which the launcher builds and hands the terminal to until it quits.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/allisonhere/tideui"
	"github.com/allisonhere/tideui/cmd/internal/launch"
	"github.com/allisonhere/tideui/spinners"
)

type demo struct {
	title, about, command string
}

var demos = []demo{
	{"Layouts", "The five ways to arrange panes, with overlays, density, corners and resizing.", "layouts"},
	{"Spinners", fmt.Sprintf("Every spinner, moving: %d for progress and %d for waiting.",
		len(spinners.Progress), len(spinners.Waiting)), "spinners"},
	{"Motion", "Waves, springs, particles, a live dashboard and an FTP graph gallery.", "tidemotion-lab"},
}

const sidebarW = 28

type (
	builtMsg struct {
		path string
		err  error
	}
	closedMsg struct{ err error }
)

type model struct {
	width, height int
	cursor        int
	building      bool
	err           error
	dir           string // where the built demos go
	spinner       spinner.Model
	theme         tideui.Theme
	picker        tideui.ThemePicker
}

func newModel(dir string) model {
	return model{dir: dir, theme: tideui.BuiltinThemes[0], spinner: spinner.New(spinner.WithSpinner(spinners.Compiling))}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case spinner.TickMsg:
		if m.building {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}
	case builtMsg:
		m.building, m.err = false, msg.err
		if msg.err == nil {
			run := exec.Command(msg.path)
			run.Env = launch.Env(m.theme)
			return m, tea.ExecProcess(run, func(err error) tea.Msg { return closedMsg{err} })
		}
	case closedMsg:
		m.err = msg.err
	case tea.KeyMsg:
		key := msg.String()
		switch {
		case key == "ctrl+c":
			return m, tea.Quit
		case m.picker.Opened():
			m.picker.Update(msg)
			m.theme = m.picker.PreviewTheme()
		case key == "q":
			return m, tea.Quit
		case !m.building:
			return m.key(key)
		}
	}
	return m, nil
}

func (m model) key(key string) (tea.Model, tea.Cmd) {
	move := func(to int) { m.cursor, m.err = max(0, min(len(demos)-1, to)), nil }
	switch key {
	case "1", "2", "3":
		move(int(key[0] - '1'))
		return m.open()
	case "enter":
		return m.open()
	case "up", "k":
		move(m.cursor - 1)
	case "down", "j":
		move(m.cursor + 1)
	case "tab":
		move((m.cursor + 1) % len(demos))
	case "shift+tab":
		move((m.cursor + len(demos) - 1) % len(demos))
	case "home", "g":
		move(0)
	case "end", "G":
		move(len(demos) - 1)
	case "t":
		m.picker.Open(m.theme.Name)
	}
	return m, nil
}

// open builds the selected demo. It starts when builtMsg arrives.
func (m model) open() (tea.Model, tea.Cmd) {
	m.building, m.err = true, nil
	command := demos[m.cursor].command
	path := filepath.Join(m.dir, command)
	return m, tea.Batch(m.spinner.Tick, func() tea.Msg {
		out, err := exec.Command("go", "build", "-o", path, "github.com/allisonhere/tideui/cmd/"+command).CombinedOutput()
		if err != nil {
			err = errors.New(strings.TrimSpace(string(out) + "\n" + err.Error()))
		}
		return builtMsg{path, err}
	})
}

func (m model) View() string {
	if m.width == 0 {
		return ""
	}
	r := tideui.NewRenderer(m.theme, tideui.StyleOptions{PaneCorners: tideui.RoundCorners})
	width := min(sidebarW, m.width/2)
	var list []string
	for i, d := range demos {
		list = append(list, r.RenderRow(tideui.Row{Prefix: fmt.Sprintf(" %d  ", i+1), Text: d.title, Selected: i == m.cursor}, max(1, width-2)))
	}

	d := demos[m.cursor]
	accent := lipgloss.NewStyle().Foreground(m.theme.LinkColor())
	about := d.about + "\n\n"
	switch {
	case m.building && m.theme.UsesASCII(): // the spinner is not ASCII
		about += "Opening"
	case m.building:
		about += accent.Render(m.spinner.View()) + "  Opening"
	case m.err != nil:
		about += lipgloss.NewStyle().Foreground(m.theme.ErrorColor()).Render("Could not open it") + "\n\n" + m.err.Error()
	default:
		about += "Press " + accent.Render("enter") + " to open it, and " + accent.Render("q") + " to come back."
	}
	layout := tideui.Layout{
		Width: m.width, Height: m.height, Mode: tideui.SidebarOnly,
		// Half a cell more than the width wanted, as the renderer rounds down.
		SidebarRatio: (float64(width) + .5) / float64(m.width),
		Panes: [3]tideui.Pane{
			{Title: "TideUI demos", Content: strings.Join(list, "\n"), Focused: true},
			{Title: d.title, Content: lipgloss.NewStyle().Padding(1, 2).Width(max(1, m.width-width-2)).Render(about)},
		},
		Status: &tideui.StatusBar{Right: "1-3 open  arrows move  enter open  t theme  q quit"},
	}
	if m.picker.Opened() {
		modal := m.picker.SoftModal(r, min(46, m.width-4), m.height, "demos")
		layout.Modal = &modal
	}
	return r.Render(layout)
}

func start() error {
	dir, err := os.MkdirTemp("", "tideui-demo-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	_, err = tea.NewProgram(newModel(dir), tea.WithAltScreen()).Run()
	return err
}

func main() {
	if err := start(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
