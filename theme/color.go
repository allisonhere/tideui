package theme

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// RGB parses a "#rrggbb" or "#rgb" color into channels from 0 to 1. The short
// form needs its "#", since a bare "123" is an ANSI color number.
func RGB(c Color) (r, g, b float64, ok bool) {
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

// Luminance is the WCAG relative luminance of a color, 0 when it does not parse.
func Luminance(c Color) float64 {
	r, g, b, ok := RGB(c)
	if !ok {
		return 0
	}
	return 0.2126*srgbLinearize(r) + 0.7152*srgbLinearize(g) + 0.0722*srgbLinearize(b)
}

// IsDark reports whether a color is dark enough to want light text on it.
func IsDark(c Color) bool { return Luminance(c) < 0.179 }

// ContrastText returns white on a dark background and black on a light one.
func ContrastText(bg Color) Color {
	if IsDark(bg) {
		return Color("#ffffff")
	}
	return Color("#000000")
}

// ContrastRatio returns the WCAG contrast ratio between two colors, from 1
// (identical) to 21 (black on white). Unparseable colors return 1.
func ContrastRatio(a, b Color) float64 {
	la, lb := Luminance(a), Luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// ReadableText returns preferred when it clears minimum against bg, and
// otherwise the nearest of black or white that does.
func ReadableText(preferred, bg Color, minimum float64) Color {
	if preferred != "" && ContrastRatio(preferred, bg) >= minimum {
		return preferred
	}
	return ContrastText(bg)
}

// Legible returns c unchanged when it already reaches minimum contrast against
// bg, and otherwise moves its lightness (keeping hue and saturation) away from
// bg just far enough to reach it. Palettes copied from editor themes often use
// accent colors that are fine for syntax but under 4.5:1 as text; this keeps
// their identity while making text roles readable.
func Legible(c, bg Color, minimum float64) Color {
	if c == "" || ContrastRatio(c, bg) >= minimum {
		return c
	}
	step := 0.02
	if !IsDark(bg) {
		step = -step
	}
	cur := c
	for range 50 {
		cur = AdjustLightness(cur, step)
		if ContrastRatio(cur, bg) >= minimum {
			return cur
		}
	}
	return ContrastText(bg)
}

// MutedText returns a de-emphasized version of text that still clears the
// toolkit's floor for secondary content against bg.
func MutedText(text, bg Color) Color {
	delta := -0.20
	if !IsDark(bg) {
		delta = 0.20
	}
	candidate := AdjustLightness(text, delta)
	if ContrastRatio(candidate, bg) >= 3 {
		return candidate
	}
	return AdjustLightness(text, delta*0.6)
}

// AdjustLightness moves a color's HSL lightness by delta, clamped to [0,1].
func AdjustLightness(c Color, delta float64) Color {
	r, g, b, ok := RGB(c)
	if !ok {
		return c
	}
	h, s, l := rgbToHSL(r, g, b)
	l = math.Max(0, math.Min(1, l+delta))
	nr, ng, nb := hslToRGB(h, s, l)
	return Color(fmt.Sprintf("#%02x%02x%02x",
		uint8(math.Round(nr*255)), uint8(math.Round(ng*255)), uint8(math.Round(nb*255))))
}

// MixColors blends tint into base by amount, where 0 is base and 1 is tint.
func MixColors(base, tint Color, amount float64) Color {
	br, bg, bb, baseOK := RGB(base)
	tr, tg, tb, tintOK := RGB(tint)
	if !baseOK || !tintOK {
		return base
	}
	amount = max(0, min(1, amount))
	mix := func(a, b float64) int {
		return int(math.Round((a*(1-amount) + b*amount) * 255))
	}
	return Color(fmt.Sprintf("#%02x%02x%02x", mix(br, tr), mix(bg, tg), mix(bb, tb)))
}

// AccentReadableOn keeps an accent's hue while moving its lightness until it
// clears minRatio against bg. Unlike ReadableText it never falls back to black
// or white: an accent that loses its hue stops being an accent. A color that
// cannot reach the ratio is returned as close as it got.
func AccentReadableOn(accent, bg Color, minRatio float64) Color {
	if accent == "" {
		return ""
	}
	if _, _, _, ok := RGB(accent); !ok {
		return accent
	}
	if ContrastRatio(accent, bg) >= minRatio {
		return accent
	}
	const step = 0.06
	const maxSteps = 12
	direction := step
	if !IsDark(bg) {
		direction = -step
	}
	cur := accent
	for range maxSteps {
		next := AdjustLightness(cur, direction)
		if next == cur {
			break
		}
		cur = next
		if ContrastRatio(cur, bg) >= minRatio {
			return cur
		}
	}
	return cur
}

// SurfaceForRatio returns a color derived from bg that clears minRatio against
// it, for a status bar or overlay that would otherwise be invisible against the
// page behind it.
func SurfaceForRatio(bg Color, minRatio float64) Color {
	const step = 0.03
	const maxSteps = 30
	dir := step
	if !IsDark(bg) {
		dir = -step
	}
	cur := bg
	for range maxSteps {
		next := AdjustLightness(cur, dir)
		if next == cur {
			break
		}
		cur = next
		if ContrastRatio(cur, bg) >= minRatio {
			return cur
		}
	}
	return cur
}

// Contrast floors used by CorrectContrast. They are the floors the
// built-in themes already meet, so correcting a hand-tuned palette is close to
// a no-op and only a genuinely unreadable one is moved.
//
// The focused pane border is not among them: BuildStyles lifts that to
// paneFocusMinContrast when it renders, so a theme is free to hold a quieter
// accent and have the renderer brighten it in the one place it must dominate.
const (
	contrastText    = 4.5 // body text against its own background
	contrastAccent  = 3.0 // accents used as text or fills
	contrastChrome  = 1.3 // borders, which are meant to stay quiet
	contrastSurface = 2.0 // a bar or overlay lifted off the page behind it
)

// CorrectContrast nudges each color of t until it is readable against the
// theme's own background, and returns the corrected theme. It is safe to call
// on a theme that already passes: colors that clear their floor are returned
// untouched, so a hand-tuned palette is not repainted.
//
// Name and Bg are never changed: the background is the reference everything
// else is corrected against.
func CorrectContrast(t Theme) Theme {
	out := t
	out.Fg = ReadableText(t.Fg, t.Bg, contrastText)
	out.Dimmed = MutedText(out.Fg, t.Bg)
	out.BorderFocus = AccentReadableOn(t.BorderFocus, t.Bg, contrastAccent)
	out.Selected = AccentReadableOn(t.Selected, t.Bg, contrastAccent)
	out.OverlayBorder = AccentReadableOn(t.OverlayBorder, t.Bg, contrastAccent)
	out.Unread = AccentReadableOn(t.Unread, t.Bg, contrastAccent)
	out.Error = AccentReadableOn(t.Error, t.Bg, contrastAccent)
	out.Border = AccentReadableOn(t.Border, t.Bg, contrastChrome)

	// A status bar the same color as the page has no edge; lift it until it
	// reads as its own surface.
	if ContrastRatio(out.StatusBar, t.Bg) < 1.2 {
		out.StatusBar = SurfaceForRatio(t.Bg, contrastSurface)
		out.Overlay = out.StatusBar
	}
	out.StatusFg = ReadableText(t.StatusFg, out.StatusBar, contrastText)
	return out
}

// Hue returns a color's hue in degrees (0-360) and its saturation (0-1).
// ok is false for a color that is not a parseable hex value. A grayscale
// color reports a hue of 0 with a saturation of 0, which is what callers need
// to recognize a palette that has no color to vary.
func Hue(c Color) (degrees, saturation float64, ok bool) {
	r, g, b, ok := RGB(c)
	if !ok {
		return 0, 0, false
	}
	h, s, _ := rgbToHSL(r, g, b)
	return h * 360, s, true
}

// ShiftHue rotates a color around the color wheel by degrees, keeping its
// saturation and lightness. It is the companion to AdjustLightness for building
// a set of related colors — a graph's lanes, a chart's series — that belong to
// the same palette instead of being picked arbitrarily.
//
// A grayscale color has no hue to rotate and is returned unchanged, so a
// monochrome theme cannot be turned into a colorful one by accident.
func ShiftHue(c Color, degrees float64) Color {
	r, g, b, ok := RGB(c)
	if !ok {
		return c
	}
	h, s, l := rgbToHSL(r, g, b)
	if s == 0 {
		return c
	}
	// A whole number of turns is the identity. Returning the input avoids the
	// one-bit drift an RGB -> HSL -> RGB round trip would otherwise introduce.
	if math.Mod(degrees, 360) == 0 {
		return c
	}
	h = math.Mod(math.Mod(h+degrees/360, 1)+1, 1)
	nr, ng, nb := hslToRGB(h, s, l)
	return Color(fmt.Sprintf("#%02x%02x%02x",
		uint8(math.Round(nr*255)), uint8(math.Round(ng*255)), uint8(math.Round(nb*255))))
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
