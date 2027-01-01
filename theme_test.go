package tideui

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestThemeLookupAndOverrides(t *testing.T) {
	base, ok := ThemeByName(ThemeNameVT100)
	if !ok || base.Name != ThemeNameVT100 {
		t.Fatalf("expected built-in vt100 theme, got %q", base.Name)
	}
	overridden := (ThemeOverrides{
		Background: "#101010",
		Foreground: "#eeeeee",
		Accent:     "#ff00ff",
	}).Apply(base)
	if overridden.Bg != lipgloss.Color("#101010") || overridden.StatusFg != lipgloss.Color("#eeeeee") {
		t.Fatalf("foreground/background overrides were not applied: %#v", overridden)
	}
	if overridden.BorderFocus != lipgloss.Color("#ff00ff") || overridden.OverlayBorder != lipgloss.Color("#ff00ff") {
		t.Fatalf("accent override was not applied: %#v", overridden)
	}
}

func TestOverridesReachEveryRole(t *testing.T) {
	got := ThemeOverrides{
		Accent: "#aa0001", Border: "#aa0002", Selected: "#aa0003", Surface: "#ffffff", Muted: "#aa0005",
		Unread: "#aa0006", Error: "#aa0007", Success: "#aa0008", Warning: "#aa0009", Link: "#aa000a",
		Quote: "#aa000b", Match: "#aa000c", Tag: "#aa000d", Cursor: "#aa000e",
	}.Apply(CatppuccinMocha)
	for name, pair := range map[string][2]lipgloss.Color{
		"BorderFocus": {got.BorderFocus, "#aa0001"}, "Border": {got.Border, "#aa0002"},
		"Selected": {got.Selected, "#aa0003"}, "StatusBar": {got.StatusBar, "#ffffff"},
		"Overlay": {got.Overlay, "#ffffff"}, "Dimmed": {got.Dimmed, "#aa0005"},
		"Unread": {got.Unread, "#aa0006"}, "Error": {got.Error, "#aa0007"},
		"Success": {got.Success, "#aa0008"}, "Warning": {got.Warning, "#aa0009"},
		"Link": {got.Link, "#aa000a"}, "Quote": {got.Quote, "#aa000b"},
		"Match": {got.Match, "#aa000c"}, "Tag": {got.Tag, "#aa000d"}, "Cursor": {got.Cursor, "#aa000e"},
	} {
		if pair[0] != pair[1] {
			t.Errorf("%s = %s, want %s", name, pair[0], pair[1])
		}
	}
	// Mocha's pale status text has to darken on the white surface.
	if ratio := contrastRatio(got.StatusFg, got.StatusBar); ratio < 4.5 {
		t.Errorf("status text is %.2f:1 on the new surface", ratio)
	}
	if kept := (ThemeOverrides{}).Apply(CatppuccinMocha); kept != CatppuccinMocha {
		t.Errorf("empty overrides changed the theme: %+v", kept)
	}
}

func TestRolesReadOnModals(t *testing.T) {
	for _, th := range BuiltinThemes {
		surface := th.ModalSurface()
		on := th.On(surface)
		for name, c := range map[string]lipgloss.Color{
			"text": on.Fg, "success": on.SuccessColor(), "warning": on.WarningColor(), "error": on.ErrorColor(),
			"link": on.LinkColor(), "quote": on.QuoteColor(), "tag": on.TagColor(), "unread": on.UnreadColor(),
		} {
			if got := contrastRatio(c, surface); got < 4.5 {
				t.Errorf("%s: %s is %.2f:1 on the modal surface, want 4.5", th.Name, name, got)
			}
		}
		if th.On("") != th {
			t.Errorf("%s: On an empty surface changed the theme", th.Name)
		}
	}
	if bare := (Theme{Bg: "#101010"}); bare.ModalSurface() == "" || bare.ModalSurface() == bare.Bg {
		t.Errorf("a theme without Overlay has modal surface %q", bare.ModalSurface())
	}
}

func TestTonesUseTheThemesOwnStatusColors(t *testing.T) {
	th := CatppuccinMocha
	th.Success, th.Warning = "#00ff88", "#ffcc00"
	r := NewRenderer(th, StyleOptions{})
	if got := r.ToneColor(ToneGood); got != th.Success {
		t.Errorf("good = %s, want the theme's Success", got)
	}
	if got := r.ToneColor(ToneWarning); got != th.Warning {
		t.Errorf("warning = %s, want the theme's Warning", got)
	}
	if got := r.Styles.Workspace.BadgeFg; got != th.Unread {
		t.Errorf("unread badge = %s, want the theme's Unread", got)
	}
	// A theme with neither still gets usable colors.
	th.Success, th.Warning = "", ""
	r = NewRenderer(th, StyleOptions{})
	if got := r.ToneColor(ToneGood); got != th.Unread {
		t.Errorf("good without Success = %s, want Unread", got)
	}
	if got := r.ToneColor(ToneWarning); contrastRatio(got, th.Bg) < 3 {
		t.Errorf("warning without Warning = %q", got)
	}
}

func TestVT52BuildsPlainPresentation(t *testing.T) {
	styles := BuildStyles(VT52, StyleOptions{Density: Comfortable})
	if !styles.PlainUI {
		t.Fatal("expected vt52 to use ASCII presentation")
	}
	if styles.ListItemLineStride() != 2 {
		t.Fatalf("comfortable stride = %d, want 2", styles.ListItemLineStride())
	}
	if styles.StatusBarSeparator() != " | " {
		t.Fatalf("plain separator = %q", styles.StatusBarSeparator())
	}
}

