package tideui

import "github.com/allisonhere/tideui/theme"

// The built-in palettes, defined with their sources and licenses in package
// theme and repeated here with Lip Gloss v1 colors.

// Catppuccin — https://github.com/catppuccin/palette (MIT).
var (
	// CatppuccinMocha is the Catppuccin Mocha palette.
	CatppuccinMocha = fromPalette(theme.CatppuccinMocha)
	// CatppuccinMacchiato is the Catppuccin Macchiato palette.
	CatppuccinMacchiato = fromPalette(theme.CatppuccinMacchiato)
	// CatppuccinFrappe is the Catppuccin Frappé palette.
	CatppuccinFrappe = fromPalette(theme.CatppuccinFrappe)
	// CatppuccinLatte is the Catppuccin Latte palette.
	CatppuccinLatte = fromPalette(theme.CatppuccinLatte)
)

// One Dark — https://github.com/Binaryify/OneDark-Pro (MIT).
var (
	// OneDark is the One Dark Pro palette.
	OneDark = fromPalette(theme.OneDark)
	// OneDarkDarker is the One Dark Pro Darker palette.
	OneDarkDarker = fromPalette(theme.OneDarkDarker)
)

// Tokyo Night — https://github.com/folke/tokyonight.nvim (Apache-2.0).
var (
	// TokyoNight is the Tokyo Night Night palette.
	TokyoNight = fromPalette(theme.TokyoNight)
	// TokyoNightStorm is the Tokyo Night Storm palette.
	TokyoNightStorm = fromPalette(theme.TokyoNightStorm)
	// TokyoNightMoon is the Tokyo Night Moon palette.
	TokyoNightMoon = fromPalette(theme.TokyoNightMoon)
	// TokyoNightDay is the Tokyo Night Day palette.
	TokyoNightDay = fromPalette(theme.TokyoNightDay)
)

// Dracula — https://github.com/dracula/dracula-theme (MIT).
var (
	// Dracula is the Dracula Dracula palette.
	Dracula = fromPalette(theme.Dracula)
	// DraculaAlucard is the Dracula Alucard palette.
	DraculaAlucard = fromPalette(theme.DraculaAlucard)
)

// GitHub — https://github.com/primer/github-vscode-theme (MIT).
var (
	// GithubDark is the GitHub Dark palette.
	GithubDark = fromPalette(theme.GithubDark)
	// GithubDarkDimmed is the GitHub Dark Dimmed palette.
	GithubDarkDimmed = fromPalette(theme.GithubDarkDimmed)
	// GithubLight is the GitHub Light palette.
	GithubLight = fromPalette(theme.GithubLight)
)

// Gruvbox — https://github.com/morhetz/gruvbox (MIT).
var (
	// GruvboxDark is the Gruvbox Dark palette.
	GruvboxDark = fromPalette(theme.GruvboxDark)
	// GruvboxLight is the Gruvbox Light palette.
	GruvboxLight = fromPalette(theme.GruvboxLight)
)

// Nord — https://github.com/nordtheme/nord (MIT).
var (
	// Nord is the Nord Nord palette.
	Nord = fromPalette(theme.Nord)
)

// Rosé Pine — https://github.com/rose-pine/neovim (MIT).
var (
	// RosePine is the Rosé Pine Main palette.
	RosePine = fromPalette(theme.RosePine)
	// RosePineMoon is the Rosé Pine Moon palette.
	RosePineMoon = fromPalette(theme.RosePineMoon)
	// RosePineDawn is the Rosé Pine Dawn palette.
	RosePineDawn = fromPalette(theme.RosePineDawn)
)

// Kanagawa — https://github.com/rebelot/kanagawa.nvim (MIT).
var (
	// KanagawaWave is the Kanagawa Wave palette.
	KanagawaWave = fromPalette(theme.KanagawaWave)
	// KanagawaDragon is the Kanagawa Dragon palette.
	KanagawaDragon = fromPalette(theme.KanagawaDragon)
	// KanagawaLotus is the Kanagawa Lotus palette.
	KanagawaLotus = fromPalette(theme.KanagawaLotus)
)

// Solarized — https://github.com/altercation/solarized (MIT).
var (
	// SolarizedDark is the Solarized Dark palette.
	SolarizedDark = fromPalette(theme.SolarizedDark)
	// SolarizedLight is the Solarized Light palette.
	SolarizedLight = fromPalette(theme.SolarizedLight)
)

// Selenized — https://github.com/jan-warchol/selenized (MIT).
var (
	// SelenizedDark is the Selenized Dark palette.
	SelenizedDark = fromPalette(theme.SelenizedDark)
	// SelenizedBlack is the Selenized Black palette.
	SelenizedBlack = fromPalette(theme.SelenizedBlack)
	// SelenizedLight is the Selenized Light palette.
	SelenizedLight = fromPalette(theme.SelenizedLight)
	// SelenizedWhite is the Selenized White palette.
	SelenizedWhite = fromPalette(theme.SelenizedWhite)
)

