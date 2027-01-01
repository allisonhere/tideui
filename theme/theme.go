// Package theme holds the Tide palettes and the color maths that keeps them
// readable. It imports only the standard library, so an application can use the
// themes with any version of Bubble Tea or Lip Gloss, or with neither. Package
// tideui wraps it for Lip Gloss v1.
package theme

const (
	// NameVT52 identifies the ASCII-style amber terminal theme.
	NameVT52 = "vt52"
	// NameVT100 identifies the green phosphor terminal theme.
	NameVT100 = "vt100"
)

// Color is a "#rrggbb" string. Convert it to the color type of the rendering
// library in use, for example lipgloss.Color(string(c)). An empty Color is unset.
type Color string

// Theme contains the semantic colors used by the shell and its components.
type Theme struct {
	Name          string // identifier used by ByName and by pickers
	Bg            Color  // pane background
	Fg            Color  // primary text
	Border        Color  // unfocused pane border and inactive tab header background
	BorderFocus   Color  // focused pane border, active tab header background, and accent highlight
	Selected      Color  // selected list item background (falls back to BorderFocus)
	Unread        Color  // badge / unread-count foreground
	Dimmed        Color  // muted text; the renderer raises contrast if the raw value fails WCAG 3:1
	StatusBar     Color  // status bar background
	StatusFg      Color  // status bar text
	Error         Color  // error text in the status bar
	Overlay       Color  // modal background; defaults to a lightness-adjusted Bg when empty
	OverlayBorder Color  // modal border; falls back to Border when empty

	// Family and Variant group related palettes in pickers, e.g. "Catppuccin"
	// and "Mocha". Both may be empty for a theme that stands alone.
	Family  string
	Variant string

	// Optional semantic roles. An empty role falls back to a color the theme
	// already has (see the *Color accessors), so a Theme literal that sets only
	// the fields above keeps working.
	Success Color // confirmations and "ok" states
	Warning Color // cautions
	Link    Color // hyperlinks
	Quote   Color // quoted text
	Match   Color // search matches
	Tag     Color // tags and pills
	Cursor  Color // text cursor and focus-line marker
}

// Label is the human-readable name pickers show: the family and variant, or the
// Name when the theme has no family.
func (t Theme) Label() string {
	switch {
	case t.Family == "":
		return t.Name
	case t.Variant == "" || t.Variant == t.Family:
		return t.Family
	}
	return t.Family + " " + t.Variant
}

// IsLight reports whether the theme has a light background.
func (t Theme) IsLight() bool { return !IsDark(t.Bg) }

func firstColor(c, fallback Color) Color {
	if c != "" {
		return c
	}
	return fallback
}

// textRole resolves an optional role color to text that is readable on the
// theme background: the palette's own color, lightness-adjusted by Legible when
// it falls under minimum contrast.
func (t Theme) textRole(c, fallback Color, minimum float64) Color {
	return Legible(firstColor(c, fallback), t.Bg, minimum)
}

// ModalSurface is the background modals are drawn on: Overlay, or Bg moved
// slightly in lightness when the theme sets none.
func (t Theme) ModalSurface() Color {
	switch {
	case t.Overlay != "":
		return t.Overlay
	case IsDark(t.Bg):
		return AdjustLightness(t.Bg, 0.06)
	}
	return AdjustLightness(t.Bg, -0.06)
}

// On returns t for text on another surface: Bg is that surface, Fg is readable
// on it, and the *Color accessors correct against it, so
// t.On(t.ModalSurface()).LinkColor() is a link color for a modal. An empty
// surface returns t unchanged.
func (t Theme) On(surface Color) Theme {
	if surface == "" {
		return t
	}
	t.Bg = surface
	t.Fg = Legible(t.Fg, surface, contrastText)
	return t
}

// SuccessColor is Success (Unread when unset), readable on Bg at 4.5:1.
func (t Theme) SuccessColor() Color { return t.textRole(t.Success, t.Unread, 4.5) }

// WarningColor is Warning (Error when unset), readable on Bg at 4.5:1.
func (t Theme) WarningColor() Color { return t.textRole(t.Warning, t.Error, 4.5) }

// ErrorColor is Error readable on Bg at 4.5:1.
func (t Theme) ErrorColor() Color { return t.textRole(t.Error, t.Fg, 4.5) }

// LinkColor is Link (BorderFocus when unset), readable on Bg at 4.5:1.
func (t Theme) LinkColor() Color { return t.textRole(t.Link, t.BorderFocus, 4.5) }

// QuoteColor is Quote (Dimmed when unset), readable on Bg at 4.5:1.
func (t Theme) QuoteColor() Color { return t.textRole(t.Quote, t.Dimmed, 4.5) }

// TagColor is Tag (BorderFocus when unset), readable on Bg at 4.5:1.
func (t Theme) TagColor() Color { return t.textRole(t.Tag, t.BorderFocus, 4.5) }

// UnreadColor is Unread readable on Bg at 4.5:1.
func (t Theme) UnreadColor() Color { return t.textRole(t.Unread, t.Fg, 4.5) }

// MatchColor is Match (BorderFocus when unset), visible on Bg at 3:1.
func (t Theme) MatchColor() Color { return t.textRole(t.Match, t.BorderFocus, 3) }

// CursorColor is Cursor (Fg when unset), visible on Bg at 3:1.
func (t Theme) CursorColor() Color { return t.textRole(t.Cursor, t.Fg, 3) }

// UsesASCII reports whether this theme uses plain terminal presentation.
func (t Theme) UsesASCII() bool { return t.Name == NameVT52 }

// ByName returns a built-in theme by name, falling back to Catppuccin Mocha.
func ByName(name string) (Theme, bool) {
	for _, theme := range Builtin {
		if theme.Name == name {
			return theme, true
		}
	}
	return Builtin[0], false
}
