package motion

import (
	"math"
	"strings"
)

// Canvas is a monochrome Braille dot buffer (2 by 4 dots per terminal cell).
// It emits plain text; the host applies theme colors and owns terminal output.
type Canvas struct {
	cols, rows int
	cells []byte
}

// NewCanvas accepts dimensions in terminal cells. Nonpositive dimensions
// produce an empty canvas. Bounds protect against accidental huge allocations.
func NewCanvas(cols, rows int) *Canvas {
	if cols <= 0 || rows <= 0 || cols > 1000 || rows > 1000 {
		return &Canvas{}
	}
	return &Canvas{cols:cols,rows:rows,cells:make([]byte,cols*rows)}
}

// Width is the canvas width in dots, two per cell.
func (c *Canvas) Width() int { return c.cols*2 }

// Height is the canvas height in dots, four per cell.
func (c *Canvas) Height() int { return c.rows*4 }

// Clear removes every dot.
func (c *Canvas) Clear() { clear(c.cells) }

// Set clips out-of-bounds dots without affecting other cells.
func (c *Canvas) Set(x,y int) {
	if x<0 || y<0 || x>=c.Width() || y>=c.Height() { return }
	dots := [4][2]byte{{1,8},{2,16},{4,32},{64,128}}
	c.cells[(y/4)*c.cols+x/2] |= dots[y%4][x%2]
}

// Line samples a clipped line in dot coordinates.
func (c *Canvas) Line(x0,y0,x1,y1 int) {
	if c.Width()==0 || c.Height()==0 { return }
	// Liang-Barsky clipping avoids walking enormous off-screen lines.
	x,y:=float64(x0),float64(y0)
	dx,dy:=float64(x1)-x,float64(y1)-y
	lo,hi:=0.0,1.0
	for _,edge:=range [][2]float64{{-dx,x},{dx,float64(c.Width()-1)-x},{-dy,y},{dy,float64(c.Height()-1)-y}} {
		p,q:=edge[0],edge[1]
		if p==0 { if q<0 { return }; continue }
		r:=q/p
		if p<0 { lo=math.Max(lo,r) } else { hi=math.Min(hi,r) }
		if lo>hi { return }
	}
	ax,ay,bx,by:=x+lo*dx,y+lo*dy,x+hi*dx,y+hi*dy
	n:=int(math.Ceil(math.Max(math.Abs(bx-ax),math.Abs(by-ay))))
	if n==0 { c.Set(int(math.Round(ax)),int(math.Round(ay))); return }
	for i:=0;i<=n;i++ {
		t:=float64(i)/float64(n)
		c.Set(int(math.Round(ax+(bx-ax)*t)),int(math.Round(ay+(by-ay)*t)))
	}
}

// Lines returns exactly one string per terminal row. ASCII mode uses a
// density ramp in place of Braille and requires no graphics protocol.
func (c *Canvas) Lines(ascii bool) []string {
	out:=make([]string,c.rows)
	for y:=0;y<c.rows;y++ {
		var b strings.Builder
		for _,dots:=range c.cells[y*c.cols:(y+1)*c.cols] {
			if dots==0 { b.WriteByte(' '); continue }
			if ascii {
				n:=0
				for bits:=dots;bits!=0;bits&=bits-1 { n++ }
				b.WriteByte(" .:-=+*#@"[n])
			} else { b.WriteRune(rune(0x2800)+rune(dots)) }
		}
		out[y]=b.String()
	}
	return out
}
