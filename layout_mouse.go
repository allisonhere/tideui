package tideui

// PaneHit is what Layout.PaneAt found under a point.
type PaneHit struct {
	Pane int // index into Layout.Panes

	// Header is set on the pane's title row, or on its tab in the Tabbed mode.
	Header bool
	// Content is set inside the pane's content area. X and Y are then the
	// column and the visible row there; add Pane.ScrollOffset to Y for the row
	// in the whole wrapped content. With neither set, the point is on the border.
	Content bool
	X, Y    int
}

// PaneAt returns the pane drawn at a screen cell, such as a mouse event's X and
// Y. ok is false on the status bar and outside the layout. It looks past
// Layout.Modal: an application with a modal open handles the click there first.
func (l Layout) PaneAt(x, y int) (hit PaneHit, ok bool) {
	height := l.Height
	if l.Status != nil {
		height = max(1, height-1)
	}
	if l.Width <= 0 || l.Height <= 0 || x < 0 || y < 0 || x >= l.Width || y >= height {
		return PaneHit{}, false
	}
	if l.Mode == Tabbed {
		tabs, active := tabPanes(l.Panes)
		if y > 0 {
			return PaneHit{Pane: active, Content: true, X: x, Y: y - 1}, true
		}
		tab := len(tabs) - 1
		if tabWidth := l.Width / len(tabs); tabWidth > 0 {
			tab = min(tab, x/tabWidth)
		}
		return PaneHit{Pane: tabs[tab], Header: true}, true
	}
	rects := l.paneRects(height)
	// Floating panels are drawn over pane 0, so the last match is on top.
	for i := len(rects) - 1; i >= 0; i-- {
		if rects[i].Contains(x, y) {
			return paneHit(l.Panes[i], i, rects[i], x, y), true
		}
	}
	return PaneHit{}, false
}

// paneRects is where the untabbed modes draw each pane in the height above the
// status bar. A pane the mode does not show has an empty Rect.
func (l Layout) paneRects(height int) [3]Rect {
	width := l.Width
	switch l.Mode {
	case ThreeColumn:
		w := columnSizes(width, l.ColumnRatios)
		return [3]Rect{
			{Width: w[0], Height: height},
			{X: w[0], Width: w[1], Height: height},
			{X: w[0] + w[1], Width: w[2], Height: height},
		}
	case SidebarOnly:
		side := ratioSizeOr(width, l.SidebarRatio, defaultSidebarRatio)
		return [3]Rect{{Width: side, Height: height}, {X: side, Width: width - side, Height: height}}
	case Floating:
		w := ratioSizeOr(width, l.FloatWidthRatio, defaultFloatWidthRatio)
		h := ratioSizeOr(height, l.FloatHeightRatio, defaultFloatHeightRatio)
		return [3]Rect{
			{Width: width, Height: height},
			{X: width - w, Width: w, Height: h},
			{X: width - w, Y: h, Width: w, Height: height - h},
		}
	}
	side := ratioSizeOr(width, l.SidebarRatio, defaultSidebarRatio)
	upper := ratioSizeOr(height, l.UpperRightRatio, defaultUpperRightRatio)
	return [3]Rect{
		{Width: side, Height: height},
		{X: side, Width: width - side, Height: upper},
		{X: side, Y: upper, Width: width - side, Height: height - upper},
	}
}

// paneHit places a point within a framed pane, whose borders renderPane drops
// when there is no room for them.
func paneHit(pane Pane, index int, rect Rect, x, y int) PaneHit {
	hit := PaneHit{Pane: index}
	x, y = x-rect.X, y-rect.Y
	width, height := rect.Width, rect.Height
	if width > 2 {
		x, width = x-1, width-2
	}
	if height > 2 {
		y, height = y-1, height-2
	}
	if x < 0 || y < 0 || x >= width || y >= height {
		return hit
	}
	if !pane.HideHeader {
		if y == 0 {
			hit.Header = true
			return hit
		}
		y--
	}
	hit.Content, hit.X, hit.Y = true, x, y
	return hit
}
