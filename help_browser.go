package tideui

import (
	"fmt"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"strings"
)

// HelpEntry is one key or command, and what it does.
type HelpEntry struct{ Key, Description string }

// HelpSection is a category of entries in a HelpBrowser.
type HelpSection struct {
	Name    string
	Entries []HelpEntry
}

// HelpBrowser implements TideMail's category/content help navigation. The host
// supplies content and theme and owns opening, closing and global exit keys.
//
// Scrolling is bounded by the size Overlay was last drawn at. Width and Height
// are only consulted before the first draw.
type HelpBrowser struct {
	Width, Height    int
	Sections         []HelpSection
	Category, Scroll int
	Right, Searching bool
	Input            textinput.Model
	// drawn is shared by copies of the browser, so that Overlay, which a View
	// calls on a value, can tell the next Update what size it drew at.
	drawn *helpSize
}

type helpSize struct{ width, height int }

// NewHelpBrowser creates a browser for sections, in the order given.
func NewHelpBrowser(sections []HelpSection) HelpBrowser {
	in := textinput.New()
	in.Prompt = "/ "
	in.CharLimit = 200
	return HelpBrowser{Sections: sections, Input: in, drawn: &helpSize{}}
}

// Filtered returns the sections that match the search, or all of them without
// one. A section whose name matches keeps every entry; others keep only the
// entries that match.
func (h HelpBrowser) Filtered() []HelpSection {
	q := strings.ToLower(strings.TrimSpace(h.Input.Value()))
	if q == "" {
		return h.Sections
	}
	out := []HelpSection{}
	for _, s := range h.Sections {
		if strings.Contains(strings.ToLower(s.Name), q) {
			out = append(out, s)
			continue
		}
		entries := []HelpEntry{}
		for _, e := range s.Entries {
			if strings.Contains(strings.ToLower(e.Key+" "+e.Description), q) {
				entries = append(entries, e)
			}
		}
		if len(entries) > 0 {
			out = append(out, HelpSection{Name: s.Name, Entries: entries})
		}
	}
	return out
}

// Update returns close=true when esc/q/? dismisses the browser. Search input owns
// printable keys. Escape first clears a filter; Enter retains it for navigation.
func (h HelpBrowser) Update(msg tea.Msg) (HelpBrowser, tea.Cmd, bool) {
	k, ok := msg.(tea.KeyMsg)
	if !ok {
		return h, nil, false
	}
	if h.Searching {
		switch k.String() {
		case "esc":
			h.Searching = false
			h.Input.SetValue("")
			h.Input.Blur()
			h.Category = 0
			h.Scroll = 0
		case "enter":
			h.Searching = false
			h.Input.Blur()
		default:
			var cmd tea.Cmd
			h.Input, cmd = h.Input.Update(msg)
			h.Category = 0
			h.Scroll = 0
			return h, cmd, false
		}
		return h, nil, false
	}
	// A window that has grown since the last key can leave Scroll past the end,
	// where scrolling up would appear to do nothing.
	h.Scroll = min(h.Scroll, h.scrollLimit())
	switch k.String() {
	case "/":
		h.Searching = true
		return h, h.Input.Focus(), false
	case "esc":
		if h.Input.Value() != "" {
			h.Input.SetValue("")
			h.Category = 0
			h.Scroll = 0
		} else {
			return h, nil, true
		}
	case "q", "?":
		return h, nil, true
	case "left", "h", "shift+tab":
		h.Right = false
	case "right", "l", "tab", "enter":
		h.Right = true
	case "up", "k":
		if h.Right {
			h.Scroll = max(0, h.Scroll-1)
		} else {
			h.Category = max(0, h.Category-1)
			h.Scroll = 0
		}
	case "down", "j":
		if h.Right {
			h.Scroll = min(h.scrollLimit(), h.Scroll+1)
		} else {
			h.Category = min(max(0, len(h.Filtered())-1), h.Category+1)
			h.Scroll = 0
		}
	case "pgdown", "ctrl+f":
		h.Scroll = min(h.scrollLimit(), h.Scroll+10)
	case "pgup", "ctrl+b":
		h.Scroll = max(0, h.Scroll-10)
	case "home":
		if h.Right {
			h.Scroll = 0
		} else {
			h.Category = 0
			h.Scroll = 0
		}
	case "end":
		if h.Right {
			h.Scroll = h.scrollLimit()
		} else {
			h.Category = max(0, len(h.Filtered())-1)
			h.Scroll = 0
		}
	}
	return h, nil, false
}

