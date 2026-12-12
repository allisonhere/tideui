package main

import (
	"testing"
	"time"
	"strings"
	"github.com/allisonhere/tideui"
	"github.com/charmbracelet/lipgloss"
)
func TestDashboardFrames(t *testing.T) {
	m:=newModel()
	m.scene=4
	for _,size:=range [][2]int{{48,24},{80,30},{160,48},{20,10}} {
		m.width,m.height=size[0],size[1]
		m.dash.advance(250*time.Millisecond)
		view:=m.dashboardView(tideui.BuiltinThemes[0])
		lines:=strings.Split(view,"\n")
		if len(lines)>m.height {t.Fatalf("height %d > %d",len(lines),m.height)}
		if m.width>=48 {for _,line:=range lines {if lipgloss.Width(line)>m.width {t.Fatalf("width %d > %d",lipgloss.Width(line),m.width)}}}
	}
}
func TestDashboardCursor(t *testing.T) {
	d:=newDashboard()
	d.key("right",80)
	if d.cursor!=41 {t.Fatal(d.cursor)}
	d.key("enter",80)
	if d.cursor!=-1 {t.Fatal(d.cursor)}
	d.pointer(30,10,80,30)
	if d.cursor!=30 {t.Fatal(d.cursor)}
}
