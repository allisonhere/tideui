package tideui

import (
	"strings"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/cellbuf"
	"github.com/muesli/termenv"
)

// LayoutMode selects how the three panes are arranged in the rendered shell.
type LayoutMode int

const (
	// StackedRight places pane 0 on the left and stacks panes 1 and 2 on the right.
	StackedRight LayoutMode = iota
	// ThreeColumn places all three panes side by side.
	ThreeColumn
	// SidebarOnly places pane 0 as a full-height sidebar and pane 1 as the main area. Pane 2 is unused.
	SidebarOnly
	// Tabbed renders a tab bar across the top and shows the focused pane's content below.
	Tabbed
	// Floating renders pane 0 as a full-screen background with panes 1 and 2 as overlaid floating panels.
	Floating
)

// Pane supplies a header and rendered body for one region of a Layout.
type Pane struct {
	Title        string
	Hint         string
	Content      string
	Focused      bool
	Accent       lipgloss.Color
	ScrollOffset int // lines to skip from the top of Content; renderer silently clamps to a valid range
	// HideHeader omits the header row of a framed pane, and the pane's content
	// takes the row. The Tabbed layout keeps its tab bar, since that is how a
	// single visible pane is told from the others.
	HideHeader bool
}

// StatusBar supplies optional left- and right-aligned footer text.
type StatusBar struct {
	Left  string
	Right string
}

// Overlay describes a centered modal displayed over the rendered layout.
type Overlay struct {
	Visible bool
	Title   string
	Content string
	Footer  string
	Width   int
	Raw     bool // when true, Content is already fully rendered modal chrome
}

// Layout supplies terminal dimensions, three panes, and optional shell chrome.
type Layout struct {
	Width  int
	Height int
	Mode   LayoutMode
	Panes  [3]Pane
	Status *StatusBar
	Modal  *Overlay

	// SidebarRatio controls pane 0 in StackedRight and SidebarOnly modes. Zero uses 0.28.
	SidebarRatio float64
	// UpperRightRatio controls pane 1 in StackedRight mode. Zero uses 0.40.
	UpperRightRatio float64
	// ColumnRatios controls widths in ThreeColumn mode. Zero values use equal columns.
	ColumnRatios [3]float64
	// FloatWidthRatio controls the width of floating panels in Floating mode. Zero uses 0.45.
	FloatWidthRatio float64
	// FloatHeightRatio controls the height split of the two floating panels in Floating mode. Zero uses 0.50.
	FloatHeightRatio float64
}

// Renderer renders Layout and Row values using one resolved set of styles.
type Renderer struct {
	Styles Styles
	// CellAspect is the cell's height divided by its width, already clamped to
	// something a terminal could plausibly have (see StyleOptions.CellAspect).
	// Only image sizing reads it.
	CellAspect float64
	// CellWidth is one cell's width in pixels, already checked (see
	// StyleOptions.CellWidth). Only things that reason in pixels read it.
	CellWidth float64
}

// NewRenderer creates a renderer for a theme and style options.
func NewRenderer(theme Theme, options StyleOptions) Renderer {
	return Renderer{
		Styles:     BuildStyles(theme, options),
		CellAspect: normalisedCellAspect(options.CellAspect),
		CellWidth:  normalisedCellWidth(options.CellWidth),
	}
}

// defaultCellWidth is what a pane is measured with when nobody measured the
// terminal: about the width of a monospace cell at a sane font size.
const defaultCellWidth = 8.0

// normalisedCellWidth keeps a measurement a terminal could plausibly have - one
// pixel per cell to forty - and treats anything else as no measurement at all: a
// pane sized from a broken ioctl would otherwise ask for a mosaic it does not
// need, which costs somebody else's bandwidth.
func normalisedCellWidth(width float64) float64 {
	if width < 1 || width > 40 {
		return defaultCellWidth
	}
	return width
}

