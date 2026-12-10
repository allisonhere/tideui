package tideui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// The form that creates something in another Tide app: a soft panel titled
// "<app> · <action>", one row per field (the focus rail, a muted label in a
// fixed column, the value as plain text), a muted note, the keys at the foot,
// and a review in the same panel before anything is created.

// FormMaxWidth is the most cells an integration form is wide, inside its
// border.
const FormMaxWidth = 88

// FormLabelMinWidth is the narrowest label column of a form row, after the
// two-cell rail.
const FormLabelMinWidth = 9

// FormLabelWidth is the label column for labels: FormLabelMinWidth, or one
// cell more than the longest label.
func FormLabelWidth(labels ...string) int {
	w := FormLabelMinWidth
	for _, l := range labels {
		w = max(w, ansi.StringWidth(l)+1)
	}
	return w
}

// FormPalette is the colours of an integration form on its panel.
type FormPalette struct {
	Surface lipgloss.Color // the panel
	Text    lipgloss.Color // values and main lines
	Muted   lipgloss.Color // labels, placeholders, notes, key words
	Accent  lipgloss.Color // the rail, the review question, the title
	Border  lipgloss.Color
	Error   lipgloss.Color
	Caret   lipgloss.Color // text under a caret drawn in Accent
	Plain   bool           // no colour or ASCII: the rail is ">"
}

// FormSurface is the panel TideMail draws its forms on: the theme background
// lifted (dark) or lowered (light) by 6% lightness.
func FormSurface(t Theme) lipgloss.Color {
	if isDark(t.Bg) {
		return adjustLightness(t.Bg, 0.06)
	}
	return adjustLightness(t.Bg, -0.06)
}

// NewFormPalette derives a form's colours on surface from t, as TideMail
// derives its soft panels'.
func NewFormPalette(t Theme, surface lipgloss.Color, plain bool) FormPalette {
	accent := firstColor(t.BorderFocus, firstColor(t.OverlayBorder, t.Border))
	text := readableText(t.Fg, surface, 4.5)
	caret := AccentReadableOn(text, accent, 4.5)
	if contrastRatio(caret, accent) < 4.5 {
		caret = readableText(text, accent, 4.5)
	}
	return FormPalette{
		Surface: surface,
		Text:    text,
		Muted:   mutedText(text, surface),
		Accent:  accent,
		Border:  firstColor(t.OverlayBorder, firstColor(t.Border, accent)),
		Error:   firstColor(t.Error, accent),
		Caret:   caret,
		Plain:   plain,
	}
}

// FormPalette is the palette of an integration form drawn on this
// renderer's soft panel.
func (r Renderer) FormPalette() FormPalette {
	return NewFormPalette(r.Styles.Theme, FormSurface(r.Styles.Theme), r.Styles.PlainUI)
}

// Style is text in fg on the panel.
func (p FormPalette) Style(fg lipgloss.Color) lipgloss.Style {
	return lipgloss.NewStyle().Background(p.Surface).Foreground(fg)
}

// Line is text in style, cut to width cells.
func (p FormPalette) Line(style lipgloss.Style, text string, width int) string {
	return style.Render(ansi.Truncate(text, max(0, width), "…"))
}

// Fill is s cut to width cells and padded with the panel to exactly width.
func (p FormPalette) Fill(s string, width int) string { return padStyled(s, width, p.Surface) }

// Rail is the two cells before a row: the accent "▌" on the focused row.
func (p FormPalette) Rail(focused bool) string {
	if !focused {
		return lipgloss.NewStyle().Background(p.Surface).Width(2).Render("")
	}
	glyph := "▌ "
	if p.Plain {
		glyph = "> "
	}
	return lipgloss.NewStyle().Background(p.Surface).Foreground(p.Accent).Bold(true).Width(2).Render(glyph)
}

// FieldRow is one field: the rail, the muted label in a column labelW cells
// wide, then value (already styled) padded to valueW cells.
func (p FormPalette) FieldRow(label string, labelW int, focused bool, value string, valueW int) string {
	name := ansi.Truncate(label, labelW-1, "…") + strings.Repeat(" ", max(1, labelW-ansi.StringWidth(label)))
	return p.Rail(focused) + p.Style(p.Muted).Render(name) + p.Fill(value, valueW)
}

// Choice is a value picked with Left and Right, "‹ value ›", in width cells
// at most. Before one is picked the value is "Choose…".
func (p FormPalette) Choice(value string, width int) string {
	return p.Style(p.Text).Render("‹ " + ansi.Truncate(value, max(1, width-4), "…") + " ›")
}

// ReviewLine is one line of a form's review summary.
type ReviewLine struct {
	Text  string
	Muted bool // secondary
}

// Review is the review rows, width cells wide: the question in bold accent,
// a blank line, the summary, a blank line, and the muted sentence on what
// happens and what does not.
func (p FormPalette) Review(question string, summary []ReviewLine, after string, width int) []string {
	text, muted := p.Style(p.Text), p.Style(p.Muted)
	rows := []string{p.Line(p.Style(p.Accent).Bold(true), question, width), ""}
	for _, l := range summary {
		st := text
		if l.Muted {
			st = muted
		}
		rows = append(rows, p.Line(st, l.Text, width))
	}
	return append(rows, "", p.Line(muted, after, width))
}

// Hints is the footer, width cells wide: each key as typed in the text
// colour and its word muted, three cells apart, given as key, word pairs.
// When it does not fit, the first pairs go; the last two (the action and the
// way out) stay.
func (p FormPalette) Hints(width int, pairs ...string) string {
	key, word := p.Style(p.Text), p.Style(p.Muted)
	for len(pairs) > 4 {
		n := 2
		for i := 0; i+1 < len(pairs); i += 2 {
			n += ansi.StringWidth(pairs[i]) + 1 + ansi.StringWidth(pairs[i+1]) + 3
		}
		if n-3 <= width {
			break
		}
		pairs = pairs[2:]
	}
	parts := []string{}
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, key.Render(pairs[i])+word.Render(" "+pairs[i+1]))
	}
	return p.Fill(key.Render("  ")+strings.Join(parts, word.Render("   ")), width)
}

// FormPanel is an integration form to draw on a soft panel.
type FormPanel struct {
	Prefix string   // the app drawing it: "tidecontacts"
	Title  string   // the action, lower case: "schedule appointment"
	Width  int      // inside the border
	Rows   []string // the content, from FieldRow, Review and Line
	Hints  []string // key, word pairs for the footer
}

// RenderFormPanel draws the form as tall as its content: padded one line
// and two cells, then the footer.
func (r Renderer) RenderFormPanel(f FormPanel) Overlay {
	p := r.FormPalette()
	width := max(1, f.Width)
	inner := max(1, width-4)
	pad := p.Style(p.Text).Render("  ")
	blank := p.Fill("", width)
	lines := make([]string, 0, len(f.Rows)+3)
	lines = append(lines, blank)
	for _, row := range f.Rows {
		lines = append(lines, pad+p.Fill(row, inner)+pad)
	}
	lines = append(lines, blank, p.Hints(width, f.Hints...))
	return r.SoftPanelOverlay(SoftPanel{Prefix: f.Prefix, Title: f.Title, Width: width, Content: strings.Join(lines, "\n"), Surface: p.Surface})
}
