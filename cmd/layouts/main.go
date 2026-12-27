// Command layouts shows the five pane layouts, with themes, overlays, density,
// corners and resizing.
package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/allisonhere/tideui"
	"github.com/allisonhere/tideui/cmd/internal/launch"
)

// layouts are in the order of the tideui.LayoutMode values.
var layouts = []string{"Stacked right", "Three columns", "Sidebar only", "Tabs", "Floating"}

var tasks = []string{
	"Extract UI toolkit", "Write tests", "Add scroll support", "Theme picker", "Publish module",
	"Write README", "Add examples", "Tag release", "Announce", "Update docs",
}

var messages = []tideui.Block{
	{Header: "alice", Meta: "09:41", Body: "The UI toolkit is looking great. Themes and layouts are working perfectly."},
	{Header: "bob", Meta: "09:43", Body: "Agreed. Multi-line blocks keep threads like this one easy to read."},
	{Header: "alice", Meta: "09:45", Body: "Does it handle scrolling? Long threads should scroll on their own."},
	{Header: "bob", Meta: "09:46", Body: "Yes. Move down this pane and it follows. The app owns the position, not the library."},
	{Header: "alice", Meta: "09:48", Body: "Nice. And density?"},
	{Header: "bob", Meta: "09:49", Body: "Press d for compact or comfortable spacing. Both work for blocks."},
	{Header: "alice", Meta: "09:51", Body: "What about the floating and tabbed layouts?"},
	{Header: "bob", Meta: "09:52", Body: "Press 1 to 5 to see each one. Tabs show one pane at a time."},
}

const floatRatio = 0.45

type model struct {
	width, height int
	focus         int
	task, message int // the selected row of panes 1 and 2
	theme         tideui.Theme
	picker        tideui.ThemePicker
	density       tideui.Density
	corners       tideui.PaneCorners
	mode          tideui.LayoutMode // also the selected row of pane 0
	overlay       bool
	sidebarRatio  tideui.PaneRatio
	upperRatio    tideui.PaneRatio
}

func newModel() model {
	theme := launch.Theme(tideui.BuiltinThemes)
	return model{
		theme:        theme,
		picker:       tideui.NewThemePicker(tideui.ThemePickerOptions{InitialTheme: theme.Name}),
		density:      tideui.Compact,
		corners:      tideui.RoundCorners,
		mode:         tideui.StackedRight,
		sidebarRatio: tideui.NewPaneRatio(tideui.PaneRatioOptions{Initial: 0.30, Min: 0.15, Max: 0.5}),
		upperRatio:   tideui.NewPaneRatio(tideui.PaneRatioOptions{Initial: 0.45, Min: 0.2, Max: 0.75, Step: 0.05}),
	}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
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
		case m.overlay:
			m.overlay = key != "esc" && key != "o" && key != "enter"
		default:
			m.key(key)
		}
	}
	return m, nil
}

func (m *model) key(key string) {
	panes := m.panes()
	switch key {
	case "1", "2", "3", "4", "5":
		m.show(int(key[0] - '1'))
	case "tab", "right", "l":
		m.focus = (m.focus + 1) % panes
	case "shift+tab", "left", "h":
		m.focus = (m.focus + panes - 1) % panes
	case "down", "j":
		m.move(1)
	case "up", "k":
		m.move(-1)
	case "home", "g":
		m.move(-len(tasks))
	case "end", "G":
		m.move(len(tasks))
	case "shift+left":
		m.sidebarRatio.Shrink()
	case "shift+right":
		m.sidebarRatio.Grow()
	case "shift+up":
		m.upperRatio.Shrink()
	case "shift+down":
		m.upperRatio.Grow()
	case "d":
		if m.density == tideui.Compact {
			m.density = tideui.Comfortable
		} else {
			m.density = tideui.Compact
		}
	case "c":
		if m.corners == tideui.RoundCorners {
			m.corners = tideui.SquareCorners
		} else {
			m.corners = tideui.RoundCorners
		}
	case "o":
		m.overlay = true
	case "t":
		m.picker.Open(m.theme.Name)
	}
}

// show changes to a layout, keeping the focus on a pane it has.
func (m *model) show(layout int) {
	m.mode = tideui.LayoutMode(layout)
	m.focus = min(m.focus, m.panes()-1)
}

