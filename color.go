package tideui

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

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

// hexToRGB parses "#rrggbb" and the short "#rgb". The short form needs its "#",
// since a bare "123" is an ANSI color number.
func hexToRGB(c lipgloss.Color) (r, g, b float64, ok bool) {
	s := strings.TrimPrefix(string(c), "#")
	if len(s) == 3 && len(c) == 4 {
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	}
	if len(s) != 6 {
		return
	}
	ri, e1 := strconv.ParseUint(s[0:2], 16, 8)
	gi, e2 := strconv.ParseUint(s[2:4], 16, 8)
	bi, e3 := strconv.ParseUint(s[4:6], 16, 8)
	if e1 != nil || e2 != nil || e3 != nil {
		return
	}
	return float64(ri) / 255, float64(gi) / 255, float64(bi) / 255, true
}

func srgbLinearize(v float64) float64 {
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func luminance(c lipgloss.Color) float64 {
	r, g, b, ok := hexToRGB(c)
	if !ok {
		return 0
	}
	return 0.2126*srgbLinearize(r) + 0.7152*srgbLinearize(g) + 0.0722*srgbLinearize(b)
}

func isDark(c lipgloss.Color) bool { return luminance(c) < 0.179 }

func contrastFg(bg lipgloss.Color) lipgloss.Color {
	if isDark(bg) {
		return lipgloss.Color("#ffffff")
	}
	return lipgloss.Color("#000000")
}

func contrastRatio(a, b lipgloss.Color) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

func readableText(preferred, bg lipgloss.Color, minimum float64) lipgloss.Color {
	if preferred != "" && contrastRatio(preferred, bg) >= minimum {
		return preferred
	}
	return contrastFg(bg)
}

// Legible returns c unchanged when it already reaches minimum contrast against
// bg, and otherwise moves its lightness (keeping hue and saturation) away from
// bg just far enough to reach it. Palettes copied from editor themes often use
// accent colors that are fine for syntax but under 4.5:1 as text; this keeps
// their identity while making text roles readable.
func Legible(c, bg lipgloss.Color, minimum float64) lipgloss.Color {
	if c == "" || contrastRatio(c, bg) >= minimum {
		return c
	}
	step := 0.02
	if !isDark(bg) {
		step = -step
	}
	cur := c
	for range 50 {
		cur = adjustLightness(cur, step)
		if contrastRatio(cur, bg) >= minimum {
			return cur
		}
	}
	return contrastFg(bg)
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
	const step = 0.03
	const maxSteps = 30
	dir := step
	if !isDark(bg) {
		dir = -step
	}
	cur := bg
	for range maxSteps {
		next := adjustLightness(cur, dir)
		if next == cur {
			break
		}
		cur = next
		if contrastRatio(cur, bg) >= minRatio {
			return cur
		}
	}
	return cur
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
	delta := -0.20
	if !isDark(bg) {
		delta = 0.20
	}
	candidate := adjustLightness(text, delta)
	if contrastRatio(candidate, bg) >= 3 {
		return candidate
	}
	return adjustLightness(text, delta*0.6)
}

func rgbToHSL(r, g, b float64) (h, s, l float64) {
	hi := math.Max(r, math.Max(g, b))
	lo := math.Min(r, math.Min(g, b))
	l = (hi + lo) / 2
	if hi == lo {
		return 0, 0, l
	}
	d := hi - lo
	if l > 0.5 {
		s = d / (2 - hi - lo)
	} else {
		s = d / (hi + lo)
	}
	switch hi {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	case b:
		h = (r-g)/d + 4
	}
	return h / 6, s, l
}

func hue2rgb(p, q, t float64) float64 {
	if t < 0 {
		t++
	}
	if t > 1 {
		t--
	}
	switch {
	case t < 1.0/6:
		return p + (q-p)*6*t
	case t < 0.5:
		return q
	case t < 2.0/3:
		return p + (q-p)*(2.0/3-t)*6
	default:
		return p
	}
}

func hslToRGB(h, s, l float64) (r, g, b float64) {
	if s == 0 {
		return l, l, l
	}
	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q
	return hue2rgb(p, q, h+1.0/3), hue2rgb(p, q, h), hue2rgb(p, q, h-1.0/3)
}

func adjustLightness(c lipgloss.Color, delta float64) lipgloss.Color {
	r, g, b, ok := hexToRGB(c)
	if !ok {
		return c
	}
	h, s, l := rgbToHSL(r, g, b)
	l = math.Max(0, math.Min(1, l+delta))
	nr, ng, nb := hslToRGB(h, s, l)
	return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x",
		uint8(math.Round(nr*255)), uint8(math.Round(ng*255)), uint8(math.Round(nb*255))))
}
