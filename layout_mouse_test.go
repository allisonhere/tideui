package tideui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// Every cell the renderer fills with a pane's content must be reported as that
// pane's content, and no other cell may be.
func TestPaneAtMatchesTheRenderedFrame(t *testing.T) {
	r := NewRenderer(CatppuccinMocha, StyleOptions{})
	sizes := [][2]int{{72, 20}, {40, 9}, {10, 6}, {7, 4}, {3, 3}, {2, 2}, {1, 1}}
	for _, mode := range []LayoutMode{StackedRight, ThreeColumn, SidebarOnly, Tabbed, Floating} {
		for _, size := range sizes {
			for _, status := range []bool{false, true} {
				for _, hide := range []bool{false, true} {
					l := Layout{Width: size[0], Height: size[1], Mode: mode}
					for i, letter := range []string{"a", "b", "c"} {
						// One line long enough to wrap over every cell of any pane.
						l.Panes[i] = Pane{Title: fmt.Sprint(i), HideHeader: hide, Content: strings.Repeat(letter, 72*20)}
					}
					l.Panes[1].Focused = true
					if status {
						l.Status = &StatusBar{}
					}
					checkPaneAt(t, r, l, fmt.Sprintf("mode %d %v status=%v hide=%v", mode, size, status, hide))
				}
			}
		}
	}
}

func checkPaneAt(t *testing.T, r Renderer, l Layout, name string) {
	t.Helper()
	rows := strings.Split(ansi.Strip(r.Render(l)), "\n")
	for y, row := range rows {
		for x, cell := range []rune(row) {
			hit, ok := l.PaneAt(x, y)
			if l.Status != nil && l.Height > 1 && y == l.Height-1 {
				if ok {
					t.Fatalf("%s: status cell %d,%d reported pane %d", name, x, y, hit.Pane)
				}
				continue
			}
			if !ok {
				t.Fatalf("%s: cell %d,%d is in no pane", name, x, y)
			}
			pane := strings.IndexRune("abc", cell)
			isContent := pane >= 0
			if isContent != hit.Content {
				t.Fatalf("%s: cell %d,%d %q content=%v, PaneAt says %+v", name, x, y, cell, isContent, hit)
			}
			if isContent && hit.Pane != pane {
				t.Fatalf("%s: cell %d,%d shows pane %d, PaneAt says %+v", name, x, y, pane, hit)
			}
		}
	}
}

func TestPaneAtGivesContentPositionHeaderAndTab(t *testing.T) {
	r := NewRenderer(CatppuccinMocha, StyleOptions{})
	l := Layout{Width: 60, Height: 20, Mode: ThreeColumn, Panes: [3]Pane{
		{Title: "one"}, {Title: "two", Content: "....\n....\n..X."}, {Title: "three"},
	}}
	find := func(l Layout, want string) (x, y int) {
		for y, row := range strings.Split(ansi.Strip(r.Render(l)), "\n") {
			if i := strings.Index(row, want); i >= 0 {
				return ansi.StringWidth(row[:i]), y
			}
		}
		t.Fatalf("%q is not in the frame", want)
		return 0, 0
	}
	x, y := find(l, "X")
	if hit, _ := l.PaneAt(x, y); hit != (PaneHit{Pane: 1, Content: true, X: 2, Y: 2}) {
		t.Errorf("content hit = %+v", hit)
	}
	x, y = find(l, "three")
	if hit, _ := l.PaneAt(x, y); hit != (PaneHit{Pane: 2, Header: true}) {
		t.Errorf("header hit = %+v", hit)
	}

	// The middle slot is blank, so the second tab belongs to pane 2.
	l = Layout{Width: 60, Height: 20, Mode: Tabbed, Panes: [3]Pane{{Title: "one"}, {}, {Title: "three", Focused: true}}}
	x, y = find(l, "three")
	if hit, _ := l.PaneAt(x, y); hit != (PaneHit{Pane: 2, Header: true}) {
		t.Errorf("tab hit = %+v", hit)
	}
	for _, p := range [][2]int{{-1, 0}, {0, -1}, {60, 0}, {0, 20}} {
		if _, ok := l.PaneAt(p[0], p[1]); ok {
			t.Errorf("%v is outside the layout but hit a pane", p)
		}
	}
}

// Only the part of a long document that can show is styled; the pane must look
// the same as if all of it had been.
func TestLongContentRendersTheSameWhenCut(t *testing.T) {
	r := NewRenderer(CatppuccinMocha, StyleOptions{})
	var b strings.Builder
	for i := range 300 {
		switch i % 5 {
		case 0:
			b.WriteString(strings.Repeat("a long line that wraps ", 1+i%9))
		case 1:
			fmt.Fprintf(&b, "\x1b[31mred %d\x1b[0m plain", i)
		case 2:
			b.WriteString("漢字😀")
		case 3:
			b.WriteString("\ttab\r")
		}
		b.WriteByte('\n')
	}
	content := b.String()
	for _, offset := range []int{-3, 0, 1, 7, 150, 290, 299, 300, 301, 450, 5000, 1 << 62} {
		for _, height := range []int{0, 1, 12} {
			style := r.Styles.DetailBody.Width(24)
			want := clampView(applyScrollOffset(StyleOver(style, content), offset), 24, height, r.Styles.Theme.Bg)
			got := clampView(applyScrollOffset(StyleOver(style, visibleSource(content, offset, height)), offset), 24, height, r.Styles.Theme.Bg)
			if got != want {
				t.Errorf("offset %d, height %d: cut content renders differently", offset, height)
			}
		}
	}
}
