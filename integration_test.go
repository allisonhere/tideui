package tideui

import (
	"cmp"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func buttonsOf(labels ...string) []Button {
	out := make([]Button, len(labels))
	for i, l := range labels {
		out[i] = Button{ID: strings.ToLower(l), Label: l}
	}
	return out
}

// layoutText is placed buttons as "[Label]" per line, one space apart.
func layoutText(placed []PlacedButton) string {
	lines := make([]string, ButtonRows(placed))
	for _, b := range placed {
		if b.X > 0 {
			lines[b.Row] += " "
		}
		lines[b.Row] += "[" + b.Label + "]"
	}
	return strings.Join(lines, "|")
}

func TestLayoutButtons(t *testing.T) {
	four := buttonsOf("Email", "Related", "Details", "Attendees") // 7 9 9 11 cells
	cases := []struct {
		name    string
		buttons []Button
		width   int
		opts    ButtonOptions
		want    string
	}{
		{"none", nil, 40, ButtonOptions{}, ""},
		{"no room", four, 0, ButtonOptions{}, ""},
		{"one line", four, 39, ButtonOptions{}, "[Email] [Related] [Details] [Attendees]"},
		{"two lines", four, 38, ButtonOptions{}, "[Email] [Related] [Details]|[Attendees]"},
		{"more on the second line", four, 18, ButtonOptions{MoreID: "m"}, "[Email] [Related]|[Details] [More…]"},
		{"more alone", four, 9, ButtonOptions{MoreID: "m"}, "[Email]|[More…]"},
		{"ascii more", four, 19, ButtonOptions{ASCII: true}, "[Email] [Related]|[Details] [More...]"},
		{"always more", buttonsOf("Email"), 40, ButtonOptions{AlwaysMore: true}, "[Email] [More…]"},
		{"one line at most", four, 30, ButtonOptions{MaxRows: 1}, "[Email] [Related] [More…]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			placed := LayoutButtons(tc.buttons, tc.width, tc.opts)
			if got := layoutText(placed); got != tc.want {
				t.Fatalf("layout = %q, want %q", got, tc.want)
			}
			for _, b := range placed {
				if b.X+b.W > tc.width {
					t.Fatalf("%q ends at %d, past width %d", b.Label, b.X+b.W, tc.width)
				}
				if b.Index < 0 && b.ID != tc.opts.MoreID {
					t.Fatalf("More… has ID %q, want %q", b.ID, tc.opts.MoreID)
				}
				if b.Index >= 0 && tc.buttons[b.Index].ID != b.ID {
					t.Fatalf("%q has index %d of %q", b.ID, b.Index, tc.buttons[b.Index].ID)
				}
			}
		})
	}
}

func TestLayoutButtonsClipsAButtonWiderThanTheLine(t *testing.T) {
	placed := LayoutButtons(buttonsOf("Schedule"), 6, ButtonOptions{})
	if len(placed) != 1 || placed[0].W != 6 || ButtonRowEnd(placed, 0) != 6 {
		t.Fatalf("placed = %+v, want one button clipped to 6 cells", placed)
	}
}

func TestUnavailableNote(t *testing.T) {
	cases := []struct {
		why  []string
		want string
	}{
		{[]string{"", ""}, ""},
		{[]string{"TideCal is not running", ""}, "(TideCal is not running)"},
		{[]string{"a", "b", "a"}, "(a, b)"},
	}
	for _, tc := range cases {
		var list []Button
		for _, w := range tc.why {
			list = append(list, Button{Label: "x", Why: w})
		}
		if got := UnavailableNote(list); got != tc.want {
			t.Fatalf("note for %q = %q, want %q", tc.why, got, tc.want)
		}
	}
}

