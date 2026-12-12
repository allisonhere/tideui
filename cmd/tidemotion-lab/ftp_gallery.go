package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/allisonhere/tideui"
	"github.com/allisonhere/tideui/motion"
	"github.com/charmbracelet/lipgloss"
)

var ftpStyles = [...]string{"Aurora", "Pulse", "Spectrum", "Radar", "Classic"}
type ftpPalette struct {
	name string
	colors [5]color.NRGBA
}
var ftpPalettes = [...]ftpPalette{
	{"Ocean neon",[5]color.NRGBA{rgb(0x32e6d0),rgb(0x42a5ff),rgb(0xb38aff),rgb(0xffc15c),rgb(0xff6492)}},
	{"Sunset",[5]color.NRGBA{rgb(0xffc75d),rgb(0xff795f),rgb(0xdf83ff),rgb(0xf6a7dc),rgb(0x83e5ff)}},
	{"Electric",[5]color.NRGBA{rgb(0xa6ff4d),rgb(0x20d9ff),rgb(0x897bff),rgb(0xffe05b),rgb(0xff62b0)}},
}
var ftpFiles = [...]string{"archive.tar", "photos.zip", "backup.img", "video.mkv", "assets.zip", "mirror.iso"}
const ftpHistory=256
const ftpStep=250*time.Millisecond
type ftpGallery struct {
	style,palette int
	elapsed float64
	clock time.Duration
	samples int
	history [6][ftpHistory]float64
	distance [6]float64
	speed [6]*motion.Transition
	peak []float64
}
func ftpSignal(i int,t float64) float64 {
	k:=float64(i)
	return math.Max(0,math.Min(1,.42+.20*math.Sin(t*.44+k*1.3)+.16*math.Sin(t*1.3+k*.8)+.075*math.Cos(t*2.8+k)))
}
func newFTPGallery() *ftpGallery {
	f:=&ftpGallery{}
	for i:=range f.history {
		for j:=range f.history[i] {f.history[i][j]=ftpSignal(i,float64(j-ftpHistory+1)/4)}
		f.speed[i]=motion.NewTransition(f.history[i][ftpHistory-1],350*time.Millisecond,motion.EaseOut)
		f.distance[i]=float64(i)*.16
	}
	return f
}
func (f *ftpGallery) advance(dt time.Duration) {
	if dt<=0{return}
	f.elapsed+=dt.Seconds()
	f.clock+=dt
	for f.clock>=ftpStep {
		f.clock-=ftpStep
		f.samples++
		for i:=range f.history {
			h:=&f.history[i]
			copy(h[:],h[1:])
			h[ftpHistory-1]=ftpSignal(i,float64(f.samples)/4)
			f.speed[i].To(h[ftpHistory-1])
		}
	}
	for i,t:=range f.speed {
		t.Advance(dt)
		f.distance[i]=math.Mod(f.distance[i]+dt.Seconds()*t.Value*.38,1)
	}
	// Peak hold and decay depend on elapsed time, not the renderer.
	for i:=range f.peak {f.peak[i]=math.Max(0,f.peak[i]-dt.Seconds()*.17)}
	for i:=range f.peak {f.peak[i]=math.Max(f.peak[i],f.sample(-1,i,len(f.peak)))}
}
// sample interpolates a shared history so changing graph style doesn't change data.
func (f *ftpGallery) sample(lane,x,width int) float64 {
	if width<=0{return 0}
	p:=float64(f.clock)/float64(ftpStep)
	at:=float64(ftpHistory-2)-float64(width-1-x)+p
	at=math.Max(0,math.Min(ftpHistory-1,at))
	j:=int(at)
	sum:=0.0
	for i,h:=range f.history {
		if lane>=0 && i!=lane {continue}
		sum+=h[j]+(h[min(j+1,ftpHistory-1)]-h[j])*(at-float64(j))
	}
	if lane<0 {sum/=float64(len(f.history))}
	return sum
}
func (f *ftpGallery) series(lane,w int) []float64 {
	out:=make([]float64,w)
	for i:=range out {out[i]=f.sample(lane,i,w)}
	return out
}
func ftpCellLabel(s string,w int,c color.NRGBA) string {
	return ink(c).Render(fit(s,w))
}
func (m *model) ftpView(theme tideui.Theme) string {
	w,h:=min(m.width,160),m.height
	if w<48||h<16 {return "FTP graph gallery: resize to 48 x 16. 1-4 other scenes, q quit."}
	f:=m.ftp
	p:=ftpPalettes[f.palette]
	bg:=rgb(0x080e18)
	fg:=rgb(0xe2ecf8)
	grid:=rgb(0x1a293a)
	muted:=rgb(0x8ba1b8)
	ascii:=theme.UsesASCII()
	title:=ink(fg).Bold(true)
	status:="LIVE"
	if m.paused {status="PAUSED"}
	if m.reduced {status="REDUCED MOTION"}
	up,down:=0.0,0.0
	for i,t:=range f.speed {
		if i<3 {up+=t.Value*40} else {down+=t.Value*40}
	}
	lines:=[]string{
		title.Render(fit("TIDEMOTION / TideFTP graph gallery",w)),
		ftpCellLabel(fmt.Sprintf("%s  |  %s  |  %s  |  simulated data",ftpStyles[f.style],p.name,status),w,p.colors[0]),
		ftpCellLabel(fmt.Sprintf("UPLOAD %.1f MB/s   DOWNLOAD %.1f MB/s   TOTAL %.1f MB/s",up,down,up+down),w,fg),
	}
	nav:=""
	for i,name:=range ftpStyles {
		s:=" "+name+" "
		if i==f.style {nav+=lipgloss.NewStyle().Foreground(lipgloss.Color("#080e18")).Background(lipgloss.Color(fmt.Sprintf("#%02x%02x%02x",p.colors[0].R,p.colors[0].G,p.colors[0].B))).Bold(true).Render(s)} else {nav+=ink(muted).Render(s)}
	}
	lines=append(lines,nav,"")
	rows:=min(18,h-9)
	switch f.style {
	case 0:
		lines=append(lines,ftpCellLabel("AURORA / gradient throughput + live glow",w,p.colors[1]))
		r:=motion.NewRaster(w,rows,bg)
		r.Dither=true
		for y:=0;y<r.Height();y+=max(2,r.Height()/5) {r.Fill(0,y,w,1,grid,1)}
		// Aggregate download and upload areas on a common normalized scale.
		u,d:=make([]float64,w),make([]float64,w)
		for x:=0;x<w;x++ {
			for i:=0;i<3;i++ {u[x]+=f.sample(i,x,w)/6}
			for i:=3;i<6;i++ {d[x]+=f.sample(i,x,w)/6}
			d[x]+=u[x]
		}
		r.Area(d,p.colors[1],.82)
		r.Area(u,p.colors[0],.72)
		y:=int((1-d[w-1])*float64(r.Height()-1))
		r.Glow(w-1,y,3.5+.7*math.Sin(f.elapsed*4),p.colors[2],.9)
		r.Dot(w-1,y,fg,1)
		lines=append(lines,r.Lines(ascii)...)
		lines=append(lines,ftpCellLabel("Total = blue series; upload = accent series. Same scale, 0-240 MB/s.",w,muted))
	case 1:
		lines=append(lines,ftpCellLabel("PULSE / six concurrent file streams",w,p.colors[0]))
		lab:=min(24,w/3)
		for i,name:=range ftpFiles {
			c:=p.colors[i%len(p.colors)]
			arrow:=">>"
			if i>=3 {arrow="<<"}
			r:=motion.NewRaster(w-lab,1,bg)
			r.Fill(0,1,r.Width(),1,grid,1)
			for j:=0;j<3;j++ {
				pos:=math.Mod(f.distance[i]+float64(j)/3,1)
				x:=int(pos*float64(r.Width()))
				length:=3+int(f.speed[i].Value*10)
				if i<3 {r.Trail(x,0,length,c)} else {
					x=r.Width()-1-x
					for k:=0;k<=length;k++ {q:=1-float64(k)/float64(length+1);r.Dot(x+k,0,c,q*q)}
				}
			}
			label:=fmt.Sprintf("%s %s %2.0f",arrow,name,f.speed[i].Value*40)
			lines=append(lines,ftpCellLabel(label,lab,c)+r.Lines(ascii)[0])
			if h>=24 {lines=append(lines,"")}
		}
		lines=append(lines,ftpCellLabel(">> upload   << download   brightness and speed follow simulated bandwidth",w,muted))
	case 2:
		lines=append(lines,ftpCellLabel("SPECTRUM / segmented bandwidth history with peak hold",w,p.colors[3]))
		n:=max(1,w/3)
		// Peak history is indexed by display bucket; resize establishes a new view.
		// View itself stays read-only: peak storage is sized on resize.
		r:=motion.NewRaster(w,rows,bg)
		for i:=0;i<n;i++ {
			v:=f.sample(-1,i,n)
			top:=int((1-v)*float64(r.Height()-1))
			for y:=r.Height()-1;y>=top;y-- {
				if y%3==0 {continue}
				level:=1-float64(y)/float64(r.Height()-1)
				c:=motion.Blend(p.colors[0],p.colors[1],math.Min(1,level*2))
				if level>.5 {c=motion.Blend(p.colors[3],p.colors[4],math.Min(1,(level-.5)*2))}
				r.Fill(i*3,y,2,1,c,.9)
			}
			peak:=v
			if i<len(f.peak) {peak=math.Max(v,f.peak[i])}
			r.Fill(i*3,int((1-peak)*float64(r.Height()-1)),2,1,fg,1)
		}
		lines=append(lines,r.Lines(ascii)...)
		lines=append(lines,ftpCellLabel("White marks: recent peak per display column. Left: older; right: now.",w,muted))
	case 3:
		lines=append(lines,ftpCellLabel("RADAR / per-file bandwidth heatmap",w,p.colors[2]))
		lab:=min(19,w/3)
		for i,name:=range ftpFiles {
			r:=motion.NewRaster(w-lab,1,bg)
			for x:=0;x<r.Width();x++ {
				v:=f.sample(i,x,r.Width())
				c:=motion.Blend(bg,p.colors[i%len(p.colors)],math.Pow(v,.65))
				r.Fill(x,0,1,2,c,1)
			}
			lines=append(lines,ftpCellLabel(name,lab,p.colors[i%len(p.colors)])+r.Lines(ascii)[0])
			if h>=24 {lines=append(lines,"")}
		}
		lines=append(lines,ftpCellLabel("Older history  <--------------------------------->  Now",w,muted))
	case 4:
		lines=append(lines,ftpCellLabel("CLASSIC / phosphor Braille line",w,rgb(0x33ff66)))
		c:=motion.NewCanvas(w,rows)
		prev:=0
		for x:=0;x<c.Width();x++ {
			y:=int((1-f.sample(-1,x/2,w))*float64(c.Height()-1))
			if x==0 {c.Set(x,y)} else {c.Line(x-1,prev,x,y)}
			prev=y
		}
		for _,line:=range c.Lines(ascii) {lines=append(lines,ink(rgb(0x33ff66)).Render(line))}
		lines=append(lines,ftpCellLabel("Classic-style comparison; production TideFTP is unchanged.",w,muted))
	}
	footer:=ftpCellLabel("g / arrows style   p palette   space pause   r motion   1-5 scenes   q quit",w,muted)
	if len(lines)>h-1 {lines=lines[:h-1]}
	for len(lines)<h-1 {lines=append(lines,"")}
	return strings.Join(append(lines,footer),"\n")
}
