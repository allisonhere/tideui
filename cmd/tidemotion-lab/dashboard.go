package main

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/allisonhere/tideui"
	"github.com/allisonhere/tideui/motion"
	"github.com/charmbracelet/lipgloss"
)

const sampleInterval=250*time.Millisecond
const historySize=256
type dashboard struct {
	clock time.Duration
	elapsed float64
	samples int
	history [4][historySize]float64
	shown [4]*motion.Transition
	loads [3]*motion.Transition
	cursor int
	total float64
}
func signal(i int,t float64) float64 {
	switch i {
	case 0: return .62+.12*math.Sin(t*.43)+.075*math.Sin(t*1.37)+.032*math.Sin(t*3.1)
	case 1: return .48+.10*math.Sin(t*.43+.5)+.055*math.Sin(t*1.21)
	case 2: return .35+.11*math.Sin(t*.82)+.055*math.Cos(t*2.1)
	default: return .17+.07*math.Sin(t*.54)+.035*math.Sin(t*2.7)
	}
}
func newDashboard() *dashboard {
	d:=&dashboard{cursor:-1,total:48201337}
	for i:=range d.history {
		for j:=range d.history[i] {d.history[i][j]=signal(i,float64(j-historySize+1)/4)}
		d.shown[i]=motion.NewTransition(d.history[i][historySize-1],450*time.Millisecond,motion.EaseOut)
	}
	for i:=range d.loads {d.loads[i]=motion.NewTransition(.3+float64(i)*.15,650*time.Millisecond,motion.EaseOut)}
	return d
}
func (d *dashboard) advance(dt time.Duration) {
	if dt<=0 {return}
	d.elapsed+=dt.Seconds()
	d.total+=d.shown[0].Value*2400*dt.Seconds()
	d.clock+=dt
	for d.clock>=sampleInterval {
		d.clock-=sampleInterval
		d.samples++
		for i:=range d.history {
			h:=&d.history[i]
			copy(h[:],h[1:])
			h[historySize-1]=signal(i,float64(d.samples)/4)
			d.shown[i].To(h[historySize-1])
		}
		for i,t:=range d.loads {t.To(.5+.27*math.Sin(d.elapsed*.23+float64(i)*1.8))}
	}
	for _,t:=range d.shown {t.Advance(dt)}
	for _,t:=range d.loads {t.Advance(dt)}
}
func (d *dashboard) series(i,w int) []float64 {
	out:=make([]float64,w)
	phase:=float64(d.clock)/float64(sampleInterval)
	for x:=range out {
		at:=float64(historySize-2)-float64(w-1-x)+phase
		at=math.Max(0,math.Min(historySize-1,at))
		j:=int(at)
		f:=at-float64(j)
		out[x]=d.history[i][j]*(1-f)+d.history[i][min(historySize-1,j+1)]*f
	}
	return out
}
func (d *dashboard) key(key string,w int) {
	if key=="enter" {d.cursor=-1;return}
	if w<1 {return}
	if d.cursor<0 {d.cursor=w/2}
	if key=="left" {d.cursor=max(0,d.cursor-1)} else {d.cursor=min(w-1,d.cursor+1)}
}
func (m *model) dashboardWidth() int {return max(0,min(m.width,160))}
func plotRows(height int) int {return max(3,min(12,height-19))}
func (d *dashboard) pointer(x,y,w,h int) {
	if w>=48 && h>=24 && x>=0 && x<w && y>=9 && y<9+plotRows(h) {d.cursor=x} else {d.cursor=-1}
}
func rgb(v uint32) color.NRGBA {return color.NRGBA{R:uint8(v>>16),G:uint8(v>>8),B:uint8(v),A:255}}
func themeRGB(c lipgloss.Color,fallback uint32) color.NRGBA {
	s:=strings.TrimPrefix(string(c),"#")
	if len(s)==6 {if v,err:=strconv.ParseUint(s,16,32);err==nil {return rgb(uint32(v))}}
	return rgb(fallback)
}
func ink(c color.NRGBA) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(fmt.Sprintf("#%02x%02x%02x",c.R,c.G,c.B)))
}
func fit(s string,w int) string {
	if w<=0 {return ""}
	r:=[]rune(s)
	if len(r)>w {return string(r[:w])}
	return s+strings.Repeat(" ",w-len(r))
}
func metricText(i int,v float64) string {
	switch i {
	case 0:return fmt.Sprintf("%.0f",v*2400)
	case 1:return fmt.Sprintf("%.1f",v*100)
	case 2:return fmt.Sprintf("%.0f",v*300)
	default:return fmt.Sprintf("%.2f",v*1.5)
	}
}
func (m *model) dashboardView(theme tideui.Theme) string {
	w,h:=m.dashboardWidth(),m.height
	if w<48||h<24 {return "Live dashboard needs 48 columns × 24 rows. 1–3 other scenes; q quit."}
	d:=m.dash
	bg:=themeRGB(theme.Bg,0x10151b)
	fg:=themeRGB(theme.Fg,0xf0f3f7)
	panel:=motion.Blend(bg,fg,.055)
	grid:=motion.Blend(bg,fg,.11)
	palette:=[4]color.NRGBA{rgb(0x52a8ff),rgb(0x0ac7b4),rgb(0xffb224),rgb(0xff6166)}
	green:=rgb(0x62c073)
	ascii:=theme.UsesASCII()
	state:="LIVE / simulated data"
	if m.paused {state="PAUSED / simulated data"}
	if m.reduced {state="REDUCED MOTION / simulated data"}
	title:=ink(fg).Bold(true)
	muted:=lipgloss.NewStyle().Foreground(theme.Dimmed)
	lines:=[]string{title.Render(fit("TIDEMOTION / service dashboard",w/2))+muted.Render(fit(state,w-w/2))}
	// Four metric cards. At narrow sizes the labels shorten, not the plot.
	names:=[4]string{"Requests","Cache %","p99 ms","Error %"}
	cards:=[4][]string{}
	for i:=range cards {
		cw:=w/4
		if i==3 {cw+=w%4}
		c:=motion.NewRaster(cw-1,3,panel)
		c.Dither=true
		value:=metricText(i,d.shown[i].Value)
		label:=names[i]
		end:=0
		if cw>=32 && !ascii {end=c.Digits(1,0,value,fg)} else {
			short:=[4]string{"Req","Cache","p99","Err"}
			label=short[i]+" "+value
		}
		if end<c.Width()-3 {
			n:=c.Width()-end
			sub:=motion.NewRaster(n,3,panel)
			sub.Area(d.series(i,n),palette[i],.55)
			for y:=0;y<sub.Height();y++ {for x:=0;x<n;x++ {c.Dot(end+x,y,sub.Pixel(x,y),1)}}
		}
		cards[i]=append([]string{ink(palette[i]).Render(fit(label,cw-1))},c.Lines(ascii)...)
		for row:=range cards[i] {cards[i][row]+=" "}
	}
	for row:=0;row<4;row++ {lines=append(lines,cards[0][row]+cards[1][row]+cards[2][row]+cards[3][row])}
	// Moving requests with semantic colors and independent speeds.
	lines=append(lines,title.Render(fit(fmt.Sprintf("LIVE REQUESTS  /  %.0f today",d.total),w)))
	flow:=motion.NewRaster(w,2,panel)
	for i:=0;i<44;i++ {
		k:=i%4
		speed:=[4]float64{.34,.62,.13,.24}[k]
		x:=int(math.Mod(float64(i)*.381966+d.elapsed*speed,1)*float64(w))
		flow.Trail(x,i%4,2+int(speed*8),palette[k])
	}
	lines=append(lines,flow.Lines(ascii)...)
	lines=append(lines,title.Render(fit("EDGE REQUESTS   /   blue: total   teal: cache",w)))
	// Continuous sample interpolation scrolls the plot; markers use half pixels.
	chart:=motion.NewRaster(w,plotRows(h),panel)
	chart.Dither=true
	for y:=2;y<chart.Height();y+=max(2,chart.Height()/4) {chart.Fill(0,y,w,1,grid,1)}
	a,b:=d.series(0,w),d.series(1,w)
	chart.Area(a,palette[0],.48)
	chart.Area(b,palette[1],.44)
	y:=int((1-a[w-1])*float64(chart.Height()-1))
	chart.Glow(w-1,y,3.5+.9*math.Sin(d.elapsed*4),palette[0],.75)
	chart.Dot(w-1,y,fg,1)
	at:=d.cursor
	if at<0 {at=w-1}
	at=min(w-1,max(0,at))
	if d.cursor>=0 {
		chart.Fill(at,0,1,chart.Height(),fg,.20)
		for _,s:=range [][]float64{a,b} {
			py:=int((1-s[at])*float64(chart.Height()-1))
			chart.Glow(at,py,3,fg,.6);chart.Dot(at,py,fg,1)
		}
	}
	lines=append(lines,chart.Lines(ascii)...)
	lines=append(lines,muted.Render(fit(fmt.Sprintf("Sample %d/%d  ·  requests %.0f/s  ·  cache %.0f/s",at+1,w,a[at]*2400,b[at]*2400),w)))
	// Heatmap and live region bars share the same raster primitives.
	half:=w/2
	hm:=motion.NewRaster(half,3,panel)
	for day:=0;day<3;day++ {
		for slot:=0;slot<12;slot++ {
			v:=.12+.72*math.Max(0,math.Sin(float64(slot-2)*math.Pi/10))*(.7+float64(day)*.14)
			if day==2 && slot==7 {v=math.Min(1,v+.15*(1+math.Sin(d.elapsed*3)))}
			x0:=slot*half/12
			x1:=(slot+1)*half/12
			hm.Fill(x0,day*2,max(1,x1-x0-1),2,motion.Blend(grid,palette[0],v),1)
		}
	}
	lines=append(lines,title.Render(fit("ACTIVITY HEATMAP",half))+title.Render(fit("REGION LOAD",w-half)))
	hrows:=hm.Lines(ascii)
	for i,t:=range d.loads {
		remaining:=w-half
		r:=motion.NewRaster(max(1,remaining-15),1,panel)
		c:=palette[0];if t.Value>.7 {c=palette[2]}
		r.Bar(0,1,r.Width(),t.Value,grid,c)
		lines=append(lines,hrows[i]+muted.Render(fit([]string{"iad1","fra1","hnd1"}[i],6))+r.Lines(ascii)[0]+muted.Render(fit(fmt.Sprintf(" %3.0f%%",t.Value*100),9)))
	}
	// Deployment lifecycle, breathing status dot and fractional progress.
	lines=append(lines,title.Render(fit("DEPLOYMENTS",w)))
	for i,name:=range []string{"storefront","search","docs"} {
		p:=math.Mod(d.elapsed*.06+float64(i)*.38,1.25)
		if p>=1 {
			status,c:="● Ready",green
			if i==2 && int(d.elapsed/21)%2==1 {status,c="× Failed",palette[3]}
			lines=append(lines,ink(c).Render(fit(status,12))+title.Render(fit(name,w-12)))
			continue
		}
		pulse:=.45+.55*(.5+.5*math.Sin(d.elapsed*4))
		c:=motion.Blend(panel,palette[2],pulse)
		barw:=max(1,w-32)
		r:=motion.NewRaster(barw,1,panel)
		r.Bar(0,1,barw,p,grid,palette[2])
		status:="● Building"
		if p<.08 {status="○ Queued"}
		lines=append(lines,ink(c).Render(fit(status,12))+title.Render(fit(name,12))+r.Lines(ascii)[0]+muted.Render(fit(fmt.Sprintf(" %3.0f%%",p*100),8)))
	}
	// On small heights reserve the footer rather than overrun the terminal.
	footer:=muted.Render(fit("1–4 scenes  ←/→ inspect  Enter latest  space pause  r motion  t theme  q quit",w))
	if len(lines)>h-1 {lines=lines[:h-1]}
	for len(lines)<h-1 {lines=append(lines,"")}
	return strings.Join(append(lines,footer),"\n")
}