// HelpGeometry follows TideMail's 104-column, 38-row maximum with a 24-column
// category list (18 in compact terminals), bounded for very small terminals.
func HelpGeometry(w, h int) (width, left, right, height int) {
	width = max(1, min(w-6, 104))
	left = 24
	if width < 70 {
		left = 18
	}
	left = min(left, max(1, width/3))
	right = max(1, width-left-1)
	height = max(1, min(h-4, 38)-4)
	return
}

// Overlay draws the browser as a modal for a terminal of the given size.
func (h HelpBrowser) Overlay(r Renderer, w, height int) Overlay {
	if h.drawn != nil {
		*h.drawn = helpSize{w, height}
	}
	width, left, right, rows := HelpGeometry(w, height)
	sections := h.Filtered()
	cat := min(max(0, h.Category), max(0, len(sections)-1))
	categories := []string{}
	start := max(0, cat-rows+1)
	for i := start; i < len(sections) && len(categories) < rows; i++ {
		categories = append(categories, r.renderHelpCategory(sections[i].Name, i == cat, !h.Right, left))
	}
	for len(categories) < rows {
		categories = append(categories, r.renderHelpCategory("", false, false, left))
	}
	content := []string{}
	if len(sections) == 0 {
		content = append(content, fmt.Sprintf("No shortcuts match %q.", h.Input.Value()))
	} else {
		s := sections[cat]
		content = append(content, s.Name, "")
		keyW := min(20, max(8, right/3))
		keyW = min(keyW, max(1, right-2))
		for _, e := range s.Entries {
			wrapped := strings.Split(lipgloss.NewStyle().Width(max(1, right-keyW)).Render(e.Description), "\n")
			for j, line := range wrapped {
				key := ""
				if j == 0 {
					key = e.Key
				}
				content = append(content, lipgloss.NewStyle().Width(keyW).Render(ansi.Truncate(" "+key, keyW, "…"))+line)
			}
		}
	}
	offset := min(h.Scroll, max(0, len(content)-rows))
	content = content[offset:min(len(content), offset+rows)]
	for len(content) < rows {
		content = append(content, "")
	}
	divider := strings.TrimSuffix(strings.Repeat("│\n", rows), "\n")
	body := lipgloss.JoinHorizontal(lipgloss.Top, strings.Join(categories, "\n"), divider, lipgloss.NewStyle().Width(right).Render(strings.Join(content, "\n")))
	footer := "/ search  esc/?/q close  ↑↓ choose/scroll  ←→ pane"
	if h.Input.Value() != "" {
		footer = "/ edit search  esc clear  ?/q close  ↑↓ choose/scroll  ←→ pane"
	}
	if h.Searching {
		in := h.Input
		in.Width = max(1, width-4)
		footer = in.View()
	}
	body += "\n\n" + ansi.Truncate(footer, width, "…")
	return r.SoftPanelOverlay(SoftPanel{Prefix: "help", Title: "Help", Width: width, Content: body})
}

func (h HelpBrowser) scrollLimit() int {
	w, ht := h.Width, h.Height
	if h.drawn != nil && h.drawn.height > 0 {
		w, ht = h.drawn.width, h.drawn.height
	}
	if w == 0 {
		w = 120
	}
	if ht == 0 {
		ht = 40
	}
	_, _, right, rows := HelpGeometry(w, ht)
	sections := h.Filtered()
	if len(sections) == 0 {
		return 0
	}
	s := sections[min(max(0, h.Category), len(sections)-1)]
	keyW := min(20, max(8, right/3))
	keyW = min(keyW, max(1, right-2))
	count := 2
	for _, e := range s.Entries {
		count += len(strings.Split(lipgloss.NewStyle().Width(max(1, right-keyW)).Render(e.Description), "\n"))
	}
	return max(0, count-rows)
}

// renderHelpCategory mirrors TideMail settings: uppercase accent selection,
// a focus rail only while the category pane owns focus, and no filled row.
func (r Renderer) renderHelpCategory(label string, selected, focused bool, width int) string {
	chrome := newSoftChrome(r.Styles)
	fg := chrome.muted
	if selected {
		label = strings.ToUpper(label)
		fg = chrome.accent
	}
	rail := r.SoftRail(selected && focused, chrome.baseBg)
	inner := max(1, width-lipgloss.Width(rail)-1)
	text := lipgloss.NewStyle().Background(chrome.baseBg).Foreground(fg).Bold(selected).Width(inner).Render(ansi.Truncate(label, inner, "…"))
	return padStyled(rail+text, width, chrome.baseBg)
}
