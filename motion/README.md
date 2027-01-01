# TideMotion — experimental phase 1

Native Go motion primitives for TideUI. The existing workspace animator and
all production application APIs remain unchanged. No additional dependencies.

From the TideUI repository root:

    go run ./cmd/tidemotion-lab
    go test ./motion

The lab also opens from the demo launcher, `go run ./cmd/demo`. It uses TideUI's
existing theme and pane renderer, plus Bubble Tea for input and scheduling.

| Key | Action |
|---|---|
| `1` to `5` | Ocean wave, spring and easing, particle field, live dashboard, FTP graph gallery |
| `tab`, `shift+tab` | Next or previous scene |
| `enter`, `left`, `right` | Control the scene: move the spring's target, inspect the dashboard, change the graph |
| `p` | Change the FTP graph colors |
| `space` | Pause |
| `r` | Reduced motion |
| `t` | Open the theme picker; `esc` closes it |
| `q` | Quit, or go back to the launcher |

The wave and particles animate intentionally while selected. The spring demo
requests frames only during motion. Reduced motion snaps the interactive
values and freezes decorative scenes. A scene stops requesting frames while
the terminal is too small to display it.

## Integrating into a host

Import github.com/allisonhere/tideui/motion. Keep a Spring or Transition in
the host model. Call To when a target changes, Advance with elapsed monotonic
time on the host's tick message, and render Value. Schedule another frame only
while Active is true; render the final tick even when it returns false.
For reduced motion, use Snap rather than To and do not schedule effects.
The primitives are single-owner state, intended for the host's event loop.

Canvas is a bounded, monochrome 2x4 Braille dot buffer with ASCII fallback.
It returns text, not terminal escape sequences. Hosts apply their own theme
and clipping. Blend provides RGBA channel interpolation.

Raster is the colored counterpart: half-block pixels, one across and two down
per cell, with area charts, bars, glows, trails and digits. Its lines carry
color styling from Lip Gloss, or plain characters in ASCII mode. Scene 4 uses all
of it. Drawing with zero alpha changes nothing.

## Scope and provenance

Inspired by the public motion and canvas demonstrations in Vercel Labs' TUI
SDK (https://github.com/vercel-labs/tui). This initial implementation uses
original Go code and standard animation/graphics mathematics; it does not
vendor or translate upstream source. Existing TideUI MIT licensing applies.
If upstream Apache-2.0 source is incorporated later, preserve its license and
required notices.

Not in phase 1: production adoption, colored per-dot canvas, shaders, a shared
frame coordinator, renderer replacement, animation benchmarking, or automatic
terminal capability detection beyond the existing theme's ASCII mode.

## Live dashboard (scene 4)

Press 4 for a simulated service dashboard. The reusable Raster supports
colored half-blocks, alpha compositing, gradient area charts, soft glows,
fractional gradient bars, moving trails, and bitmap digits. The example
combines these with scrolling histories, eased counters, pulsing heatmaps,
regional load bars, and deployment progress. Left/right or mouse motion
inspects the chart, Enter returns to the latest sample. Pause and reduced
motion freeze the simulation. No network or real service data is used.

The renderer uses colored half-blocks, fractional eighth-cell curve edges,
optional ordered color dithering, and terminal color-profile conversion.
This is an original Go implementation inspired by dashboard.ts, not a direct
source port. It demonstrates the effects rather than reproducing the exact
upstream dashboard layout.

## FTP graph gallery (scene 5)

Press 5 to open the colorful graph gallery. Use g, Enter or right arrow to
cycle Aurora, Pulse, Spectrum, Radar and Classic; left arrow goes back.
Press p to cycle Ocean neon, Sunset and Electric palettes. Classic always
uses phosphor green for comparison. All five share one simulated six-file
transfer history; there are no real transfers, credentials or network
connections. The gallery is a visual prototype, not integrated into TideFTP.
Space pauses; r freezes motion. Terminal color support is handled by
Lip Gloss. A 100-column terminal with 30 or more rows is recommended.