// TestInputStylesFillBorderBackground guards against a real bug: the input
// field styles set Background for the content area and BorderForeground for
// the border color, but never BorderBackground — lipgloss leaves a border's
// background unset unless told otherwise, so the ┌─┐/│ │/└─┘ frame around a
// text field rendered with no background (the raw terminal default) even
// though the interior correctly used the modal surface color.
func TestInputStylesFillBorderBackground(t *testing.T) {
	styles := BuildStyles(CatppuccinMocha, StyleOptions{Density: Compact})
	overlaySurface := modalSurface(CatppuccinMocha)
	for name, style := range map[string]lipgloss.Style{
		"InputFocused": styles.InputFocused,
		"InputIdle":    styles.InputIdle,
	} {
		for side, got := range map[string]lipgloss.TerminalColor{
			"top":    style.GetBorderTopBackground(),
			"right":  style.GetBorderRightBackground(),
			"bottom": style.GetBorderBottomBackground(),
			"left":   style.GetBorderLeftBackground(),
		} {
			if got != overlaySurface {
				t.Fatalf("%s border-%s background = %v, want the modal surface color %v", name, side, got, overlaySurface)
			}
		}
	}
}

func TestBuildStylesUsesConfiguredOverlaySurface(t *testing.T) {
	styles := BuildStyles(CatppuccinMocha, StyleOptions{Density: Compact})
	if got := styles.OverlayBody.GetBackground(); got != CatppuccinMocha.Overlay {
		t.Fatalf("overlay body background = %v, want %v", got, CatppuccinMocha.Overlay)
	}
	if got := styles.OverlayHint.GetBackground(); got != CatppuccinMocha.Overlay {
		t.Fatalf("overlay hint background = %v, want %v", got, CatppuccinMocha.Overlay)
	}
	if got := styles.Overlay.GetBorderTopForeground(); got != CatppuccinMocha.OverlayBorder {
		t.Fatalf("overlay border foreground = %v, want %v", got, CatppuccinMocha.OverlayBorder)
	}
	if got := styles.Overlay.GetBorderTopBackground(); got != CatppuccinMocha.Overlay {
		t.Fatalf("overlay border background = %v, want %v", got, CatppuccinMocha.Overlay)
	}
}

func TestPaneFrameFocusBorderMeetsContrastFloor(t *testing.T) {
	for _, theme := range BuiltinThemes {
		styles := BuildStyles(theme, StyleOptions{Density: Compact})
		focused := styles.PaneFrame(true, "")
		fg := lipgloss.Color(focused.GetBorderTopForeground().(lipgloss.Color))
		if ratio := contrastRatio(fg, styles.Theme.Bg); ratio < paneFocusMinContrast {
			t.Errorf("%s focused pane border contrast %.2f is below %.1f", theme.Name, ratio, paneFocusMinContrast)
		}

		override := lipgloss.Color("#ff00ff")
		accented := styles.PaneFrame(true, override)
		accentFg := lipgloss.Color(accented.GetBorderTopForeground().(lipgloss.Color))
		if ratio := contrastRatio(accentFg, styles.Theme.Bg); ratio < paneFocusMinContrast {
			t.Errorf("%s accented focused pane border contrast %.2f is below %.1f", theme.Name, ratio, paneFocusMinContrast)
		}
	}
}

func TestItemSelectedBackgroundMeetsContrastFloor(t *testing.T) {
	for _, theme := range BuiltinThemes {
		styles := BuildStyles(theme, StyleOptions{Density: Compact})
		bg := lipgloss.Color(styles.ItemSelected.GetBackground().(lipgloss.Color))
		if ratio := contrastRatio(bg, styles.Theme.Bg); ratio < selectedBgMinContrast {
			t.Errorf("%s selected row background contrast %.2f is below %.1f", theme.Name, ratio, selectedBgMinContrast)
		}
	}
}

func TestPaneCornersDefaultSquareAndAcceptsRound(t *testing.T) {
	square := BuildStyles(CatppuccinMocha, StyleOptions{})
	if square.PaneCorners != SquareCorners {
		t.Fatalf("PaneCorners default = %v, want %v", square.PaneCorners, SquareCorners)
	}
	round := BuildStyles(CatppuccinMocha, StyleOptions{PaneCorners: RoundCorners})
	if round.PaneCorners != RoundCorners {
		t.Fatalf("PaneCorners = %v, want %v", round.PaneCorners, RoundCorners)
	}
}

func TestStylesMaintainReadableContrast(t *testing.T) {
	for _, theme := range BuiltinThemes {
		styles := BuildStyles(theme, StyleOptions{Density: Compact})
		checks := []struct {
			name string
			fg   lipgloss.TerminalColor
			bg   lipgloss.TerminalColor
		}{
			{"active header", styles.PaneHeaderActive.GetForeground(), styles.PaneHeaderActive.GetBackground()},
			{"inactive header", styles.PaneHeaderInactive.GetForeground(), styles.PaneHeaderInactive.GetBackground()},
			{"status", styles.StatusBar.GetForeground(), styles.StatusBar.GetBackground()},
			{"status error", styles.StatusError.GetForeground(), styles.StatusError.GetBackground()},
			{"status success", styles.StatusSuccess.GetForeground(), styles.StatusSuccess.GetBackground()},
			{"overlay title", styles.OverlayTitle.GetForeground(), styles.OverlayTitle.GetBackground()},
			{"overlay body", styles.OverlayBody.GetForeground(), styles.OverlayBody.GetBackground()},
		}
		for _, check := range checks {
			fg := lipgloss.Color(check.fg.(lipgloss.Color))
			bg := lipgloss.Color(check.bg.(lipgloss.Color))
			if ratio := contrastRatio(fg, bg); ratio < 4.5 {
				t.Errorf("%s %s contrast %.2f is below 4.5", theme.Name, check.name, ratio)
			}
		}
	}
}
