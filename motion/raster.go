package motion

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// Raster is a bounded, colored half-block canvas: one pixel across and two
// down per terminal cell. It does not write to the terminal or own a clock.
type Raster struct {
	cols, rows int
	pixels []color.NRGBA
	background color.NRGBA
	edges map[int]fractionalEdge
	Dither bool // use fewer colors, with an ordered pattern to keep gradients smooth
}

type fractionalEdge struct { above, ink color.NRGBA; eighths int }

// NewRaster accepts dimensions in terminal cells. Nonpositive dimensions, and
// ones over 1000 columns or 500 rows, produce an empty raster.
func NewRaster(cols, rows int, background color.NRGBA) *Raster {
	if cols<1 || rows<1 || cols>1000 || rows>500 { return &Raster{} }
	background.A=255
	r:=&Raster{cols:cols, rows:rows, pixels:make([]color.NRGBA,cols*rows*2),background:background,edges:make(map[int]fractionalEdge)}
	r.Clear()
	return r
}

// Width is the raster width in pixels, one per cell.
func (r *Raster) Width() int {return r.cols}

// Height is the raster height in pixels, two per cell.
func (r *Raster) Height() int {return r.rows*2}

// Clear fills the raster with its background.
func (r *Raster) Clear() {for i:=range r.pixels {r.pixels[i]=r.background};clear(r.edges)}

// Pixel returns the color at x, y, or the background outside the raster.
func (r *Raster) Pixel(x,y int) color.NRGBA {
	if x<0 || y<0 || x>=r.Width() || y>=r.Height() {return r.background}
	return r.pixels[y*r.cols+x]
}
// Dot alpha-blends a color over the existing opaque pixel.
func (r *Raster) Dot(x,y int, ink color.NRGBA, alpha float64) {
	if x<0 || y<0 || x>=r.Width() || y>=r.Height() {return}
	p:=unit(alpha)*float64(ink.A)/255
	if p == 0 {
		return
	}
	ink.A=255
	i:=y*r.cols+x
	delete(r.edges,(y/2)*r.cols+x)
	r.pixels[i]=Blend(r.pixels[i],ink,p)
}
// Fill clips a half-open pixel rectangle.
func (r *Raster) Fill(x,y,w,h int, ink color.NRGBA, alpha float64) {
	if w<=0 || h<=0 {return}
	for py:=max(0,y);py<min(r.Height(),y+h);py++ {
		for px:=max(0,x);px<min(r.Width(),x+w);px++ {r.Dot(px,py,ink,alpha)}
	}
}
// Area renders normalized samples with a luminous edge and a fading fill.
// Non-finite samples are skipped; samples beyond the canvas are clipped.
func (r *Raster) Area(values []float64, ink color.NRGBA, opacity float64) {
	h:=float64(r.Height())
	if h==0 {return}
	edge:=Blend(ink,color.NRGBA{R:255,G:255,B:255,A:255},.28)
	for x,v:=range values {
		if x>=r.Width() {break}
		if math.IsNaN(v) || math.IsInf(v,0) {continue}
		y:=(1-unit(v))*(h-1)
		above:=r.Pixel(x,int(math.Floor(y)))
		for py:=int(math.Floor(y));py<r.Height();py++ {
			d:=float64(py)+.5-y
			if d<0 {continue}
			fade:=math.Pow(math.Max(0,1-d/math.Max(1,h-y)),1.65)
			r.Dot(x,py,ink,opacity*fade)
		}
		lo:=int(math.Floor(y))
		f:=y-float64(lo)
		r.Dot(x,lo,edge,1-f)
		r.Dot(x,lo+1,edge,f)
		// Represent the edge at eighth-cell resolution where the terminal
		// supports lower-block Unicode glyphs.
		row:=int(y/2)
		n:=int(math.Round((1-(y/2-float64(row)))*8))
		if n==0 {row++;n=8}
		if row<r.rows {r.edges[row*r.cols+x]=fractionalEdge{above:above,ink:edge,eighths:n}}
	}
}
// Glow draws a clipped, softly falling point highlight.
func (r *Raster) Glow(x,y int,radius float64,ink color.NRGBA,strength float64) {
	if radius<=0 || math.IsNaN(radius) || math.IsInf(radius,0) {return}
	radius=math.Min(radius,2000)
	for py:=max(0,int(math.Floor(float64(y)-radius)));py<min(r.Height(),int(math.Ceil(float64(y)+radius))+1);py++ {
		for px:=max(0,int(math.Floor(float64(x)-radius)));px<min(r.Width(),int(math.Ceil(float64(x)+radius))+1);px++ {
			d:=math.Hypot(float64(px-x),float64(py-y))
			if d<radius {r.Dot(px,py,ink,strength*math.Pow(1-d/radius,2))}
		}
	}
}
// Bar paints a one-pixel-high gradient track with fractional edge coverage.
func (r *Raster) Bar(x,y,width int,share float64,track,ink color.NRGBA) {
	if width<=0 || y<0 || y>=r.Height() {return}
	r.Fill(x,y,width,1,track,1)
	n:=unit(share)*float64(width)
	if n<=0 {return}
	for px:=max(0,x);px<min(r.Width(),x+width);px++ {
		i:=float64(px-x)
		if i>=n {break}
		tone:=Blend(track,ink,.35+.65*unit((i+1)/n))
		r.Dot(px,y,tone,unit(n-i))
	}
}
// Trail paints a moving point with a fading tail, left-to-right.
func (r *Raster) Trail(x,y,length int,ink color.NRGBA) {
	if length<0 {return}
	for i:=0;i<=min(length,1000);i++ {
		p:=1-float64(i)/float64(length+1)
		r.Dot(x-i,y,ink,p*p)
	}
}