// defaultCellAspect is what a picture is sized by when nobody measured the
// terminal: cells are near enough twice as tall as they are wide.
const defaultCellAspect = 2.0

// normalisedCellAspect keeps a measurement a terminal could plausibly have - fonts
// put a cell between half as tall as it is wide and eight times - and treats
// anything else as no measurement at all: a broken ioctl must not distort a
// picture four-fold, and a caller passing 0.1 would ask for one twenty times wider
// than the pane.
func normalisedCellAspect(aspect float64) float64 {
	if aspect < 0.5 || aspect > 8 {
		return defaultCellAspect
	}
	return aspect
}

// Render produces a terminal-sized themed view for layout.
func (r Renderer) Render(layout Layout) string {
	if layout.Width <= 0 || layout.Height <= 0 {
		return ""
	}
	statusHeight := 0
	if layout.Status != nil {
		statusHeight = 1
	}
	mainHeight := max(1, layout.Height-statusHeight)

	var main string
	switch layout.Mode {
	case ThreeColumn:
		main = r.renderThreeColumn(layout.Panes, layout.Width, mainHeight, layout.ColumnRatios)
	case SidebarOnly:
		main = r.renderSidebarOnly(layout.Panes, layout.Width, mainHeight, layout.SidebarRatio)
	case Tabbed:
		main = r.renderTabbed(layout.Panes, layout.Width, mainHeight)
	case Floating:
		main = r.renderFloating(layout.Panes, layout.Width, mainHeight, layout.FloatWidthRatio, layout.FloatHeightRatio)
	default:
		main = r.renderStackedRight(layout.Panes, layout.Width, mainHeight, layout.SidebarRatio, layout.UpperRightRatio)
	}
	view := main
	if layout.Status != nil {
		view = lipgloss.JoinVertical(lipgloss.Left, main, r.renderStatus(*layout.Status, layout.Width))
	}
	if layout.Modal != nil && layout.Modal.Visible {
		view = overlayOnBase(view, r.renderOverlay(*layout.Modal, layout.Width), layout.Width, layout.Height, r.Styles.Theme.Bg, r.Styles.ModalShadow, r.Styles.ModalShadowColor)
	}
	return clampView(view, layout.Width, layout.Height, r.Styles.Theme.Bg)
}

// OverlayModal composites overlayContent as a centered modal on top of an
// already-assembled base view, blending Styles.ModalShadow's drop shadow
// into whatever base content the shadow actually falls across — the same
// step Render performs internally for Layout.Modal. It exists for callers
// whose overall page isn't assembled through Render's own Panes/Mode
// system, so they can still get the same contrast-aware shadow rather than
// reimplementing it as a flat overlay.
func (r Renderer) OverlayModal(base, overlayContent string, width, height int) string {
	view := overlayOnBase(base, overlayContent, width, height, r.Styles.Theme.Bg, r.Styles.ModalShadow, r.Styles.ModalShadowColor)
	// Render finishes with the same clamp, which is also where a composited
	// line gets its background made continuous. Skipping it here would leave
	// this path one step short of the one it exists to mirror.
	return clampView(view, width, height, r.Styles.Theme.Bg)
}

// Row is a generic themed list row with optional left and right content.
type Row struct {
	Prefix   string
	Text     string
	Suffix   string
	Selected bool
	Muted    bool
}

// RenderRow formats one Row to the requested content width.
func (r Renderer) RenderRow(row Row, width int) string {
	style := r.Styles.Item
	if row.Muted {
		style = r.Styles.ItemMuted
	}
	if row.Selected {
		style = r.Styles.ItemSelected
	}
	return StyleOver(style.Width(width), alignRow(row.Prefix, row.Text, row.Suffix, width))
}

// Block is a multi-line themed item with an optional body below the header line.
// A Block with no Body is byte-identical to the equivalent RenderRow output.
type Block struct {
	Prefix   string // left margin applied to the header; body is indented to the same column
	Header   string // primary header text
	Meta     string // right-aligned annotation on the header line
	Body     string // optional multi-line body below the header
	Selected bool
	Muted    bool
}

