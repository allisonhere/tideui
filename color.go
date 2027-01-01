package tideui

import (
	"github.com/allisonhere/tideui/theme"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// contrastText is the floor for body text against its own background.
const contrastText = 4.5

// paneFocusMinContrast is the contrast floor for the focused-pane border —
// deliberately higher than the general 4.5 text-readability bar so the focus
// highlight remains the strongest-contrast element in the UI.
const paneFocusMinContrast = 7.0

// selectedBgMinContrast is the contrast floor a selected row's background
// must clear against the pane background, so the current selection reads as
// visually distinct rather than a faint tint.
const selectedBgMinContrast = 3.0

// workspaceFocusMinContrast is the floor for the focused panel frame in the
// workspace. It is intentionally lower than the base pane's 7:1 so focus reads
// as an accent edge rather than a neon outline on a busy dashboard; content
// stays fully readable because only the frame changes.
const workspaceFocusMinContrast = 4.5

// workspaceFocusColor keeps the accent's hue while reaching a readable but not
// neon contrast against the workspace background. It falls back to a
// guaranteed-contrast colour only if the accent cannot get close.
func workspaceFocusColor(accent, bg lipgloss.Color) lipgloss.Color {
	c := AccentReadableOn(accent, bg, 5.0)
	if contrastRatio(c, bg) < workspaceFocusMinContrast {
		c = readableText(accent, bg, workspaceFocusMinContrast)
	}
	return c
}

// shadowBgMinContrast is the contrast floor a modal drop shadow's
// background must clear against the page background it sits on, so the
// shadow reads as a shadow instead of an invisible near-match.
const shadowBgMinContrast = 1.6

func hexToRGB(c lipgloss.Color) (r, g, b float64, ok bool) { return theme.RGB(theme.Color(c)) }

func luminance(c lipgloss.Color) float64 { return theme.Luminance(theme.Color(c)) }

func isDark(c lipgloss.Color) bool { return theme.IsDark(theme.Color(c)) }

func contrastFg(bg lipgloss.Color) lipgloss.Color {
	return lipgloss.Color(theme.ContrastText(theme.Color(bg)))
}

func contrastRatio(a, b lipgloss.Color) float64 {
	return theme.ContrastRatio(theme.Color(a), theme.Color(b))
}

func readableText(preferred, bg lipgloss.Color, minimum float64) lipgloss.Color {
	return lipgloss.Color(theme.ReadableText(theme.Color(preferred), theme.Color(bg), minimum))
}

// legibleText is Legible for a color that must end up set: an empty one becomes
// black or white.
func legibleText(c, bg lipgloss.Color, minimum float64) lipgloss.Color {
	if c == "" {
		return contrastFg(bg)
	}
	return Legible(c, bg, minimum)
}

func modalSurface(t Theme) lipgloss.Color {
	if t.Overlay != "" {
		return t.Overlay
	}
	if isDark(t.Bg) {
		return adjustLightness(t.Bg, 0.06)
	}
	return adjustLightness(t.Bg, -0.06)
}

func focusLineBg(t Theme) lipgloss.Color {
	step := 0.04
	if !isDark(t.Bg) {
		step = -step
	}
	cur := t.Bg
	for range 16 {
		cur = adjustLightness(cur, step)
		if contrastRatio(cur, t.Bg) >= 1.5 {
			return cur
		}
	}
	if contrastRatio(t.Selected, t.Bg) >= 1.5 {
		return t.Selected
	}
	return cur
}

// selectionBgForRatio nudges bg's lightness until it reaches minRatio contrast
// against bg itself, so the selected-row highlight actually stands out instead
// of relying on a fixed delta that goes unnoticeable on some themes (a plain
// lightness bump on an already-light or already-dark background can land well
// under 2:1).
func selectionBgForRatio(bg lipgloss.Color, minRatio float64) lipgloss.Color {
	return lipgloss.Color(theme.SurfaceForRatio(theme.Color(bg), minRatio))
}

// shadowColor darkens bg until it clears shadowBgMinContrast against bg
// itself, always in the darkening direction regardless of theme — unlike
// selectionBgForRatio, a shadow should always read as "darker," not
// "further away," on both light and dark themes.
func shadowColor(bg lipgloss.Color) lipgloss.Color {
	const step = 0.03
	const maxSteps = 30
	cur := bg
	for range maxSteps {
		next := adjustLightness(cur, -step)
		if next == cur {
			break
		}
		cur = next
		if contrastRatio(cur, bg) >= shadowBgMinContrast {
			return cur
		}
	}
	return cur
}

// blendBg lerps a cell's currently-resolved background color toward target
// by alpha (0 = unchanged, 1 = fully target) — the per-cell color math a
// true alpha-blended shadow needs, as opposed to shadowColor's flat
// rectangle. existing is the ansi.Color already resolved for that cell by
// cellbuf (nil means the cell never had an explicit background set, i.e.
// it's showing the page's own default background — page fills in for it).
func blendBg(existing ansi.Color, page, target lipgloss.Color, alpha float64) ansi.RGBColor {
	var er, eg, eb float64
	if existing == nil {
		er, eg, eb, _ = hexToRGB(page)
	} else {
		r, g, b, _ := existing.RGBA()
		er, eg, eb = float64(r>>8)/255, float64(g>>8)/255, float64(b>>8)/255
	}
	tr, tg, tb, _ := hexToRGB(target)
	return ansi.RGBColor{
		R: uint8(clamp01(er+(tr-er)*alpha)*255 + 0.5),
		G: uint8(clamp01(eg+(tg-eg)*alpha)*255 + 0.5),
		B: uint8(clamp01(eb+(tb-eb)*alpha)*255 + 0.5),
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func mutedText(text, bg lipgloss.Color) lipgloss.Color {
	return lipgloss.Color(theme.MutedText(theme.Color(text), theme.Color(bg)))
}

func adjustLightness(c lipgloss.Color, delta float64) lipgloss.Color {
	return lipgloss.Color(theme.AdjustLightness(theme.Color(c), delta))
}