func TestButtonFacesMeetTheirContrast(t *testing.T) {
	for _, th := range BuiltinThemes {
		th = CorrectThemeContrast(th)
		f := NewButtonFaces(th, th.Bg, false)
		checks := []struct {
			name     string
			a, b     lipgloss.Color
			min, max float64
		}{
			{"quiet fill", f.Quiet.Bg, th.Bg, 1.6, 0},
			{"quiet text", f.Quiet.Fg, f.Quiet.Bg, 4.5, 0},
			{"main text", f.Main.Fg, f.Main.Bg, 4.5, 0},
			{"focused text", f.Focused.Fg, f.Focused.Bg, 4.5, 0},
			{"unavailable fill", f.Unavailable.Bg, th.Bg, 1.25, 1.6},
		}
		for _, c := range checks {
			r := ContrastRatio(c.a, c.b)
			// The lightness steps can stop at the end of the range just short.
			if r < c.min-0.05 || (c.max > 0 && r >= c.max) {
				t.Errorf("%s: %s contrast %.2f, want at least %.2f", th.Name, c.name, r, c.min)
			}
		}
		if !f.Main.Bold || f.Main.Bg != th.BorderFocus || f.Focused.Bg != th.Fg || !f.Focused.Underline || !f.Unavailable.Faint {
			t.Errorf("%s: faces = %+v", th.Name, f)
		}
	}
}

func TestButtonFacesFor(t *testing.T) {
	f := NewButtonFaces(CatppuccinMocha, CatppuccinMocha.Bg, false)
	cases := []struct {
		main, focused, off bool
		want               ButtonFace
	}{
		{false, false, false, f.Quiet},
		{true, false, false, f.Main},
		{true, true, false, f.Focused},
		{true, false, true, f.Unavailable},
		{false, true, true, ButtonFace{Fg: f.Focused.Fg, Bg: f.Focused.Bg, Bold: true, Underline: true, Faint: true}},
	}
	for _, tc := range cases {
		if got := f.For(tc.main, tc.focused, tc.off); got != tc.want {
			t.Errorf("For(%v, %v, %v) = %+v, want %+v", tc.main, tc.focused, tc.off, got, tc.want)
		}
	}
	plain := NewButtonFaces(VT52, VT52.Bg, true)
	if p := plain.For(false, true, false); p.Fg != "" || p.Bg != "" || !p.Reverse || !p.Bold {
		t.Errorf("plain focused face = %+v, want reversed bold with no color", p)
	}
}

func TestRenderButtons(t *testing.T) {
	buttons := []Button{{ID: "a", Label: "Schedule", Main: true}, {ID: "b", Label: "Email"}, {ID: "c", Label: "Follow-up", Why: "off"}}
	placed := LayoutButtons(buttons, 22, ButtonOptions{MoreID: "more"})
	cases := []struct {
		plain bool
		want  string
	}{
		{false, ButtonCapLeft + "Schedule" + ButtonCapRight + " " + ButtonCapLeft + "Email" + ButtonCapRight + "|" + ButtonCapLeft + "Follow-up" + ButtonCapRight},
		{true, "[Schedule] [Email]|[Follow-up]"},
	}
	for _, tc := range cases {
		faces := NewButtonFaces(CatppuccinMocha, CatppuccinMocha.Bg, tc.plain)
		lines := RenderButtons(placed, faces, "b", lipgloss.NewStyle())
		if got := ansi.Strip(strings.Join(lines, "|")); got != tc.want {
			t.Errorf("plain=%v: buttons = %q, want %q", tc.plain, got, tc.want)
		}
		for i, line := range lines {
			if w := ansi.StringWidth(line); w != ButtonRowEnd(placed, i) {
				t.Errorf("plain=%v: line %d is %d cells, want %d", tc.plain, i, w, ButtonRowEnd(placed, i))
			}
		}
	}
	clipped := RenderButtons(LayoutButtons(buttons[:1], 5, ButtonOptions{}), NewButtonFaces(Nord, Nord.Bg, false), "", lipgloss.NewStyle())
	if got := ansi.Strip(clipped[0]); got != " Sche" {
		t.Errorf("clipped button = %q, want %q (no rounded ends)", got, " Sche")
	}
}

func TestRenderCardLine(t *testing.T) {
	cases := []struct {
		text  string
		width int
		plain bool
		want  string
	}{
		{"Invitation: Design sync", 40, false, "▌ Invitation: Design sync"},
		{"Invitation: Design sync", 12, false, "▌ Invitatio…"},
		{"no conflicts", 20, true, "| no conflicts"},
	}
	for _, tc := range cases {
		got := ansi.Strip(RenderCardLine(tc.text, tc.width, lipgloss.NewStyle(), lipgloss.NewStyle(), tc.plain))
		if got != tc.want {
			t.Errorf("card line = %q, want %q", got, tc.want)
		}
	}
}