// RenderBlock formats one Block to the requested content width.
// The header uses Item styles (including density spacing). When Body is present,
// the header's bottom padding is removed so density spacing does not create a gap
// between the header and body. The body is indented to align with the header text.
func (r Renderer) RenderBlock(block Block, width int) string {
	if width <= 0 {
		return ""
	}
	style := r.Styles.Item
	if block.Muted {
		style = r.Styles.ItemMuted
	}
	if block.Selected {
		style = r.Styles.ItemSelected
	}
	if block.Body == "" {
		return StyleOver(style.Width(width), alignRow(block.Prefix, block.Header, block.Meta, width))
	}
	headerLine := StyleOver(style.Copy().UnsetPaddingBottom().Width(width),
		alignRow(block.Prefix, block.Header, block.Meta, width))
	prefixWidth := lipgloss.Width(block.Prefix)
	bodyContent := StyleOver(r.Styles.DetailBody.Copy().PaddingLeft(prefixWidth).Width(width), block.Body)
	return headerLine + "\n" + bodyContent
}

// visibleSource cuts content to the lines that can reach a pane showing height
// rows from offset, so a long document is not styled and wrapped on every frame.
// Each source line makes at least one row, so nothing visible is lost.
func visibleSource(content string, offset, height int) string {
	offset = max(0, offset)
	if offset > len(content) {
		return content // past the end, where the offset is clamped to the last row
	}
	end := 0
	for range offset + height {
		next := strings.IndexByte(content[end:], '\n')
		if next < 0 {
			return content
		}
		end += next + 1
	}
	return content[:max(0, end-1)]
}

func applyScrollOffset(content string, offset int) string {
	if offset <= 0 {
		return content
	}
	lines := strings.Split(content, "\n")
	skip := min(offset, max(0, len(lines)-1))
	return strings.Join(lines[skip:], "\n")
}