// Everforest — https://github.com/sainnhe/everforest (MIT).
var (
	// EverforestDark is the Everforest Dark palette.
	EverforestDark = fromPalette(theme.EverforestDark)
	// EverforestLight is the Everforest Light palette.
	EverforestLight = fromPalette(theme.EverforestLight)
)

// Nightfox — https://github.com/EdenEast/nightfox.nvim (MIT).
var (
	// Nightfox is the Nightfox Nightfox palette.
	Nightfox = fromPalette(theme.Nightfox)
	// Dayfox is the Nightfox Dayfox palette.
	Dayfox = fromPalette(theme.Dayfox)
	// Dawnfox is the Nightfox Dawnfox palette.
	Dawnfox = fromPalette(theme.Dawnfox)
	// Duskfox is the Nightfox Duskfox palette.
	Duskfox = fromPalette(theme.Duskfox)
	// Nordfox is the Nightfox Nordfox palette.
	Nordfox = fromPalette(theme.Nordfox)
	// Terafox is the Nightfox Terafox palette.
	Terafox = fromPalette(theme.Terafox)
	// Carbonfox is the Nightfox Carbonfox palette.
	Carbonfox = fromPalette(theme.Carbonfox)
)

// Ayu — https://github.com/ayu-theme/vscode-ayu (MIT).
var (
	// AyuDark is the Ayu Dark palette.
	AyuDark = fromPalette(theme.AyuDark)
	// AyuMirage is the Ayu Mirage palette.
	AyuMirage = fromPalette(theme.AyuMirage)
	// AyuLight is the Ayu Light palette.
	AyuLight = fromPalette(theme.AyuLight)
)

// Palenight — https://github.com/whizkydee/vscode-palenight-theme (MIT).
var (
	// Palenight is the Palenight Palenight palette.
	Palenight = fromPalette(theme.Palenight)
)

// Night Owl — https://github.com/sdras/night-owl-vscode-theme (MIT).
var (
	// NightOwl is the Night Owl Night Owl palette.
	NightOwl = fromPalette(theme.NightOwl)
	// NightOwlLight is the Night Owl Light palette.
	NightOwlLight = fromPalette(theme.NightOwlLight)
)

// SynthWave '84 — https://github.com/robb0wen/synthwave-vscode (MIT).
var (
	// Synthwave84 is the SynthWave '84 SynthWave '84 palette.
	Synthwave84 = fromPalette(theme.Synthwave84)
)

// Oxocarbon — https://github.com/nyoom-engineering/oxocarbon.nvim (MIT).
var (
	// OxocarbonDark is the Oxocarbon Dark palette.
	OxocarbonDark = fromPalette(theme.OxocarbonDark)
	// OxocarbonLight is the Oxocarbon Light palette.
	OxocarbonLight = fromPalette(theme.OxocarbonLight)
)

// Cyberdream — https://github.com/scottmckendry/cyberdream.nvim (MIT).
var (
	// Cyberdream is the Cyberdream Dark palette.
	Cyberdream = fromPalette(theme.Cyberdream)
	// CyberdreamLight is the Cyberdream Light palette.
	CyberdreamLight = fromPalette(theme.CyberdreamLight)
)

// Retro and original palettes.
var (
	// MagentaGeode is an original dark mineral palette: deep plum with polished
	// magenta, fuchsia and violet highlights.
	MagentaGeode = fromPalette(theme.MagentaGeode)
	// CoralSunset is an original dark coastal-sunset palette: coral, salmon,
	// peach and rose-gold over a muted dusk purple.
	CoralSunset = fromPalette(theme.CoralSunset)
	// LavenderFieldsForever is an original gentle lilac palette with heather
	// purple and soft violet accents over readable neutral text.
	LavenderFieldsForever = fromPalette(theme.LavenderFieldsForever)
	// VT100 is a classic green phosphor palette on black, with dim and bright
	// green levels. It is an aesthetic preset, not a CRT effect.
	VT100 = fromPalette(theme.VT100)
	// VT52 is an amber-monitor-inspired palette: warm golden text on charcoal
	// black with muted bronze accents and ASCII presentation. It is an aesthetic
	// preset, not a claim about the colors of any historical VT52 display.
	VT52 = fromPalette(theme.VT52)
)

// BuiltinThemes contains the palettes supplied by the library, grouped by
// family. The first entry is the default for unknown names.
var BuiltinThemes = func() []Theme {
	out := make([]Theme, len(theme.Builtin))
	for i, p := range theme.Builtin {
		out[i] = fromPalette(p)
	}
	return out
}()