func TestFormLabelWidth(t *testing.T) {
	cases := []struct {
		labels []string
		want   int
	}{
		{nil, 9},
		{[]string{"To", "Subject"}, 9},
		{[]string{"Calendar", "Reminder"}, 9},
		{[]string{"Attendees", "Location"}, 10},
	}
	for _, tc := range cases {
		if got := FormLabelWidth(tc.labels...); got != tc.want {
			t.Errorf("FormLabelWidth(%q) = %d, want %d", tc.labels, got, tc.want)
		}
	}
}

func TestFormPaletteFollowsTideMail(t *testing.T) {
	for _, th := range BuiltinThemes {
		th = CorrectThemeContrast(th)
		surface := FormSurface(th)
		p := NewFormPalette(th, surface, false)
		if ContrastRatio(p.Text, surface) < 4.5 || ContrastRatio(p.Muted, surface) < 2.5 {
			t.Errorf("%s: text %.2f, muted %.2f on the panel", th.Name, ContrastRatio(p.Text, surface), ContrastRatio(p.Muted, surface))
		}
		if p.Accent != th.BorderFocus || p.Error != cmp.Or(th.Error, p.Accent) {
			t.Errorf("%s: accent %s error %s", th.Name, p.Accent, p.Error)
		}
		if ContrastRatio(p.Caret, p.Accent) < 4.5 {
			t.Errorf("%s: caret text %.2f on the accent", th.Name, ContrastRatio(p.Caret, p.Accent))
		}
	}
}

func TestFormRows(t *testing.T) {
	p := NewFormPalette(CatppuccinMocha, FormSurface(CatppuccinMocha), false)
	row := p.FieldRow("Subject", 9, true, p.Style(p.Text).Render("Hello"), 20)
	if got, want := ansi.Strip(row), "▌ Subject  Hello"+strings.Repeat(" ", 15); got != want {
		t.Errorf("field row = %q, want %q", got, want)
	}
	if got := ansi.Strip(p.Choice("Personal <alex@example.com>", 14)); got != "‹ Personal … ›" {
		t.Errorf("choice = %q", got)
	}
	review := p.Review("Create this event in TideCal?", []ReviewLine{{Text: "Design sync"}, {Text: "Work", Muted: true}}, "Nothing is sent to anyone.", 40)
	want := []string{"Create this event in TideCal?", "", "Design sync", "Work", "", "Nothing is sent to anyone."}
	if got := strings.Split(ansi.Strip(strings.Join(review, "\n")), "\n"); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("review = %q, want %q", got, want)
	}
}

func TestFormHints(t *testing.T) {
	p := NewFormPalette(Nord, FormSurface(Nord), false)
	pairs := []string{"tab", "next field", "enter", "review", "esc", "cancel"}
	cases := []struct {
		width int
		want  string
	}{
		{60, "  tab next field   enter review   esc cancel"},
		{30, "  enter review   esc cancel"},
	}
	for _, tc := range cases {
		line := p.Hints(tc.width, pairs...)
		if got := strings.TrimRight(ansi.Strip(line), " "); got != tc.want {
			t.Errorf("width %d: hints = %q, want %q", tc.width, got, tc.want)
		}
		if w := ansi.StringWidth(line); w != tc.width {
			t.Errorf("width %d: hints are %d cells", tc.width, w)
		}
	}
}

func TestRenderFormPanel(t *testing.T) {
	r := NewRenderer(CatppuccinMocha, StyleOptions{Density: Compact})
	p := r.FormPalette()
	o := r.RenderFormPanel(FormPanel{Prefix: "tidecontacts", Title: "email", Width: 40,
		Rows:  []string{p.FieldRow("To", 9, true, "a@example.com", 27)},
		Hints: []string{"esc", "cancel"}})
	lines := strings.Split(o.Content, "\n")
	// Border, padding, the row, padding, the keys, border: no filler.
	if len(lines) != 6 {
		t.Fatalf("panel has %d lines, want 6:\n%s", len(lines), ansi.Strip(o.Content))
	}
	for i, l := range lines {
		if w := ansi.StringWidth(l); w != 42 {
			t.Errorf("line %d is %d cells, want 42", i, w)
		}
	}
	plain := ansi.Strip(o.Content)
	for _, want := range []string{"tidecontacts · email", "▌ To       a@example.com", "esc cancel"} {
		if !strings.Contains(plain, want) {
			t.Errorf("panel lacks %q:\n%s", want, plain)
		}
	}
}
