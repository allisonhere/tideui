// TideMotion Visual Lab is an opt-in experiment, not a production app.
package main

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/allisonhere/tideui"
	"github.com/allisonhere/tideui/cmd/internal/launch"
	"github.com/allisonhere/tideui/motion"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const frameInterval = time.Second/30
type tickMsg time.Time

type model struct {
	width,height,scene,themeIndex int
	paused,reduced,pending bool
	phase float64
	dash *dashboard
	ftp *ftpGallery
	last time.Time
	spring *motion.Spring
	transition *motion.Transition
	picker tideui.ThemePicker
}
func newModel() *model {
	return &model{scene:1,themeIndex:themeIndex(launch.Theme(tideui.BuiltinThemes).Name),dash:newDashboard(),ftp:newFTPGallery(),spring:motion.NewSpring(.25,motion.SpringOptions{Damping:15}),transition:motion.NewTransition(.25,450*time.Millisecond,motion.EaseOut)}
}
func themeIndex(name string) int {
	return slices.IndexFunc(tideui.BuiltinThemes,func(t tideui.Theme) bool {return t.Name==name})
}
func (m *model) minSceneSize() (cols, rows int) {
	switch m.scene {
	case 4:
		return 48, 24
	case 5:
		return 48, 16
	default:
		return 30, 10
	}
}

func (m *model) sceneFits() bool {
	cols, rows := m.minSceneSize()
	return m.width >= cols && m.height >= rows
}

