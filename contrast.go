package tideui

import (
	"github.com/allisonhere/tideui/theme"
	"github.com/charmbracelet/lipgloss"
)

// Contrast correction, exported so applications building a Theme from a source
// they do not control — a desktop palette, a user's config file — can hold it
// to the same readability floors the built-in themes meet, instead of each one
// carrying its own copy of the colour maths.

// IsDark reports whether a colour is dark enough to want light text on it.
func IsDark(c lipgloss.Color) bool { return isDark(c) }

// ContrastRatio returns the WCAG contrast ratio between two colours, from 1
// (identical) to 21 (black on white). Unparseable colours return 1.
func ContrastRatio(a, b lipgloss.Color) float64 { return contrastRatio(a, b) }

// ReadableText returns preferred when it clears minimum against bg, and
// otherwise the nearest of black or white that does.
func ReadableText(preferred, bg lipgloss.Color, minimum float64) lipgloss.Color {
	return readableText(preferred, bg, minimum)
}

// Legible returns c unchanged when it already reaches minimum contrast against
// bg, and otherwise moves its lightness (keeping hue and saturation) away from
// bg just far enough to reach it. Palettes copied from editor themes often use
// accent colors that are fine for syntax but under 4.5:1 as text; this keeps
// their identity while making text roles readable.
func Legible(c, bg lipgloss.Color, minimum float64) lipgloss.Color {
	return lipgloss.Color(theme.Legible(theme.Color(c), theme.Color(bg), minimum))
}

// MutedText returns a de-emphasised version of text that still clears the
// toolkit's floor for secondary content against bg.
func MutedText(text, bg lipgloss.Color) lipgloss.Color { return mutedText(text, bg) }

// AdjustLightness moves a colour's HSL lightness by delta, clamped to [0,1].
func AdjustLightness(c lipgloss.Color, delta float64) lipgloss.Color {
	return adjustLightness(c, delta)
}

// MixColors blends tint into base by amount, where 0 is base and 1 is tint.
func MixColors(base, tint lipgloss.Color, amount float64) lipgloss.Color {
	return lipgloss.Color(theme.MixColors(theme.Color(base), theme.Color(tint), amount))
}

// AccentReadableOn keeps an accent's hue while moving its lightness until it
// clears minRatio against bg. Unlike ReadableText it never falls back to black
// or white: an accent that loses its hue stops being an accent. A colour that
// cannot reach the ratio is returned as close as it got.
func AccentReadableOn(accent, bg lipgloss.Color, minRatio float64) lipgloss.Color {
	return lipgloss.Color(theme.AccentReadableOn(theme.Color(accent), theme.Color(bg), minRatio))
}

// SurfaceForRatio returns a colour derived from bg that clears minRatio against
// it, for a status bar or overlay that would otherwise be invisible against the
// page behind it.
func SurfaceForRatio(bg lipgloss.Color, minRatio float64) lipgloss.Color {
	return selectionBgForRatio(bg, minRatio)
}

// CorrectThemeContrast nudges each colour of t until it is readable against the
// theme's own background, and returns the corrected theme. It is safe to call
// on a theme that already passes: colours that clear their floor are returned
// untouched, so a hand-tuned palette is not repainted.
//
// Name and Bg are never changed: the background is the reference everything
// else is corrected against.
func CorrectThemeContrast(t Theme) Theme {
	return fromPalette(theme.CorrectContrast(t.palette()))
}

// Hue returns a colour's hue in degrees (0-360) and its saturation (0-1).
// ok is false for a colour that is not a parseable hex value. A greyscale
// colour reports a hue of 0 with a saturation of 0, which is what callers need
// to recognise a palette that has no colour to vary.
func Hue(c lipgloss.Color) (degrees, saturation float64, ok bool) {
	return theme.Hue(theme.Color(c))
}

// ShiftHue rotates a colour around the colour wheel by degrees, keeping its
// saturation and lightness. It is the companion to AdjustLightness for building
// a set of related colours — a graph's lanes, a chart's series — that belong to
// the same palette instead of being picked arbitrarily.
//
// A greyscale colour has no hue to rotate and is returned unchanged, so a
// monochrome theme cannot be turned into a colourful one by accident.
func ShiftHue(c lipgloss.Color, degrees float64) lipgloss.Color {
	return lipgloss.Color(theme.ShiftHue(theme.Color(c), degrees))
}