func (r Renderer) renderStackedRight(panes [3]Pane, width, height int, sidebarRatio, upperRatio float64) string {
	sidebarWidth := ratioSizeOr(width, sidebarRatio, defaultSidebarRatio)
	rightWidth := width - sidebarWidth
	upperHeight := ratioSizeOr(height, upperRatio, defaultUpperRightRatio)
	lowerHeight := height - upperHeight

	left := r.renderPane(panes[0], sidebarWidth, height)
	right := lipgloss.JoinVertical(lipgloss.Left,
		r.renderPane(panes[1], rightWidth, upperHeight),
		r.renderPane(panes[2], rightWidth, lowerHeight),
	)
	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

func (r Renderer) renderThreeColumn(panes [3]Pane, width, height int, ratios [3]float64) string {
	widths := columnSizes(width, ratios)
	return lipgloss.JoinHorizontal(lipgloss.Top,
		r.renderPane(panes[0], widths[0], height),
		r.renderPane(panes[1], widths[1], height),
		r.renderPane(panes[2], widths[2], height),
	)
}

func (r Renderer) renderSidebarOnly(panes [3]Pane, width, height int, sidebarRatio float64) string {
	sidebarWidth := ratioSizeOr(width, sidebarRatio, defaultSidebarRatio)
	mainWidth := width - sidebarWidth
	left := r.renderPane(panes[0], sidebarWidth, height)
	right := r.renderPane(panes[1], mainWidth, height)
	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

// tabPanes returns the panes that get a tab and the one whose content shows.
// Only slots that were filled in get a tab, wherever they sit: a layout using
// the first and third has two tabs, and neither is blank.
func tabPanes(panes [3]Pane) (tabs []int, active int) {
	for i, pane := range panes {
		if pane.Title != "" || pane.Content != "" {
			tabs = append(tabs, i)
		}
	}
	if len(tabs) == 0 {
		tabs = []int{0}
	}
	for i, pane := range panes {
		if pane.Focused {
			return tabs, i
		}
	}
	return tabs, tabs[0]
}

func (r Renderer) renderTabbed(panes [3]Pane, width, height int) string {
	tabs, activeIndex := tabPanes(panes)
	active := panes[activeIndex]
	tabWidth := width / len(tabs)
	headers := make([]string, 0, len(tabs))
	for i, index := range tabs {
		if i == len(tabs)-1 {
			headers = append(headers, r.renderHeader(panes[index], max(1, width-tabWidth*i)))
			continue
		}
		headers = append(headers, r.renderHeader(panes[index], tabWidth))
	}
	tabBar := lipgloss.JoinHorizontal(lipgloss.Top, headers...)

	contentHeight := max(0, height-1)
	if contentHeight == 0 {
		return tabBar
	}
	bodyContent := r.Styles.DetailBody.Width(width).Render(visibleSource(active.Content, active.ScrollOffset, contentHeight))
	bodyContent = applyScrollOffset(bodyContent, active.ScrollOffset)
	body := clampView(bodyContent, width, contentHeight, r.Styles.Theme.Bg)
	return lipgloss.JoinVertical(lipgloss.Left, tabBar, body)
}

func (r Renderer) renderFloating(panes [3]Pane, width, height int, floatWidthRatio, floatHeightRatio float64) string {
	panelWidth := ratioSizeOr(width, floatWidthRatio, defaultFloatWidthRatio)
	panel1Height := ratioSizeOr(height, floatHeightRatio, defaultFloatHeightRatio)
	panel2Height := height - panel1Height

	bg := r.renderPane(panes[0], width, height)
	p1 := r.renderPane(panes[1], panelWidth, panel1Height)
	p2 := r.renderPane(panes[2], panelWidth, panel2Height)

	x := max(0, width-panelWidth)
	view := placeBoxAt(bg, p1, x, 0, width, height, r.Styles.Theme.Bg)
	return placeBoxAt(view, p2, x, panel1Height, width, height, r.Styles.Theme.Bg)
}

// renderPane renders a pane with a full 4-sided border, colored by focus
// state (see Styles.PaneFrame). Sides are dropped only when the pane is too
// narrow or short to afford them.
func (r Renderer) renderPane(pane Pane, width, height int) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	// Two single-char borders plus at least one content column/row need
	// width/height > 2; below that, drop the border rather than overflow
	// the allocated box (max(1, ...) below would otherwise silently grow
	// past width/height at exactly 2).
	hasSideBorders := width > 2
	hasVerticalBorders := height > 2
	innerWidth := width
	innerHeight := height
	if hasSideBorders {
		innerWidth -= 2
	}
	if hasVerticalBorders {
		innerHeight -= 2
	}
	innerWidth = max(1, innerWidth)
	innerHeight = max(1, innerHeight)

	contentHeight := max(0, innerHeight-1)
	if pane.HideHeader {
		contentHeight = innerHeight
	}
	bodyContent := StyleOver(r.Styles.DetailBody.Width(innerWidth), visibleSource(pane.Content, pane.ScrollOffset, contentHeight))
	bodyContent = applyScrollOffset(bodyContent, pane.ScrollOffset)
	body := clampView(bodyContent, innerWidth, contentHeight, r.Styles.Theme.Bg)
	content := body
	if !pane.HideHeader {
		content = r.renderHeader(pane, innerWidth)
		if contentHeight > 0 {
			content += "\n" + body
		}
	}

	return r.Styles.PaneFrame(pane.Focused, pane.Accent).
		Border(paneFrameBorder(r.Styles.PlainUI, r.Styles.PaneCorners == RoundCorners), hasVerticalBorders, hasSideBorders, hasVerticalBorders, hasSideBorders).
		Width(innerWidth).
		Height(innerHeight).
		Render(content)
}

func (r Renderer) renderHeader(pane Pane, width int) string {
	prefix := "  "
	if pane.Focused {
		prefix = "> "
	}
	return StyleOver(r.paneHeaderStyle(pane).Width(width), alignRow(prefix, pane.Title, pane.Hint, width))
}

func (r Renderer) paneHeaderStyle(pane Pane) lipgloss.Style {
	if !pane.Focused {
		return r.Styles.PaneHeaderInactive
	}
	if pane.Accent == "" {
		return r.Styles.PaneHeaderActive
	}
	return r.Styles.PaneHeaderActive.Copy().Background(pane.Accent).
		Foreground(readableText(r.Styles.Theme.Fg, pane.Accent, 4.5))
}

func (r Renderer) renderStatus(status StatusBar, width int) string {
	innerWidth := max(0, width-2)
	left := strings.ReplaceAll(status.Left, "\n", " ")
	right := strings.ReplaceAll(status.Right, "\n", " ")
	// Left gets first claim on the width, not Right: Left carries transient,
	// often time-sensitive state (a save confirmation, an error, an active
	// filter), while Right is normally a static keyboard-hint list the host
	// can always show via a help overlay. Truncating the hints when space is
	// tight is a much smaller loss than silently dropping the message the
	// host just tried to tell the user.
	left = ansi.Truncate(left, innerWidth, "")
	rightWidth := innerWidth - lipgloss.Width(left)
	if right != "" && left != "" {
		rightWidth -= 2
	}
	right = ansi.Truncate(right, max(0, rightWidth), "")
	gap := max(0, innerWidth-lipgloss.Width(left)-lipgloss.Width(right))

	// Left may carry its own embedded styling (a host-composed, multi-segment
	// status message, e.g. a colored label next to a differently colored
	// indicator). Once any of its embedded spans resets, anything after it —
	// including Left's own plain text and separators — stops inheriting this
	// style, because ANSI resets are not stack-scoped to "this wrapping style"
	// versus "the one before it". StyleOver re-opens the bar after each of
	// those resets, and the gap and the edge spaces are rendered through the
	// style individually, so the whole bar stays one solid surface whatever
	// the host composed into it.
	bar := r.Styles.StatusBar.Copy().UnsetPadding()
	return bar.Render(" ") + StyleOver(bar, left) + bar.Render(strings.Repeat(" ", gap)) +
		StyleOver(bar, right) + bar.Render(" ")
}

func (r Renderer) renderOverlay(overlay Overlay, windowWidth int) string {
	if overlay.Raw {
		return overlay.Content
	}
	width := overlay.Width
	if width <= 0 {
		width = min(64, max(16, windowWidth-6))
	}
	width = min(width, max(1, windowWidth-2))
	innerWidth := max(1, width-r.Styles.Overlay.GetHorizontalFrameSize())
	parts := []string{}
	if overlay.Title != "" {
		parts = append(parts, r.Styles.OverlayTitle.Width(innerWidth).Render(overlay.Title))
	}
	if overlay.Content != "" {
		parts = append(parts, r.Styles.OverlayBody.Width(innerWidth).Render(overlay.Content))
	}
	if overlay.Footer != "" {
		parts = append(parts, r.Styles.OverlayHint.Width(innerWidth).Render(overlay.Footer))
	}
	outerWidth := max(1, width-r.Styles.Overlay.GetHorizontalBorderSize())
	return r.Styles.Overlay.Width(outerWidth).Render(strings.Join(parts, "\n"))
}

// alignRow lays out prefix, text, and suffix left-to-right within width,
// truncating each in turn (prefix first, then suffix, then text) so the
// result never exceeds width. Without truncating suffix, a Hint/Suffix
// wider than the pane would make the caller's .Width(w).Render(...) word-wrap
// what is assumed to be a single line, corrupting the surrounding box layout.
func alignRow(prefix, text, suffix string, width int) string {
	if width <= 0 {
		return ""
	}
	prefix = ansi.Truncate(prefix, width, "")
	remaining := max(0, width-lipgloss.Width(prefix))

	suffixBudget := remaining
	if suffix != "" {
		suffixBudget = max(0, remaining-1) // reserve the single-space gap
	}
	suffix = ansi.Truncate(suffix, suffixBudget, "")
	suffixWidth := lipgloss.Width(suffix)

	gap := 0
	if suffix != "" {
		gap = 1
	}
	textWidth := max(0, remaining-suffixWidth-gap)
	text = ansi.Truncate(text, textWidth, "")

	line := prefix + text + strings.Repeat(" ", max(0, textWidth-lipgloss.Width(text)))
	if suffix != "" {
		line += " " + suffix
	}
	return line + strings.Repeat(" ", max(0, width-lipgloss.Width(line)))
}

// Ratios a Layout uses where its own are zero or out of range.
const (
	defaultSidebarRatio     = 0.28
	defaultUpperRightRatio  = 0.40
	defaultFloatWidthRatio  = 0.45
	defaultFloatHeightRatio = 0.50
)

func ratioSizeOr(total int, ratio, fallback float64) int {
	if ratio <= 0 || ratio >= 1 {
		ratio = fallback
	}
	return ratioSize(total, ratio)
}

func ratioSize(total int, ratio float64) int {
	if total <= 1 {
		return total
	}
	return max(1, min(total-1, int(float64(total)*ratio)))
}

func columnSizes(width int, ratios [3]float64) [3]int {
	if width <= 2 {
		out := [3]int{}
		for i := 0; i < width; i++ {
			out[i] = 1
		}
		return out
	}
	for i := range ratios {
		if ratios[i] <= 0 {
			ratios[i] = 1
		}
	}
	total := ratios[0] + ratios[1] + ratios[2]
	available := width - 3
	firstExtra := int(float64(available) * ratios[0] / total)
	secondExtra := int(float64(available) * ratios[1] / total)
	return [3]int{1 + firstExtra, 1 + secondExtra, 1 + available - firstExtra - secondExtra}
}

func clampView(view string, width, height int, background lipgloss.Color) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	fill := lipgloss.NewStyle().Background(background)
	lines := strings.Split(view, "\n")
	if view == "" {
		lines = nil
	}
	if len(lines) > height {
		lines = lines[:height]
	}
	for i, line := range lines {
		line = ansi.Truncate(sanitizeLine(line), width, "")
		line = ContinuousBackground(line, background)
		padding := width - lipgloss.Width(line)
		if padding > 0 {
			line += fill.Render(strings.Repeat(" ", padding))
		}
		lines[i] = line
	}
	for len(lines) < height {
		lines = append(lines, fill.Render(strings.Repeat(" ", width)))
	}
	return strings.Join(lines, "\n")
}

