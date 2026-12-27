// Command spinners shows every spinner in the spinners package moving at once,
// with the ones for progress apart from the ones for waiting.
package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/allisonhere/tideui"
	"github.com/allisonhere/tideui/cmd/internal/launch"
	"github.com/allisonhere/tideui/spinners"
)

const (
	step       = 100 * time.Millisecond // every spinner's speed is a multiple of this
	detailsW   = 28                     // width of the details pane, with its borders
	cellW      = 24                     // widest spinner, longest label and the gaps
	maxCols    = 3
	sideBySide = detailsW + cellW + 3 // narrower than this shows the list alone
)

// tickMsg carries the loop it belongs to, so a tick left over from before a
// pause cannot start a second loop.
type tickMsg int

type model struct {
	width, height int
	cursor        int
	elapsed       time.Duration
	loop          int
	paused        bool
	theme         tideui.Theme
	picker        tideui.ThemePicker
}

func newModel() model {
	// The frames are not ASCII, so leave out the theme that is.
	themes := slices.DeleteFunc(slices.Clone(tideui.BuiltinThemes), tideui.Theme.UsesASCII)
	theme := launch.Theme(themes)
	return model{
		theme:  theme,
		picker: tideui.NewThemePicker(tideui.ThemePickerOptions{Themes: themes, InitialTheme: theme.Name}),
	}
}

func (m model) tick() tea.Cmd {
	loop := m.loop
	return tea.Tick(step, func(time.Time) tea.Msg { return tickMsg(loop) })
}

func (m model) Init() tea.Cmd { return m.tick() }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tickMsg:
		if m.paused || int(msg) != m.loop {
			return m, nil
		}
		m.elapsed += step
		return m, m.tick()
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.picker.Opened() {
			m.picker.Update(msg)
			m.theme = m.picker.PreviewTheme()
			return m, nil
		}
		return m.key(msg.String())
	}
	return m, nil
}

func (m model) key(key string) (tea.Model, tea.Cmd) {
	last := len(spinners.All) - 1
	list, start := m.group()
	at, rows := m.cursor-start, m.rows(list)
	switch key {
	case "q":
		return m, tea.Quit
	case "1":
		m.cursor = 0
	case "2":
		m.cursor = len(spinners.Progress)
	case "up", "k":
		m.cursor = max(0, m.cursor-1)
	case "down", "j":
		m.cursor = min(last, m.cursor+1)
	case "left", "h":
		if at >= rows {
			m.cursor -= rows
		}
	case "right", "l":
		if end := len(list) - 1; at/rows < end/rows {
			m.cursor = start + min(end, at+rows)
		}
	case "tab", "shift+tab":
		if start == 0 {
			m.cursor = len(spinners.Progress)
		} else {
			m.cursor = 0
		}
	case "home", "g":
		m.cursor = 0
	case "end", "G":
		m.cursor = last
	case "t":
		m.picker.Open(m.theme.Name)
	case " ":
		m.paused = !m.paused
		m.loop++
		if !m.paused {
			return m, m.tick()
		}
	}
	return m, nil
}

// group is the list the cursor is in, and where that list starts in All.
func (m model) group() ([]spinners.Named, int) {
	if n := len(spinners.Progress); m.cursor >= n {
		return spinners.Waiting, n
	}
	return spinners.Progress, 0
}

// small is when there is only room for one list, with the other in a tab.
func (m model) small() bool { return m.width < sideBySide || m.height < 12 }

// listWidth is the room for a list, inside its borders if it has any.
func (m model) listWidth() int {
	if m.small() {
		return m.width
	}
	return m.width - detailsW - 3
}

func (m model) cols() int { return min(maxCols, max(1, m.listWidth()/cellW)) }

// rows is how many rows a list takes. It fills down, then across.
func (m model) rows(list []spinners.Named) int { return (len(list) + m.cols() - 1) / m.cols() }

func (m model) frame(s spinner.Spinner) string {
	return s.Frames[int(m.elapsed/s.FPS)%len(s.Frames)]
}

// goName is the spinner's name in Go code.
func goName(s spinners.Named) string {
	return "spinners." + strings.ToUpper(s.Name[:1]) + s.Name[1:]
}

// pane draws one list, scrolled to show the cursor if the cursor is in it.
func (m model) pane(r tideui.Renderer, title string, list []spinners.Named, start, visible int, airy bool) tideui.Pane {
	rows, at := m.rows(list), m.cursor-start
	focused := at >= 0 && at < len(list)
	width := min(cellW+8, m.listWidth()/m.cols())
	accent := lipgloss.NewStyle().Foreground(m.theme.LinkColor())
	lines := make([]string, rows)
	for i, s := range list {
		mark := fmt.Sprintf("%-4s", m.frame(s.Spinner))
		if i != at {
			mark = accent.Render(mark)
		}
		lines[i%rows] += r.RenderRow(tideui.Row{Prefix: " " + mark + "  ", Text: s.Label, Selected: i == at}, width)
	}
	p := tideui.Pane{Title: title, Hint: fmt.Sprint(len(list), " "), Focused: focused, Content: strings.Join(lines, "\n")}
	if airy {
		p.Content = "\n" + strings.Join(lines, "\n\n")
	} else if focused {
		p.ScrollOffset = max(0, min(at%rows-visible/2, rows-visible))
	}
	return p
}