// Digits draws compact 3x5 bitmap digits and decimal separators. It returns
// the next x coordinate, allowing a metric card to place a graph beside it.
func (r *Raster) Digits(x,y int,value string,ink color.NRGBA) int {
	glyphs:= [...]string{
		"111101101101111","010110010010111","111001111100111",
		"111001111001111","101101111001001","111100111001111",
		"111100111101111","111001010010010","111101111101111","111101111001111",
	}
	for _,ch:=range value {
		if ch=='.' || ch==',' {r.Dot(x,y+4,ink,1);x+=2;continue}
		if ch<'0'||ch>'9' {x+=4;continue}
		g:=glyphs[ch-'0']
		for i,p:=range g {if p=='1' {r.Dot(x+i%3,y+i/3,ink,1)}}
		x+=4
	}
	return x
}
func rasterHex(c color.NRGBA) lipgloss.Color {return lipgloss.Color(fmt.Sprintf("#%02x%02x%02x",c.R,c.G,c.B))}
func distance(a,b color.NRGBA) float64 {
	return (math.Abs(float64(a.R)-float64(b.R))+math.Abs(float64(a.G)-float64(b.G))+math.Abs(float64(a.B)-float64(b.B)))/765
}
// quantize applies a spatially stable 4x4 ordered dither to five-bit
// RGB levels, reducing style churn while retaining gradients.
func quantize(c color.NRGBA,x,y int) color.NRGBA {
	matrix:=[16]float64{.03125,.53125,.15625,.65625,.78125,.28125,.90625,.40625,.21875,.71875,.09375,.59375,.96875,.46875,.84375,.34375}
	threshold:=matrix[(y&3)*4+(x&3)]
	q:=func(v uint8) uint8 {
		n:=math.Min(31,math.Floor(float64(v)*31/255+threshold))
		return uint8(math.Round(n*255/31))
	}
	return color.NRGBA{R:q(c.R),G:q(c.G),B:q(c.B),A:c.A}
}
func (r *Raster) displayPixel(x,y int) color.NRGBA {
	c:=r.Pixel(x,y)
	if r.Dither && c!=r.background {return quantize(c,x,y)}
	return c
}

// Lines returns exactly rows strings of cols cells. Lip Gloss performs
// color-profile conversion. ASCII fallback needs no block glyphs or color.
func (r *Raster) Lines(ascii bool) []string {
	ascii=ascii || lipgloss.ColorProfile()==termenv.Ascii
	out:=make([]string,r.rows)
	type pair struct {top,bottom color.NRGBA}
	cache:=map[pair]lipgloss.Style{}
	for y:=0;y<r.rows;y++ {
		var b strings.Builder
		for x:=0;x<r.cols; {
			if e,ok:=r.edges[y*r.cols+x];ok && !ascii {
				glyph:=string(rune(0x2580+e.eighths))
				b.WriteString(lipgloss.NewStyle().Foreground(rasterHex(e.ink)).Background(rasterHex(e.above)).Render(glyph))
				x++
				continue
			}
			p:=pair{r.displayPixel(x,y*2),r.displayPixel(x,y*2+1)}
			n:=1
			for x+n<r.cols {
				if _,ok:=r.edges[y*r.cols+x+n];ok && !ascii {break}
				if r.displayPixel(x+n,y*2)!=p.top || r.displayPixel(x+n,y*2+1)!=p.bottom {break}
				n++
			}
			if ascii {
				contrast:=math.Max(distance(p.top,r.background),distance(p.bottom,r.background))
				i:=int(math.Round(contrast*8))
				b.WriteString(strings.Repeat(string(" .:-=+*#@"[i]),n))
			} else {
				style,ok:=cache[p]
				if !ok {style=lipgloss.NewStyle().Foreground(rasterHex(p.top)).Background(rasterHex(p.bottom));cache[p]=style}
				b.WriteString(style.Render(strings.Repeat("▀",n)))
			}
			x+=n
		}
		out[y]=b.String()
	}
	return out
}
