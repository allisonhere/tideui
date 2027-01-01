package tideui

import (
	"github.com/allisonhere/tideui/theme"
	"github.com/charmbracelet/lipgloss"
)

const (
	// ThemeNameVT52 identifies the ASCII-style amber terminal theme.
	ThemeNameVT52 = theme.NameVT52
	// ThemeNameVT100 identifies the green phosphor terminal theme.
	ThemeNameVT100 = theme.NameVT100
)

// Theme contains the semantic colors used by the shell and its components.
type Theme struct {
	Name          string         // identifier used by ThemeByName and ThemePicker
	Bg            lipgloss.Color // pane background
	Fg            lipgloss.Color // primary text
	Border        lipgloss.Color // unfocused pane border and inactive tab header background
	BorderFocus   lipgloss.Color // focused pane border, active tab header background, and accent highlight
	Selected      lipgloss.Color // selected list item background (falls back to BorderFocus)
	Unread        lipgloss.Color // badge / unread-count foreground
	Dimmed        lipgloss.Color // muted text; the renderer raises contrast if the raw value fails WCAG 3:1
	StatusBar     lipgloss.Color // status bar background
	StatusFg      lipgloss.Color // status bar text
	Error         lipgloss.Color // error text in the status bar
	Overlay       lipgloss.Color // modal background; defaults to a lightness-adjusted Bg when empty
	OverlayBorder lipgloss.Color // modal border; falls back to Border when empty

	// Family and Variant group related palettes in pickers, e.g. "Catppuccin"
	// and "Mocha". Both may be empty for a theme that stands alone.
	Family  string
	Variant string

	// Optional semantic roles. An empty role falls back to a color the theme
	// already has (see the *Color accessors), so a Theme literal that sets only
	// the fields above keeps working.
	Success lipgloss.Color // confirmations and "ok" states
	Warning lipgloss.Color // cautions
	Link    lipgloss.Color // hyperlinks
	Quote   lipgloss.Color // quoted text
	Match   lipgloss.Color // search matches
	Tag     lipgloss.Color // tags and pills
	Cursor  lipgloss.Color // text cursor and focus-line marker
}

// ThemeOverrides replaces presentation colors without requiring a new theme.
// Empty fields keep the theme's own color.
type ThemeOverrides struct {
	Background lipgloss.Color
	Foreground lipgloss.Color // body and status bar text
	Accent     lipgloss.Color // focus, selection and modal border

	Border   lipgloss.Color // unfocused borders
	Selected lipgloss.Color // selection, in place of Accent
	Surface  lipgloss.Color // status bar and modal background
	Muted    lipgloss.Color
	Unread   lipgloss.Color
	Error    lipgloss.Color
	Success  lipgloss.Color
	Warning  lipgloss.Color
	Link     lipgloss.Color
	Quote    lipgloss.Color
	Match    lipgloss.Color
	Tag      lipgloss.Color
	Cursor   lipgloss.Color
}