// shadowOffsetX and shadowOffsetY position the drop shadow relative to the
// modal's own top-left corner. Both positive (down-and-right) is the
// classic look: the modal covers all of the shadow rectangle except a
// bottom-and-right sliver, which reads as the shadow.
const shadowOffsetX, shadowOffsetY = 2, 1

// shadowAlpha is how strongly the shadow rectangle darkens whatever's
// actually behind it (0 = invisible, 1 = the flat shadowBg color with
// nothing of the original showing through). shadowColor's target is
// already pure black for most dark themes (it darkens until a fairly low
// contrast floor against the page, which bottoms out at #000000 well
// before reaching it) — a low alpha on top of an already-dark UI moves
// brightness by only a few RGB points, which is real but reads as
// invisible at normal viewing distance. This needs to be strong enough to
// actually look like a shadow, not just be mathematically present.
const shadowAlpha = 0.925

// shadowFgAlpha is deliberately much weaker than shadowAlpha. Blending a
// cell's glyph foreground toward the same near-black target at the same
// strength as its background collapses fg/bg contrast to near zero —
// measured directly (contrastRatio) at shadowAlpha against this app's own
// theme colors: 9.5:1 unshadowed down to ~1.2:1, i.e. the character
// visually disappears into its own background instead of just dimming.
// 0.45 keeps contrast at ~5:1 (above the WCAG AA 4.5:1 text floor,
// verified against both a mid-tone and a near-black page color) while
// still reading as visibly darker than unshadowed text — dimmed, not
// erased.
const shadowFgAlpha = 0.45

