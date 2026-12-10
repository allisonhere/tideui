package tideui

import (
	"slices"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Integration widgets: how one Tide app draws what another offers inside it.
// A row of action buttons on the thing they act on, cards of information from
// another app, and the form panel that creates something in another app. The
// look follows TideMail, the reference (tide-dev docs/INTEGRATION_LOOK.md).
//
// The button layout and faces are presentation-neutral, so an app that paints
// a cell canvas can use them as well as one that renders lipgloss strings;
// RenderButtons, RenderCardLine and the FormPalette methods are the lipgloss
// renderers.

// Button is one action button. ID is what the app runs, Label its short text.
// Why, when set, says why the action cannot run now: the button is then drawn
// dim and is not clickable. Main marks the one main action of a row.
type Button struct {
	ID, Label, Why string
	Main           bool
}

// Available reports whether the button can run now.
func (b Button) Available() bool { return b.Why == "" }

// MaxButtonRows is how many lines of buttons LayoutButtons uses before the
// last ones give way to "More…".
const MaxButtonRows = 2

// ButtonHint is the faint key hint beside the buttons while one has the focus.
const ButtonHint = "←/→ enter esc"

// The rounded ends of a button, drawn in its fill colour on the surface over
// the space either side of the label.
const (
	ButtonCapLeft  = ""
	ButtonCapRight = ""
)

// ButtonText is a button's text: " Label " for rounded buttons, whose caps
// replace the spaces, and "[Label]" for plain ones (ASCII or no colour).
// Both are two cells wider than the label.
func ButtonText(label string, plain bool) string {
	if plain {
		return "[" + label + "]"
	}
	return " " + label + " "
}

// ButtonWidth is the cells a button with label takes.
func ButtonWidth(label string) int { return ansi.StringWidth(label) + 2 }

// MoreLabel is the label of the button that stands for what does not fit.
func MoreLabel(ascii bool) string {
	if ascii {
		return "More..."
	}
	return "More…"
}

// ButtonOptions are LayoutButtons' choices.
type ButtonOptions struct {
	// MoreID is the ID of the "More…" button, which opens the app's menu.
	MoreID string
	// AlwaysMore offers "More…" after the buttons even when they all fit,
	// for a menu that holds actions the buttons do not.
	AlwaysMore bool
	// ASCII spells the "More…" label with three dots.
	ASCII bool
	// MaxRows is the most lines of buttons; 0 means MaxButtonRows.
	MaxRows int
}

// PlacedButton is a button where LayoutButtons put it: on line Row, X cells
// from the line's start and W cells wide. W is clipped to the width, so a
// button wider than the line is cut short. Index is its place in the list
// given, or -1 for "More…".
type PlacedButton struct {
	Button
	Index, Row, X, W int
}

// LayoutButtons places buttons on lines at most width cells wide, one space
// apart and in order, using as many lines as needed up to the most allowed.
// When they still do not fit, the last buttons of the last line give way to
// "More…". The result is in keyboard order: left to right, top to bottom.
func LayoutButtons(buttons []Button, width int, o ButtonOptions) []PlacedButton {
	if len(buttons) == 0 || width <= 0 {
		return nil
	}
	maxRows := o.MaxRows
	if maxRows <= 0 {
		maxRows = MaxButtonRows
	}
	more := PlacedButton{Button: Button{ID: o.MoreID, Label: MoreLabel(o.ASCII)}, Index: -1}
	items := make([]PlacedButton, 0, len(buttons)+1)
	for i, b := range buttons {
		items = append(items, PlacedButton{Button: b, Index: i})
	}
	if o.AlwaysMore {
		items = append(items, more)
	}
	var rows [][]PlacedButton
	used := 0
	for _, b := range items {
		w := ButtonWidth(b.Label)
		if n := len(rows); n > 0 && used+1+w <= width {
			rows[n-1] = append(rows[n-1], b)
			used += 1 + w
			continue
		}
		rows = append(rows, []PlacedButton{b})
		used = w
	}
	if len(rows) > maxRows {
		rows = rows[:maxRows]
		last := rows[maxRows-1]
		for len(last) > 0 {
			w := ButtonWidth(more.Label)
			for _, b := range last {
				w += ButtonWidth(b.Label) + 1
			}
			if w <= width {
				break
			}
			last = last[:len(last)-1]
		}
		rows[maxRows-1] = append(slices.Clone(last), more)
	}
	var out []PlacedButton
	for r, row := range rows {
		x := 0
		for i, b := range row {
			if i > 0 {
				x++
			}
			b.Row, b.X, b.W = r, x, min(ButtonWidth(b.Label), max(0, width-x))
			out = append(out, b)
			x += ButtonWidth(b.Label)
		}
	}
	return out
}

// ButtonRows is how many lines the placed buttons take.
func ButtonRows(placed []PlacedButton) int {
	if len(placed) == 0 {
		return 0
	}
	return placed[len(placed)-1].Row + 1
}

// ButtonRowEnd is the cell just after the last button of line row.
func ButtonRowEnd(placed []PlacedButton, row int) int {
	end := 0
	for _, b := range placed {
		if b.Row == row {
			end = b.X + b.W
		}
	}
	return end
}

// UnavailableNote is why the unavailable buttons cannot run, each reason once,
// in parentheses: "(TideCal is not running)". It is "" when all can run.
func UnavailableNote(buttons []Button) string {
	var why []string
	for _, b := range buttons {
		if b.Why != "" && !slices.Contains(why, b.Why) {
			why = append(why, b.Why)
		}
	}
	if len(why) == 0 {
		return ""
	}
	return "(" + strings.Join(why, ", ") + ")"
}

// ButtonFace is how a button looks in one state. An empty colour leaves the
// one underneath; a plain face has attributes only.
type ButtonFace struct {
	Fg, Bg                          lipgloss.Color
	Bold, Underline, Faint, Reverse bool
}

// Style is base with the face applied.
func (f ButtonFace) Style(base lipgloss.Style) lipgloss.Style {
	if f.Fg != "" {
		base = base.Foreground(f.Fg)
	}
	if f.Bg != "" {
		base = base.Background(f.Bg)
	}
	if f.Bold {
		base = base.Bold(true)
	}
	if f.Underline {
		base = base.Underline(true)
	}
	if f.Faint {
		base = base.Faint(true)
	}
	if f.Reverse {
		base = base.Reverse(true)
	}
	return base
}

// ButtonFaces are the faces of buttons drawn on one surface.
type ButtonFaces struct {
	// Quiet is an ordinary button: a fill lifted from the surface to
	// contrast 1.6, text readable at 4.5.
	Quiet ButtonFace
	// Main is the main action: the accent fill, bold, text readable on it.
	Main ButtonFace
	// Focused is the button the keyboard is on: the text colour as fill,
	// bold and underlined.
	Focused ButtonFace
	// Unavailable is an action that cannot run now: a fill at contrast 1.25
	// with faint text.
	Unavailable ButtonFace
	// Surface is what the buttons sit on; the rounded ends are drawn on it.
	Surface lipgloss.Color
	// Plain is set for faces without colour, drawn as [Label].
	Plain bool
}

// NewButtonFaces computes the faces of buttons on surface from t, exactly as
// TideMail does. With plain set (ASCII or no colour) the faces are attributes
// only: bold, the focused one reversed, an unavailable one faint.
func NewButtonFaces(t Theme, surface lipgloss.Color, plain bool) ButtonFaces {
	if plain {
		return ButtonFaces{
			Quiet:       ButtonFace{Bold: true},
			Main:        ButtonFace{Bold: true},
			Focused:     ButtonFace{Bold: true, Reverse: true},
			Unavailable: ButtonFace{Faint: true},
			Surface:     surface,
			Plain:       true,
		}
	}
	if surface == "" {
		surface = t.Bg
	}
	// Text on a strong fill keeps the background's hue when it can.
	on := func(fill lipgloss.Color) lipgloss.Color {
		fg := AccentReadableOn(t.Bg, fill, 4.5)
		if contrastRatio(fg, fill) < 4.5 {
			fg = readableText(t.Bg, fill, 4.5)
		}
		return fg
	}
	quiet := selectionBgForRatio(surface, 1.6)
	off := selectionBgForRatio(surface, 1.25)
	return ButtonFaces{
		Quiet:       ButtonFace{Fg: readableText(t.Fg, quiet, 4.5), Bg: quiet},
		Main:        ButtonFace{Fg: on(t.BorderFocus), Bg: t.BorderFocus, Bold: true},
		Focused:     ButtonFace{Fg: on(t.Fg), Bg: t.Fg, Bold: true, Underline: true},
		Unavailable: ButtonFace{Fg: readableText(t.Dimmed, off, 3), Bg: off, Faint: true},
		Surface:     surface,
	}
}

// For is the face of a button: focused before unavailable before main. A
// focused button that cannot run is also faint.
func (f ButtonFaces) For(main, focused, unavailable bool) ButtonFace {
	switch {
	case focused:
		face := f.Focused
		face.Faint = face.Faint || unavailable
		return face
	case unavailable:
		return f.Unavailable
	case main:
		return f.Main
	}
	return f.Quiet
}

// RenderButton draws one button in face, cut to width cells. A rounded
// button has its ends in the fill colour on the surface; base is the style
// under a plain one.
func (f ButtonFaces) RenderButton(label string, face ButtonFace, width int, base lipgloss.Style) string {
	text := ButtonText(label, f.Plain)
	if f.Plain {
		return face.Style(base).Render(ansi.Truncate(text, max(0, width), ""))
	}
	body := face.Style(lipgloss.NewStyle())
	if width < ansi.StringWidth(text) {
		return body.Render(ansi.Truncate(text, max(0, width), ""))
	}
	caps := lipgloss.NewStyle().Foreground(face.Bg).Background(f.Surface)
	return caps.Render(ButtonCapLeft) + body.Render(label) + caps.Render(ButtonCapRight)
}

// RenderButtons draws placed buttons as lines, one per row, with the button
// whose ID is focus focused. gap is the style of the space between buttons
// and the base of plain faces. The lines end after their last button.
func RenderButtons(placed []PlacedButton, faces ButtonFaces, focus string, gap lipgloss.Style) []string {
	lines := make([]strings.Builder, ButtonRows(placed))
	for _, b := range placed {
		line := &lines[b.Row]
		if b.X > 0 {
			line.WriteString(gap.Render(" "))
		}
		face := faces.For(b.Main, focus != "" && b.ID == focus, !b.Available())
		line.WriteString(faces.RenderButton(b.Label, face, b.W, gap))
	}
	out := make([]string, len(lines))
	for i := range lines {
		out[i] = lines[i].String()
	}
	return out
}

// CardBar is the mark that starts every line of a card.
func CardBar(plain bool) string {
	if plain {
		return "| "
	}
	return "▌ "
}

// RenderCardLine draws one line of a card: the bar in bar's style, then text
// in style, cut to fit width cells in all. A card's title is bold, details
// plain, secondary text muted, problems in the error colour; its buttons sit
// on its last lines after the bar.
func RenderCardLine(text string, width int, bar, style lipgloss.Style, plain bool) string {
	room, tail := max(1, width-2), "…"
	if room <= 1 {
		tail = ""
	}
	return bar.Render(CardBar(plain)) + style.Render(ansi.Truncate(text, room, tail))
}