// Apply returns base with each non-empty override applied. Colors are taken as
// given, except that status bar text stays readable on an overridden Surface.
func (o ThemeOverrides) Apply(base Theme) Theme {
	out := base
	if o.Background != "" {
		out.Bg = o.Background
	}
	if o.Foreground != "" {
		out.Fg = o.Foreground
		out.StatusFg = o.Foreground
	}
	if o.Accent != "" {
		out.BorderFocus = o.Accent
		out.Selected = o.Accent
		out.OverlayBorder = o.Accent
	}
	if o.Surface != "" {
		out.StatusBar = o.Surface
		out.Overlay = o.Surface
		out.StatusFg = Legible(out.StatusFg, o.Surface, 4.5)
	}
	for _, field := range []struct {
		override lipgloss.Color
		target   *lipgloss.Color
	}{
		{o.Border, &out.Border}, {o.Selected, &out.Selected}, {o.Muted, &out.Dimmed},
		{o.Unread, &out.Unread}, {o.Error, &out.Error}, {o.Success, &out.Success},
		{o.Warning, &out.Warning}, {o.Link, &out.Link}, {o.Quote, &out.Quote},
		{o.Match, &out.Match}, {o.Tag, &out.Tag}, {o.Cursor, &out.Cursor},
	} {
		if field.override != "" {
			*field.target = field.override
		}
	}
	return out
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
func (t Theme) IsLight() bool { return !isDark(t.Bg) }

// palette is t without its Lip Gloss types, for the maths in package theme.
func (t Theme) palette() theme.Theme {
	return theme.Theme{
		Name: t.Name, Family: t.Family, Variant: t.Variant,
		Bg:            theme.Color(t.Bg),
		Fg:            theme.Color(t.Fg),
		Border:        theme.Color(t.Border),
		BorderFocus:   theme.Color(t.BorderFocus),
		Selected:      theme.Color(t.Selected),
		Unread:        theme.Color(t.Unread),
		Dimmed:        theme.Color(t.Dimmed),
		StatusBar:     theme.Color(t.StatusBar),
		StatusFg:      theme.Color(t.StatusFg),
		Error:         theme.Color(t.Error),
		Overlay:       theme.Color(t.Overlay),
		OverlayBorder: theme.Color(t.OverlayBorder),
		Success:       theme.Color(t.Success),
		Warning:       theme.Color(t.Warning),
		Link:          theme.Color(t.Link),
		Quote:         theme.Color(t.Quote),
		Match:         theme.Color(t.Match),
		Tag:           theme.Color(t.Tag),
		Cursor:        theme.Color(t.Cursor),
	}
}

func fromPalette(p theme.Theme) Theme {
	return Theme{
		Name: p.Name, Family: p.Family, Variant: p.Variant,
		Bg:            lipgloss.Color(p.Bg),
		Fg:            lipgloss.Color(p.Fg),
		Border:        lipgloss.Color(p.Border),
		BorderFocus:   lipgloss.Color(p.BorderFocus),
		Selected:      lipgloss.Color(p.Selected),
		Unread:        lipgloss.Color(p.Unread),
		Dimmed:        lipgloss.Color(p.Dimmed),
		StatusBar:     lipgloss.Color(p.StatusBar),
		StatusFg:      lipgloss.Color(p.StatusFg),
		Error:         lipgloss.Color(p.Error),
		Overlay:       lipgloss.Color(p.Overlay),
		OverlayBorder: lipgloss.Color(p.OverlayBorder),
		Success:       lipgloss.Color(p.Success),
		Warning:       lipgloss.Color(p.Warning),
		Link:          lipgloss.Color(p.Link),
		Quote:         lipgloss.Color(p.Quote),
		Match:         lipgloss.Color(p.Match),
		Tag:           lipgloss.Color(p.Tag),
		Cursor:        lipgloss.Color(p.Cursor),
	}
}

// ModalSurface is the background modals are drawn on: Overlay, or Bg moved
// slightly in lightness when the theme sets none.
func (t Theme) ModalSurface() lipgloss.Color { return lipgloss.Color(t.palette().ModalSurface()) }

// On returns t for text on another surface: Bg is that surface, Fg is readable
// on it, and the *Color accessors correct against it, so
// t.On(t.ModalSurface()).LinkColor() is a link color for a modal. An empty
// surface returns t unchanged.
func (t Theme) On(surface lipgloss.Color) Theme {
	return fromPalette(t.palette().On(theme.Color(surface)))
}

// SuccessColor is Success (Unread when unset), readable on Bg at 4.5:1.
func (t Theme) SuccessColor() lipgloss.Color { return lipgloss.Color(t.palette().SuccessColor()) }

// WarningColor is Warning (Error when unset), readable on Bg at 4.5:1.
func (t Theme) WarningColor() lipgloss.Color { return lipgloss.Color(t.palette().WarningColor()) }

// ErrorColor is Error readable on Bg at 4.5:1.
func (t Theme) ErrorColor() lipgloss.Color { return lipgloss.Color(t.palette().ErrorColor()) }

// LinkColor is Link (BorderFocus when unset), readable on Bg at 4.5:1.
func (t Theme) LinkColor() lipgloss.Color { return lipgloss.Color(t.palette().LinkColor()) }

// QuoteColor is Quote (Dimmed when unset), readable on Bg at 4.5:1.
func (t Theme) QuoteColor() lipgloss.Color { return lipgloss.Color(t.palette().QuoteColor()) }

// TagColor is Tag (BorderFocus when unset), readable on Bg at 4.5:1.
func (t Theme) TagColor() lipgloss.Color { return lipgloss.Color(t.palette().TagColor()) }

// UnreadColor is Unread readable on Bg at 4.5:1.
func (t Theme) UnreadColor() lipgloss.Color { return lipgloss.Color(t.palette().UnreadColor()) }

// MatchColor is Match (BorderFocus when unset), visible on Bg at 3:1.
func (t Theme) MatchColor() lipgloss.Color { return lipgloss.Color(t.palette().MatchColor()) }

// CursorColor is Cursor (Fg when unset), visible on Bg at 3:1.
func (t Theme) CursorColor() lipgloss.Color { return lipgloss.Color(t.palette().CursorColor()) }

// UsesASCII reports whether this theme uses plain terminal presentation.
func (t Theme) UsesASCII() bool { return t.Name == ThemeNameVT52 }

// ThemeByName returns a built-in theme by name, falling back to Catppuccin Mocha.
func ThemeByName(name string) (Theme, bool) {
	for _, t := range BuiltinThemes {
		if t.Name == name {
			return t, true
		}
	}
	return BuiltinThemes[0], false
}
