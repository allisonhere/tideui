package tideui

import (
	"image"
	"math/rand"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestSanitizeLine(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		{"plain", "héllo 漢 🎉", "héllo 漢 🎉"},
		{"sgr", "\x1b[1;38;2;1;2;3mx\x1b[0m\x1b[m", "\x1b[1;38;2;1;2;3mx\x1b[0m\x1b[m"},
		{"hyperlink", "\x1b]8;;https://example.com\x1b\\x\x1b]8;;\x07", "\x1b]8;;https://example.com\x1b\\x\x1b]8;;\x07"},
		{"controls", "a\rb\x07c\x08d\x00e\x7ff", "abcdef"},
		{"tab", "a\tb", "a    b"},
		{"c1", "a\u009b2Jb", "a2Jb"},
		{"clear and move", "a\x1b[2Jb\x1b[10;10Hc", "abc"},
		{"private m", "a\x1b[>4;2mb", "ab"},
		{"clipboard", "a\x1b]52;c;aGk=\x07b", "ab"},
		{"title", "a\x1b]0;pwned\x1b\\b", "ab"},
		{"reset terminal", "a\x1bcb", "ab"},
		{"cut off", "a\x1b]52;c;aGk=", "a52;c;aGk="},
		{"trailing escape", "a\x1b", "a"},
		{"graphics from a file", "a\x1b_Ga=T,U=1,t=f;L2V0Yw==\x1b\\b", "ab"},
		{"graphics chunk", "\x1b_Gm=0;aGk=\x1b\\", "\x1b_Gm=0;aGk=\x1b\\"},
		{"graphics delete", "a\x1b_Ga=d,d=A\x1b\\b", "ab"},
	} {
		if got := sanitizeLine(c.in); got != c.want {
			t.Errorf("%s: sanitizeLine(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
	}
}

// RenderImage puts its transmission in pane content, so it has to survive.
func TestSanitizeKeepsImageTransmission(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 96, 96))
	rand.New(rand.NewSource(1)).Read(img.Pix)
	out := NewRenderer(CatppuccinMocha, StyleOptions{}).renderImagePlaceholders(img, 8, 4, 10, CatppuccinMocha.Bg)
	if !strings.Contains(out, "\x1b_G") {
		t.Fatal("expected a transmission")
	}
	control, _, _ := strings.Cut(out, ";")
	t.Logf("control data %q, %d bytes in all", control, len(out))
	for _, line := range strings.Split(out, "\n") {
		if got := sanitizeLine(line); got != line {
			t.Fatalf("transmission changed: %d bytes became %d", len(line), len(got))
		}
	}
}

func TestRenderDropsControlSequencesEverywhere(t *testing.T) {
	const hostile = "a\rb\x1b[2Jc\x1b]52;c;aGk=\x07d"
	renderer := NewRenderer(CatppuccinMocha, StyleOptions{})
	for _, mode := range []LayoutMode{StackedRight, ThreeColumn, SidebarOnly, Tabbed, Floating} {
		pane := Pane{Title: hostile, Content: hostile, Hint: hostile, Focused: true}
		view := renderer.Render(Layout{
			Width: 60, Height: 12, Mode: mode,
			Panes:  [3]Pane{pane, pane, pane},
			Status: &StatusBar{Left: hostile, Right: hostile},
			Modal:  &Overlay{Visible: true, Title: hostile, Content: hostile},
		})
		for _, bad := range []string{"\r", "\x07", "\x1b[2J", "\x1b]52"} {
			if strings.Contains(view, bad) {
				t.Errorf("mode %v: output contains %q", mode, bad)
			}
		}
		assertDimensions(t, view, 60, 12)
		if !strings.Contains(ansi.Strip(view), "abcd") {
			t.Errorf("mode %v: the text itself was lost", mode)
		}
	}
}

// Contacts and Tasks find what was clicked by marks they put in the text they
// hand to TideUI.
func TestSanitizeLineKeepsClickMarks(t *testing.T) {
	marked := "\x1b]7770;hint:y\x07Delete\x1b]7770;\x07"
	if got := sanitizeLine(marked + "\x1b]52;c;eA==\x07"); got != marked {
		t.Fatalf("got %q, want %q", got, marked)
	}
}