func overlayOnBase(base, box string, width, height int, background lipgloss.Color, shadow bool, shadowBg lipgloss.Color) string {
	boxLines := strings.Split(box, "\n")
	boxWidth := 0
	for _, line := range boxLines {
		boxWidth = max(boxWidth, lipgloss.Width(line))
	}
	x := max(0, (width-boxWidth)/2)
	y := max(0, (height-len(boxLines))/2)
	if shadow {
		base = blendShadowRect(base, x+shadowOffsetX, y+shadowOffsetY, boxWidth, len(boxLines), width, height, background, shadowBg)
	}
	return placeBoxAt(base, box, x, y, width, height, background)
}

// blendShadowRect darkens the rectangle of base behind the modal's shadow
// offset by blending each cell's own already-resolved background toward
// shadowBg, instead of painting an opaque rectangle over it — a real drop
// shadow rather than a flat cutout. It round-trips only the affected rows
// through a cellbuf grid: SetContent parses ANSI styling into per-cell
// Style{Fg,Bg} (the piece this package has no other way to do — the rest
// of this file treats content as opaque text), and Render serializes the
// mutated grid back to an ANSI string. Render emits "\r\n" between lines
// (cellbuf's own convention); normalized back to "\n" so the result still
// fits placeBoxAt's plain strings.Split(base, "\n") downstream.
//
// Scoped to rows y..y+h rather than the whole totalWidth×totalHeight
// viewport — measured live in a consuming app: with the shadow rectangle
// a small fraction of a typical terminal's height, parsing/serializing
// the entire base render every frame (most of which the shadow never
// touches) was costing roughly a third of total render time and most of
// its allocations, on every single keystroke, for every modal shown.
// Slicing to just the relevant rows here — which clampView already
// guarantees are self-contained, uniformly totalWidth-padded lines, safe
// to split and splice back by line index — cuts that cost in proportion
// to h/totalHeight instead of paying for the whole screen regardless of
// how small the shadow actually is.
func blendShadowRect(base string, x, y, w, h, totalWidth, totalHeight int, page, shadowBg lipgloss.Color) string {
	base = clampView(base, totalWidth, totalHeight, page)
	rowStart, rowEnd := max(0, y), min(totalHeight, y+h)
	if rowStart >= rowEnd {
		return base // shadow rectangle doesn't intersect the viewport at all
	}
	lines := strings.Split(base, "\n")
	sliceHeight := rowEnd - rowStart
	slice := strings.Join(lines[rowStart:rowEnd], "\n")

	buf := cellbuf.NewBuffer(totalWidth, sliceHeight)
	cellbuf.SetContent(buf, slice)
	// blendBg always returns an ansi.RGBColor (raw 24-bit truecolor), but
	// cellbuf.Render below has no color-profile awareness of its own — it
	// only exists in cellbuf's separate Screen type (screen.go), not the
	// free Render function used here. Every OTHER style in this codebase
	// downgrades through lipgloss's own profile-aware rendering; without
	// converting to that same profile here, a terminal that isn't
	// truecolor-capable would receive unsupported 24-bit SGR codes for the
	// shadow cells specifically and most likely just ignore them outright
	// — the shadow silently not rendering at all, regardless of alpha.
	profile := activeColorProfile()
	for row := 0; row < sliceHeight; row++ {
		for col := max(0, x); col < min(totalWidth, x+w); col++ {
			cell := buf.Cell(col, row)
			if cell == nil {
				continue
			}
			blended := *cell
			blended.Style.Bg = profile.Convert(blendBg(cell.Style.Bg, page, shadowBg, shadowAlpha))
			// A cell's foreground (its glyph's own color) needs darkening
			// too, not just its background — otherwise any character that
			// falls inside the shadow rectangle (this app renders text
			// right up to a pane's edge, which is exactly where the
			// shadow's sliver sits) keeps its original bright color while
			// only the space around it goes dark. Uses shadowFgAlpha, not
			// shadowAlpha — see that constant's comment for why the same
			// strength for both collapses text to unreadable. Skip a nil
			// Fg (no explicit foreground set) rather than fabricating one
			// — blendBg's nil fallback is written for background
			// semantics (page color), not a sensible default foreground.
			if cell.Style.Fg != nil {
				blended.Style.Fg = profile.Convert(blendBg(cell.Style.Fg, page, shadowBg, shadowFgAlpha))
			}
			buf.SetCell(col, row, &blended)
		}
	}
	blended := strings.Split(strings.ReplaceAll(cellbuf.Render(buf), "\r\n", "\n"), "\n")
	if len(blended) != sliceHeight {
		// Defensive: if cellbuf's line count for this slice height ever
		// doesn't match what was asked for, fall back to the unshadowed
		// rows rather than risk splicing a corrupted line count into the
		// full view.
		return base
	}
	copy(lines[rowStart:rowEnd], blended)
	return strings.Join(lines, "\n")
}

