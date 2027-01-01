# tideui

**A themeable, multi-pane terminal UI toolkit for [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [Lipgloss](https://github.com/charmbracelet/lipgloss).**

`tideui` renders application-provided content inside themed pane shells, status
bars, and overlays. It is deliberately *view-oriented*: your application keeps
its own Bubble Tea model, key routing, persistence, and viewport state — you
hand `tideui` strings and dimensions, and it returns a framed, themed view.

![tideui three-pane layout and theme picker](./screen.png)

## Lineage

The three-pane layout, theme-preview workflow, and themed modal language began
in [Tide](https://github.com/allisonhere/tide), a terminal RSS reader, and were
refined in [TideMail](https://github.com/allisonhere/tidemail), a keyboard-first
email client, and grew its workspace and plugin layer in
[TideDeck](https://github.com/allisonhere/tidedeck), a terminal dashboard.
`tideui` packages those reusable primitives for any Bubble Tea application.

## Install

```bash
go get github.com/allisonhere/tideui
```

## Demos

From a copy of this repository, open all the demos from one list:

```bash
go run ./cmd/demo
```

Quitting a demo goes back to the list. Each one also runs on its own:

| Command | Shows |
|---|---|
| `go run ./cmd/layouts` | The five pane layouts, overlays, density and resizing |
| `go run ./cmd/spinners` | Every spinner, for progress and for waiting |
| `go run ./cmd/tidemotion-lab` | Animation: springs, particles, live graphs |

They share the same keys: numbers choose what to show, `tab` goes to the next
part, arrows move, `space` pauses anything that is moving, `t` opens the theme
picker, `esc` closes it, and `q` quits. The theme chosen in the list carries over
to the demos.

## Features

- **Five layout modes** — `StackedRight`, `ThreeColumn`, `SidebarOnly`, `Tabbed`, and `Floating`, each with tunable ratios.
- **55 built-in themes** in 24 families (Catppuccin, Nord, Dracula, Gruvbox, and more) with per-field background/foreground/accent overrides.
- **Themed chrome** — pane headers, status bars, centered modal overlays, and a ready-made theme picker.
- **Soft modal panels** — Tide-family modal chrome with embedded border titles, quiet hint footers, and rail-focused rows.
- **Full-border pane focus** — every pane renders a 4-sided border colored by focus state, contrast-boosted to a 7:1 floor (square or round corners) so the focused pane is never hard to spot.
- **List primitives** — single-line `Row` and multi-line `Block` with selected/muted states.
- **Per-pane scrolling** via `Pane.ScrollOffset` and the `PaneScroller` helper.
- **Resizable panes** via the `PaneRatio` helper, for shift+arrow-style ratio adjustment.
- **Density + accessibility** — compact/comfortable spacing and a VT52 ASCII mode.
- **Bounded output** — never exceeds the requested terminal dimensions, down to tiny windows.
- **Terminal background control** — exposes the escape sequences so the app, not the library, writes to the terminal.
- **A workspace layer** — panes, focus traversal, zoom, peek, tab stacks, presets, undo/redo, mouse routing and versioned persistence, for an application that wants the whole shell rather than one framed view.
- **Chrome primitives** — headers, footers, tabs, badges, key capsules, metrics, gauges, sparklines and list rows, in three densities.
- **Semantic color** — tones (`good`, `warning`, `danger`, `muted`, `accent`) resolved from the host's theme, plus contrast correction and hue helpers for themes an application builds itself.
- **Pictures in a pane** — half-block rendering everywhere, with a kitty/Ghostty placeholder transport behind a capability gate.
- **Layout themes and per-pane styling** — density, gauges, sparklines and full themes per pane, with the workspace-wide chrome intact.
- **A help browser** — searchable, with categories, for an application's keys and commands.
- **Spinners** — 33 of them, for progress and for waiting, in the optional `spinners` package.
- **Motion** — springs, transitions and drawing surfaces for animation, in the optional and experimental `motion` package.

## Quick start

```go
import "github.com/allisonhere/tideui"

theme, _ := tideui.ThemeByName("catppuccin-mocha")
renderer := tideui.NewRenderer(theme, tideui.StyleOptions{Density: tideui.Compact})

view := renderer.Render(tideui.Layout{
    Width: 80, Height: 24, Mode: tideui.StackedRight,
    Panes: [3]tideui.Pane{
        {Title: "Sidebar", Content: "Item one\nItem two", Focused: true},
        {Title: "List",    Content: "Welcome to tideui"},
        {Title: "Preview", Content: "Application-owned content."},
    },
    Status: &tideui.StatusBar{Left: "ready", Right: "? help"},
})
```

## Bubble Tea integration

`tideui` owns no model state. Track dimensions and theme in your own model and
build a renderer in `View`:

```go
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    if size, ok := msg.(tea.WindowSizeMsg); ok {
        m.width, m.height = size.Width, size.Height
    }
    return m, nil
}

func (m model) View() string {
    r := tideui.NewRenderer(m.theme, tideui.StyleOptions{Density: m.density})
    return r.Render(tideui.Layout{
        Width: m.width, Height: m.height, Mode: tideui.ThreeColumn,
        Panes: m.panes(),
    })
}
```

## Layout modes

| Mode | Description | Ratio fields |
|---|---|---|
| `StackedRight` | Pane 0 sidebar; panes 1 & 2 stacked on the right | `SidebarRatio`, `UpperRightRatio` |
| `ThreeColumn` | All three panes side by side | `ColumnRatios` |
| `SidebarOnly` | Pane 0 sidebar; pane 1 full-height main (pane 2 unused) | `SidebarRatio` |
| `Tabbed` | Tab bar on top; the focused pane fills the area below | — |
| `Floating` | Pane 0 as background; panes 1 & 2 as floating panels | `FloatWidthRatio`, `FloatHeightRatio` |

```go
layout.Mode = tideui.StackedRight
layout.SidebarRatio, layout.UpperRightRatio = 0.30, 0.45

layout.Mode, layout.ColumnRatios = tideui.ThreeColumn, [3]float64{2, 3, 5}
```

In `Tabbed` mode the first `Focused` pane selects the active tab (falling back to
pane 0). All ratio fields default to sensible values when left zero.

Set `Pane.HideHeader` to leave out a pane's title row and give the row to its
content. `Tabbed` keeps its tab bar either way.

`Layout.PaneAt` turns a mouse position into the pane drawn there:

```go
if hit, ok := layout.PaneAt(msg.X, msg.Y); ok {
    m.focused = hit.Pane
    if hit.Content {
        m.selectRow(hit.Y + layout.Panes[hit.Pane].ScrollOffset)
    }
}
```

## Theming

```go
theme, ok := tideui.ThemeByName("nord")   // false if unknown
for _, t := range tideui.BuiltinThemes { /* ... */ }
```

`BuiltinThemes` holds 55 themes in 24 families (Catppuccin, Tokyo Night, Rosé
Pine, Gruvbox, Solarized, Selenized, Nightfox, Kanagawa, Ayu, GitHub, Nord,
Dracula, One Dark Pro and more), grouped so that variants of a family are
adjacent. The palettes are copied from each upstream project's source, with their
licenses, and are defined in `theme/collection.go`. `Theme.Family` and
`Theme.Variant` label them for pickers, and `Theme.Label()` joins the two.

Besides the twelve core colors, a theme can carry optional `Success`,
`Warning`, `Link`, `Quote`, `Match`, `Tag` and `Cursor` roles. The
`SuccessColor()`, `WarningColor()`, `LinkColor()`, `QuoteColor()`, `TagColor()`,
`MatchColor()` and `CursorColor()` accessors return the role (or a color the
theme already has when it is unset), lightness-adjusted by `Legible` to 4.5:1
on the background (3:1 for match and cursor). Palette values are never edited;
only the accessors adjust.

For text on another surface, take the theme `On` it first:

```go
modal := theme.On(theme.ModalSurface())
link := lipgloss.NewStyle().Foreground(modal.LinkColor())
```

Override individual colors without forking a palette:

```go
theme = tideui.ThemeOverrides{
    Accent: "#f5c2e7",
    Link:   "#89dceb",
}.Apply(tideui.CatppuccinMocha)
```

Every color can be overridden; `Surface` sets the status bar and modals together.

### Themes without Bubble Tea or Lip Gloss v1

The palettes and contrast helpers live in `tideui/theme`, which imports only the
standard library. Its colors are plain `"#rrggbb"` strings, so an application on
Bubble Tea v2, or on neither library, can share the same themes:

```go
import (
    "charm.land/lipgloss/v2"
    "github.com/allisonhere/tideui/theme"
)

t, _ := theme.ByName("nord")
bg := lipgloss.Color(string(t.Bg))
```

`tideui` wraps that package, so add or change a palette in `theme/collection.go`.
A new palette also needs an entry in `theme.Builtin`.

`Theme.UsesASCII()` reports VT52 mode (ASCII-only glyphs) so callers can adapt.
`StyleOptions{Density: tideui.Comfortable}` adds spacing; `Compact` removes it.

## Pane borders

Every pane renders a full 4-sided border, colored by theme `Border` when
idle and `BorderFocus` (or `Pane.Accent`, if set) when focused. The focused
color is nudged to clear a 7:1 contrast floor against the theme background,
and the selected-row background (`Styles.ItemSelected`) is nudged to a 3:1
floor — both walk up in lightness steps rather than relying on a fixed
delta, so neither goes unnoticeable on unusually light or dark themes.

Corners default to square; opt into rounded corners per-renderer:

```go
tideui.NewRenderer(theme, tideui.StyleOptions{PaneCorners: tideui.RoundCorners})
```

## Rows and blocks

`RenderRow` draws a single-line list item; `RenderBlock` adds an optional
multi-line body (a `Block` with no `Body` is byte-identical to the matching
`Row`). Both support `Selected` and `Muted`:

```go
renderer.RenderRow(tideui.Row{Prefix: "* ", Text: "Item", Suffix: "12", Selected: true}, width)

renderer.RenderBlock(tideui.Block{
    Prefix: "● ", Header: "alice", Meta: "10:02",
    Body:   "Multi-line body, indented to the header.",
}, width)
```

For fully custom pane content, use the exported `renderer.Styles` (e.g.
`DetailTitle`, `DetailMeta`, `DetailBody`).

## Scrollable panes

Set `Pane.ScrollOffset`, or let `PaneScroller` manage it:

```go
m.scroll.ScrollDown(1)            // ScrollUp / ScrollToTop also available
m.scroll.ClampTo(total, visible)  // optional; renderer clamps out-of-range anyway

pane.ScrollOffset = m.scroll.Offset()
```

`CanScrollDown(total, visible)` reports whether more content lies below.

## Resizable panes

`tideui` still leaves key routing to the application, but `PaneRatio` owns
the bounds and step math for an adjustable split — wire it to your own
shift+arrow (or any other) key handling:

```go
m.sidebarRatio = tideui.NewPaneRatio(tideui.PaneRatioOptions{
    Initial: 0.30, Min: 0.15, Max: 0.5, Step: 0.02,
})

// in Update, on your app's own resize keys:
m.sidebarRatio.Shrink() // e.g. shift+left
m.sidebarRatio.Grow()   // e.g. shift+right

// in View:
layout.SidebarRatio = m.sidebarRatio.Value()
```

Hold one `PaneRatio` per adjustable split — `SidebarRatio`, `UpperRightRatio`,
a `ColumnRatios` entry, or a `Floating` ratio all work the same way.

## Spinners

The optional `spinners` package has 33 activity spinners, such as `Searching`,
`Connecting` and `Installing`. Each is a `spinner.Spinner` from
[Bubbles](https://github.com/charmbracelet/bubbles), so it works with the
spinner model your application already has:

```go
import "github.com/allisonhere/tideui/spinners"

m.spinner.Spinner = spinners.Searching
if m.theme.UsesASCII() {
    m.spinner.Spinner = spinner.Line // the others are not ASCII
}
```

There are two kinds:

- `spinners.Progress`: 10 that build up to a finished state, then start over, for
  work that gets somewhere. They run on time alone, so use a progress bar when you
  know how far along the work is.
- `spinners.Waiting`: 23 that go round with no end in sight, for waiting for a
  reply, a connection or a person.

Run `go run ./cmd/spinners` to see them all moving, with the Go name of each.

To let people choose one, list `spinners.All`, or one of the two kinds, and save
its `Name`.
`spinners.ByName` finds it again. Spinners are one to four cells wide, and each
keeps its width while it moves.

The frames are from [cli-kit](https://github.com/benjilx/cli-kit) by Ben Gordon,
under the MIT license in `spinners/LICENSE`.

## Motion

The optional `motion` package has the parts for animation: `Spring` and
`Transition` move a number toward a target, `Canvas` draws Braille dots, and
`Raster` draws colored charts, bars and glows. It is experimental, so its API may
change.

It has no timers. Your application moves things on from its own tick message, and
stops ticking once they settle:

```go
import "github.com/allisonhere/tideui/motion"

slide := motion.NewSpring(0, motion.SpringOptions{}) // zero options use the defaults
slide.To(1)

// On each tick, with the time since the last one:
moving := slide.Advance(elapsed)
// Draw slide.Value, and ask for another tick only while moving is true.
```

For reduced motion, call `Snap` instead of `To`. See
[`motion/README.md`](motion/README.md) for the rest.

## Theme picker

A drop-in modal for previewing and confirming themes:

```go
picker := tideui.NewThemePicker(tideui.ThemePickerOptions{InitialTheme: "nord"})
picker.Open("nord")

switch picker.Update(keyMsg) {
case tideui.ThemePickerConfirm:
    m.theme = picker.ConfirmedTheme()
case tideui.ThemePickerCancel:
    // preview reverted to the confirmed theme
}

overlay := picker.Modal(renderer, m.width, m.height) // assign to Layout.Modal
```

The picker previews live as you navigate and restores the confirmed theme on
cancel.

Use the soft-panel variant for the newer Tide-family modal style:

```go
overlay := picker.SoftModal(renderer, 46, m.height, "tidedock")
```

The soft-panel picker is the full one: themes are grouped under their family
(`Theme.Family`), with a palette swatch beside each variant, the confirmed theme
marked `●`, and a sample of the highlighted theme (selected row, text, link,
quote, status and tag colors) below the list. Pass the modal's whole height; the
list scrolls to keep the cursor in view, and the sample is dropped when there is
no room for it.

Press `/` to search. Each word must match a theme's family, variant, name, or
`light`/`dark`, so `rose dawn` finds Rosé Pine Dawn and `light` lists every light
theme. While the search has focus, `picker.Filtering()` is true and typed
letters go to the search instead of navigation; `enter` ends the search and
keeps the filter, `esc` clears it (a second `esc` leaves the search). Up and
down step through the matching themes only, and `enter` will not confirm a theme
the filter hides. `picker.Filter()` returns the search text. `Open` clears it.

A theme whose colors are only known at runtime can opt out of the swatch:

```go
picker := tideui.NewThemePicker(tideui.ThemePickerOptions{
    Themes:     themes,
    HideSwatch: func(t tideui.Theme) bool { return t.Name == "match-desktop" },
})
```

`ThemeSwatch(theme, plain)` draws the same five-cell swatch for use elsewhere.
The plain `Modal` keeps its flat list, and honors the search too.

## Help browser

`HelpBrowser` shows an application's keys and commands by category, with a search:

```go
m.help = tideui.NewHelpBrowser([]tideui.HelpSection{
    {Name: "Reading", Entries: []tideui.HelpEntry{
        {Key: "j / k", Description: "Next or previous message"},
    }},
})

// In Update, while it is open. closed is true once the user dismisses it:
var cmd tea.Cmd
var closed bool
m.help, cmd, closed = m.help.Update(msg)

// In View:
overlay := m.help.Overlay(renderer, m.width, m.height)
layout.Modal = &overlay
```

Your application decides when it opens. `/` searches; `esc` clears the search,
then closes the browser, and `q` or `?` closes it.

## Soft panels

Soft panels render the newer Tide-family modal chrome with the app prefix and
title embedded in the top border:

```go
content := renderer.Styles.OverlayBody.Width(36).Render("Ready")
overlay := renderer.SoftPanelOverlay(tideui.SoftPanel{
    Prefix: "tidedock",
    Title: "status",
    Content: content,
    Width: 40,
})
layout.Modal = &overlay
```

Use `RenderSoftRow` for command palettes and picker rows, and
`RenderSoftHints` for quiet lowercase footer hints.

## Integration widgets

What one Tide app offers inside another, drawn the way TideMail draws it:

- `LayoutButtons` places action buttons on at most two lines, with a
  "More…" button for what does not fit; `NewButtonFaces` gives each state's
  colors (quiet, main, focused, unavailable) for a theme and surface. Both are
  presentation-neutral, so a cell-canvas app can paint with them;
  `RenderButtons` draws them as lipgloss strings.
- `RenderCardLine` draws one line of a card, after its accent bar.
- `Renderer.RenderFormPanel` draws a form that creates something in another
  app; `FormPalette` gives its field rows, choices, review and footer.

## Untrusted content

Pane content often comes from other people: mail, feeds, messages. Rendered
output keeps text, colors and styles (SGR), OSC 8 hyperlinks, OSC 7770 click
marks, and the inline kitty graphics `RenderImage` emits. Every other escape
sequence and control character is removed, so content cannot move the cursor,
clear the screen or write to the clipboard. Tabs become four spaces.

An application that sends its own escape sequences (other image protocols,
OSC 52) must write them outside the string it hands to `tideui`.

## Terminal background

`tideui` never writes to the terminal itself. To paint the terminal background
to match the theme, fetch the sequences and emit them from your program:

```go
set, reset := tideui.TerminalBackgroundSequences(theme)
```

The background these set is one color step away from `theme.Bg`, not the exact
color. Terminals such as kitty apply their background opacity to every cell
whose color equals the default background, and an application paints every cell
in `theme.Bg`, so the exact color would make the whole UI see-through. The
nudge is invisible but keeps every cell opaque. `TerminalDefaultBg(bg, false)`
returns that color, for applications that re-send OSC 11 when the theme changes.

To let the terminal's opacity show through on purpose, use the exact color and
redraw theme-background cells as the default background:

```go
set, reset := tideui.TerminalBackgroundSequencesFor(theme, true)
// in View, after the final full-screen render:
view = tideui.TransparentBackground(view, theme.Bg)
```

Selected rows, overlays and other surfaces keep their colors and stay solid.

## Design

Applications retain ownership of their model, commands, key routing,
persistence, and viewport state. `tideui` is purely presentational — it turns
content + dimensions + a theme into a bounded, framed string. The one exception
is the optional `ThemePicker`, which manages its own navigation once opened.

## License

MIT.