// panes is how many panes the layout shows.
func (m *model) panes() int {
	if m.mode == tideui.SidebarOnly {
		return 2
	}
	return 3
}

// move changes the selected row of the focused pane.
func (m *model) move(by int) {
	step := func(at, count int) int { return max(0, min(count-1, at+by)) }
	switch m.focus {
	case 0:
		m.show(step(int(m.mode), len(layouts)))
	case 1:
		m.task = step(m.task, len(tasks))
	case 2:
		m.message = step(m.message, len(messages))
	}
}

// size is the room for a pane's content in the current layout.
func (m model) size(pane int) (width, height int) {
	full := m.height - 1
	width, height = m.width, full
	side := int(float64(m.width) * m.sidebarRatio.Value())
	upper := int(float64(full) * m.upperRatio.Value())
	switch m.mode {
	case tideui.Tabbed:
		return max(1, width), max(1, full-1)
	case tideui.ThreeColumn:
		width = m.width / 3
	case tideui.Floating:
		side, upper = m.width-int(float64(m.width)*floatRatio), full/2
	}
	if m.mode != tideui.ThreeColumn {
		if pane == 0 {
			width = side
		} else {
			width = m.width - side
		}
	}
	if pane > 0 && (m.mode == tideui.StackedRight || m.mode == tideui.Floating) {
		if pane == 1 {
			height = upper
		} else {
			height = full - upper
		}
	}
	return max(1, width-2), max(1, height-3)
}

// pane joins rows into a pane, scrolled to keep the selected row in view.
func (m model) pane(index int, title string, rows []string, selected int) tideui.Pane {
	_, visible := m.size(index)
	line := lipgloss.Height(strings.Join(rows[:selected+1], "\n")) - 1
	content := strings.Join(rows, "\n")
	return tideui.Pane{
		Title: title, Content: content, Focused: m.focus == index,
		ScrollOffset: max(0, min(line-visible/2, lipgloss.Height(content)-visible)),
	}
}

func (m model) View() string {
	if m.width == 0 {
		return ""
	}
	r := tideui.NewRenderer(m.theme, tideui.StyleOptions{Density: m.density, PaneCorners: m.corners})

	var list []string
	width, _ := m.size(0)
	for i, name := range layouts {
		list = append(list, r.RenderRow(tideui.Row{Prefix: fmt.Sprintf(" %d  ", i+1), Text: name, Selected: i == int(m.mode)}, width))
	}
	list = append(list, "")
	for _, option := range []string{" d  " + string(m.density), " c  " + string(m.corners) + " corners", " o  overlay", " shift+arrows resize"} {
		list = append(list, r.RenderRow(tideui.Row{Text: option, Muted: true}, width))
	}

	var todo []string
	width, _ = m.size(1)
	for i, task := range tasks {
		todo = append(todo, r.RenderRow(tideui.Row{Prefix: " * ", Text: task, Selected: i == m.task && m.focus == 1}, width))
	}

	var thread []string
	width, _ = m.size(2)
	for i, message := range messages {
		message.Prefix, message.Selected = " ● ", i == m.message && m.focus == 2
		thread = append(thread, r.RenderBlock(message, width))
	}

	var modal *tideui.Overlay
	if m.picker.Opened() {
		overlay := m.picker.SoftModal(r, min(46, m.width-4), m.height, "layouts")
		modal = &overlay
	} else if m.overlay {
		modal = &tideui.Overlay{
			Visible: true,
			Title:   "OVERLAY",
			Content: "The library draws this overlay.\nThe application decides when it is open.",
			Footer:  "esc close",
			Width:   min(52, m.width-4),
		}
	}
	return r.Render(tideui.Layout{
		Width: m.width, Height: m.height, Mode: m.mode,
		SidebarRatio:    m.sidebarRatio.Value(),
		UpperRightRatio: m.upperRatio.Value(),
		FloatWidthRatio: floatRatio,
		Panes: [3]tideui.Pane{
			m.pane(0, "Layouts", list, int(m.mode)),
			m.pane(1, "Tasks", todo, m.task),
			m.pane(2, "Messages", thread, m.message),
		},
		Status: &tideui.StatusBar{
			Left:  layouts[m.mode],
			Right: "1-5 layout  tab pane  arrows move  t theme  " + launch.QuitHint(),
		},
		Modal: modal,
	})
}

func main() {
	if _, err := tea.NewProgram(newModel(), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