func (m *model) moving() bool {
	return m.sceneFits() && !m.paused && !m.reduced &&
		(m.scene != 2 || m.spring.Active() || m.transition.Active())
}
func (m *model) schedule() tea.Cmd {
	if !m.moving() { m.last=time.Time{}; return nil }
	if m.pending { return nil }
	m.pending=true
	if m.last.IsZero() { m.last=time.Now() }
	return tea.Tick(frameInterval,func(t time.Time) tea.Msg {return tickMsg(t)})
}
func (m *model) Init() tea.Cmd { return m.schedule() }
func (m *model) Update(msg tea.Msg) (tea.Model,tea.Cmd) {
	switch msg:=msg.(type) {
	case tea.WindowSizeMsg:
		m.width,m.height=msg.Width,msg.Height
		n:=max(0,min(m.width,160)/3)
		if len(m.ftp.peak)!=n {m.ftp.peak=make([]float64,n)}
	case tea.KeyMsg:
		if msg.String()!="ctrl+c" && m.picker.Opened() && m.sceneFits() {
			m.picker.Update(msg)
			m.themeIndex=themeIndex(m.picker.PreviewTheme().Name)
			return m,m.schedule()
		}
		switch msg.String() {
		case "q","ctrl+c": return m,tea.Quit
		case "tab": m.scene=m.scene%5+1
		case "shift+tab": m.scene=(m.scene+3)%5+1
		case "1": m.scene=1
		case "2": m.scene=2
		case "3": m.scene=3
		case "4": m.scene=4
		case "5": m.scene=5
		case "g": if m.scene==5 {m.ftp.style=(m.ftp.style+1)%len(ftpStyles)}
		case "p": if m.scene==5 {m.ftp.palette=(m.ftp.palette+1)%len(ftpPalettes)}
		case " ": m.paused=!m.paused; m.last=time.Time{}
		case "r":
			m.reduced=!m.reduced
			m.last=time.Time{}
			if m.reduced {m.spring.Snap(m.spring.Target);m.transition.Snap(m.transition.Target)}
		case "t": m.picker.Open(tideui.BuiltinThemes[m.themeIndex].Name)
		case "enter","left","right":
			if m.scene==5 {
				if msg.String()=="left" {m.ftp.style=(m.ftp.style+len(ftpStyles)-1)%len(ftpStyles)} else {m.ftp.style=(m.ftp.style+1)%len(ftpStyles)}
			} else if m.scene==4 {
				m.dash.key(msg.String(),m.dashboardWidth())
			} else if m.scene==2 {
				target:=.85
				if m.spring.Target>.5 {target=.25}
				if msg.String()=="left" {target=.25}
				if msg.String()=="right" {target=.85}
				if m.reduced {m.spring.Snap(target);m.transition.Snap(target)} else {m.spring.To(target);m.transition.To(target)}
			}
		}
	case tea.MouseMsg:
		if m.scene==4 {m.dash.pointer(msg.X,msg.Y,m.dashboardWidth(),m.height)}
	case tickMsg:
		m.pending=false
		if m.moving() {
			now:=time.Time(msg)
			dt:=frameInterval
			if !m.last.IsZero() && now.After(m.last) {dt=now.Sub(m.last)}
			m.last=now
			if dt>100*time.Millisecond {dt=100*time.Millisecond}
			m.phase+=dt.Seconds()
			if m.scene==4 {m.dash.advance(dt)}
			if m.scene==5 {m.ftp.advance(dt)}
			if m.scene==2 {m.spring.Advance(dt);m.transition.Advance(dt)}
		}
	}
	return m,m.schedule()
}
func wave(c *motion.Canvas,phase float64) {
	h:=float64(c.Height())
	for layer:=0;layer<3;layer++ {
		prev:=0
		for x:=0;x<c.Width();x++ {
			u:=float64(x)/math.Max(1,float64(c.Width()-1))
			y:=int(h*(.48+float64(layer)*.13+.13*math.Sin(u*12-phase*1.7+float64(layer)*.65)+.07*math.Sin(u*23+phase*.9)))
			if x>0 { c.Line(x-1,prev,x,y) } else {c.Set(x,y)}
			prev=y
		}
	}
}
func particles(c *motion.Canvas,phase float64) {
	w,h:=float64(c.Width()),float64(c.Height())
	for i:=0;i<70;i++ {
		seed:=float64(i)
		angle:=seed*2.39996323+phase*.2
		r:=math.Mod(seed*.173+phase*.24,1)
		x:=int(w/2+math.Cos(angle)*r*w*.47)
		y:=int(h/2+math.Sin(angle)*r*h*.47)
		c.Set(x,y)
		if i%5==0 {c.Set(x+1,y)}
	}
}
func bar(v float64,width int,ascii bool) string {
	n:=int(math.Round(math.Max(0,math.Min(1,v))*float64(width)))
	full,empty:="█","░"
	if ascii {full,empty="#","-"}
	return strings.Repeat(full,n)+strings.Repeat(empty,width-n)
}
func (m *model) View() string {
	view:=m.sceneView()
	if !m.picker.Opened() || !m.sceneFits() {return view}
	r:=tideui.NewRenderer(tideui.BuiltinThemes[m.themeIndex],tideui.StyleOptions{PaneCorners:tideui.RoundCorners})
	return r.OverlayModal(view,m.picker.SoftModal(r,min(46,m.width-4),m.height,"motion").Content,m.width,m.height)
}
func (m *model) sceneView() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	if !m.sceneFits() {
		cols, rows := m.minSceneSize()
		return ansi.Truncate(fmt.Sprintf("Resize to %d x %d; q quits", cols, rows), m.width, "")
	}
	theme:=tideui.BuiltinThemes[m.themeIndex]
	if m.scene==4 {return m.dashboardView(theme)}
	if m.scene==5 {return m.ftpView(theme)}
	ascii:=theme.UsesASCII()
	r:=tideui.NewRenderer(theme,tideui.StyleOptions{Density:tideui.Compact,PaneCorners:tideui.RoundCorners})
	accent:=lipgloss.NewStyle().Foreground(theme.BorderFocus)
	muted:=lipgloss.NewStyle().Foreground(theme.Dimmed)
	state:="live"
	if m.paused {state="paused"}
	if m.reduced {state="reduced motion"}
	nav:=[]string{}
	for i,name:=range []string{"Ocean wave","Spring & easing","Particle field","Live dashboard","FTP graph gallery"} {
		nav=append(nav,r.RenderRow(tideui.Row{Prefix:fmt.Sprintf("%d ",i+1),Text:name,Selected:m.scene==i+1},max(8,m.width/3-4)))
	}
	w,h:=max(8,min(100,m.width*2/3-6)),max(2,min(18,m.height-8))
	var content string
	switch m.scene {
	case 2:
		content=muted.Render("Enter / ← →  retarget") + "\n\n"+
			"Spring\n"+accent.Render(bar(m.spring.Value,w,ascii))+"\n"+
			fmt.Sprintf("%.3f  velocity %.3f",m.spring.Value,m.spring.Velocity)+"\n\n"+
			"Ease out\n"+accent.Render(bar(m.transition.Value,w,ascii))+"\n"+
			fmt.Sprintf("%.3f  target %.2f",m.transition.Value,m.transition.Target)
	default:
		c:=motion.NewCanvas(w,h)
		if m.scene==1 {wave(c,m.phase)} else {particles(c,m.phase)}
		lines:=c.Lines(ascii)
		for i:=range lines {lines[i]=accent.Render(lines[i])}
		content=strings.Join(lines,"\n")
	}
	return r.Render(tideui.Layout{Width:m.width,Height:m.height,Mode:tideui.SidebarOnly,SidebarRatio:1.0/3.0,
		Panes:[3]tideui.Pane{{Title:"TideMotion",Content:strings.Join(nav,"\n")},{Title:[]string{"Ocean wave","Spring & easing","Particle field","Live dashboard","FTP graph gallery"}[m.scene-1],Content:content,Focused:true}},
		Status:&tideui.StatusBar{Left:state+" · "+theme.Name,Right:"1-5 scene  space pause  r motion  t theme  "+launch.QuitHint()}})
}
func main() {
	if _,err:=tea.NewProgram(newModel(),tea.WithAltScreen(),tea.WithMouseCellMotion()).Run();err!=nil {fmt.Fprintln(os.Stderr,err);os.Exit(1)}
}