// split shares the height between the two lists: how many lines the upper one
// gets, borders and title included, and whether there is room to space the rows.
func (m model) split(height int) (upper int, airy bool) {
	const chrome = 3
	p, w := m.rows(spinners.Progress), m.rows(spinners.Waiting)
	switch {
	case 2*(p+w)+2*chrome <= height:
		return 2*p + chrome, true
	case p+w+2*chrome <= height:
		return p + chrome, false
	}
	return chrome + max(1, (height-2*chrome)*p/(p+w)), false
}

// sidebar lists the two groups, then shows the chosen spinner in use, its
// frames, and how to use it.
func (m model) sidebar(r tideui.Renderer) string {
	s := spinners.All[m.cursor]
	now := m.frame(s.Spinner)
	accent := lipgloss.NewStyle().Foreground(m.theme.LinkColor())
	dim := lipgloss.NewStyle().Foreground(tideui.Legible(m.theme.Dimmed, m.theme.Bg, 4.5))
	mark := accent.Render(now)

	var strip []string // each different frame once, with the current one lit
	line, used := "", 0
	var seen []string
	for _, f := range s.Spinner.Frames {
		if slices.Contains(seen, f) {
			continue
		}
		seen = append(seen, f)
		w := lipgloss.Width(f) + 2
		if used+w > detailsW-3 {
			strip, line, used = append(strip, line), "", 0
		}
		cell := dim.Render(f)
		if f == now {
			cell = accent.Bold(true).Render(f)
		}
		line, used = line+" "+cell+" ", used+w
	}
	strip = append(strip, line)

	inProgress := m.cursor < len(spinners.Progress)
	out := []string{
		r.RenderRow(tideui.Row{Prefix: " 1  ", Text: "Progress", Selected: inProgress}, detailsW-2),
		r.RenderRow(tideui.Row{Prefix: " 2  ", Text: "Waiting", Selected: !inProgress}, detailsW-2),
		"",
		" " + mark + "  " + s.Label + "…",
		"",
		" " + s.Label + " " + mark,
		"",
		dim.Render(" Frames"),
	}
	out = append(out, strip...)
	return strings.Join(append(out,
		"",
		dim.Render(" In code"),
		" "+goName(s),
		"",
		dim.Render(" In settings"),
		" "+s.Name,
		"",
		dim.Render(fmt.Sprintf(" %d ms, %d wide", s.Spinner.FPS.Milliseconds(), lipgloss.Width(now))),
	), "\n")
}

func (m model) View() string {
	if m.width == 0 {
		return ""
	}
	r := tideui.NewRenderer(m.theme, tideui.StyleOptions{PaneCorners: tideui.RoundCorners})
	status := ""
	if m.paused {
		status = "paused"
	}
	layout := tideui.Layout{
		Width: m.width, Height: m.height,
		Status: &tideui.StatusBar{Left: status, Right: "1-2 group  arrows move  space pause  t theme  " + launch.QuitHint()},
	}
	both := func(upper, lower int, airy bool) (progress, waiting tideui.Pane) {
		return m.pane(r, "Progress", spinners.Progress, 0, upper, airy),
			m.pane(r, "Waiting", spinners.Waiting, len(spinners.Progress), lower, airy)
	}
	if m.small() {
		layout.Mode = tideui.Tabbed
		layout.Panes[0], layout.Panes[1] = both(m.height-2, m.height-2, false)
	} else {
		height := m.height - 1
		upper, airy := m.split(height)
		layout.Mode = tideui.StackedRight
		// Half a cell more than the size wanted, as the renderer rounds down.
		layout.SidebarRatio = (detailsW + .5) / float64(m.width)
		layout.UpperRightRatio = (float64(upper) + .5) / float64(height)
		layout.Panes[0] = tideui.Pane{Title: "Spinners", Content: m.sidebar(r)}
		layout.Panes[1], layout.Panes[2] = both(upper-3, height-upper-3, airy)
	}
	if m.picker.Opened() {
		modal := m.picker.SoftModal(r, min(46, m.width-4), m.height, "spinners")
		layout.Modal = &modal
	}
	return r.Render(layout)
}

func main() {
	if _, err := tea.NewProgram(newModel(), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