// activeColorProfile bridges lipgloss's global color profile (a
// termenv.Profile — this is the profile every other Render call in this
// package implicitly downgrades through) to the distinct colorprofile.Profile
// type cellbuf's ConvertStyle/Profile.Convert expect. These are two
// different Charm libraries' own profile enums; there's no shared type to
// read directly off lipgloss.ColorProfile().
func activeColorProfile() colorprofile.Profile {
	switch lipgloss.ColorProfile() {
	case termenv.TrueColor:
		return colorprofile.TrueColor
	case termenv.ANSI256:
		return colorprofile.ANSI256
	case termenv.ANSI:
		return colorprofile.ANSI
	default:
		return colorprofile.ASCII
	}
}

func placeBoxAt(base, box string, x, y, totalWidth, totalHeight int, bg lipgloss.Color) string {
	base = clampView(base, totalWidth, totalHeight, bg)
	boxLines := strings.Split(box, "\n")
	boxWidth := 0
	for _, line := range boxLines {
		boxWidth = max(boxWidth, lipgloss.Width(line))
	}
	lines := strings.Split(base, "\n")
	for i, line := range boxLines {
		target := y + i
		if target < 0 || target >= totalHeight {
			continue
		}
		left, right := cutAroundBox(lines[target], x, min(totalWidth, x+boxWidth), totalWidth, bg)
		lines[target] = left + line + right
	}
	return strings.Join(lines, "\n")
}

// cutAroundBox returns the parts of a row before column start and from column
// end to width, each exactly as wide as its span. A wide glyph that straddles a
// cut would shift everything after it: ansi.Cut drops it on the left and keeps
// it whole on the right. Blank cells stand in for it either way.
func cutAroundBox(line string, start, end, width int, bg lipgloss.Color) (left, right string) {
	pad := func(n int) string {
		if n <= 0 {
			return ""
		}
		return lipgloss.NewStyle().Background(bg).Render(strings.Repeat(" ", n))
	}
	left = ansi.Cut(line, 0, start)
	left += pad(start - lipgloss.Width(left))
	if end >= width {
		return left, ""
	}
	right = ansi.Cut(line, end, width)
	if lipgloss.Width(right) > width-end {
		right = ansi.Cut(line, end+1, width)
	}
	return left, pad(width-end-lipgloss.Width(right)) + right
}
