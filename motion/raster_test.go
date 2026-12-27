package motion

import (
	"image/color"
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)
func TestRasterComposition(t *testing.T) {
	bg:=color.NRGBA{A:255}
	red:=color.NRGBA{R:255,A:255}
	r:=NewRaster(4,2,bg)
	r.Dot(0,0,red,.5)
	if r.Pixel(0,0).R!=128 {t.Fatal(r.Pixel(0,0))}
	r.Fill(-2,-2,3,3,red,1)
	if r.Pixel(0,0)!=red || r.Pixel(1,0)!=bg {t.Fatal("clip")}
	r.Clear()
	r.Bar(0,1,4,.375,bg,red)
	if r.Pixel(0,1).R==0||r.Pixel(1,1).R==0||r.Pixel(2,1)!=bg {t.Fatal("fractional bar")}
	for _,s:=range r.Lines(true) {if utf8.RuneCountInString(s)!=4 {t.Fatal("width")}}
}
func TestRasterAreaGlowDigits(t *testing.T) {
	bg:=color.NRGBA{A:255}
	ink:=color.NRGBA{G:255,A:255}
	r:=NewRaster(12,4,bg)
	r.Area([]float64{.8,.5,.2},ink,.5)
	if r.Pixel(0,2)==bg {t.Fatal("area")}
	r.Glow(8,3,3,ink,1)
	if r.Pixel(8,3)!=ink||r.Pixel(7,3)==bg {t.Fatal("glow")}
	r.Clear()
	if x:=r.Digits(0,0,"12",ink);x!=8||r.Pixel(1,0)!=ink {t.Fatal("digits")}
	r.Trail(11,7,3,ink)
	if r.Pixel(11,7)!=ink||r.Pixel(10,7)==bg {t.Fatal("trail")}
}

func TestTransparentDotPreservesFractionalEdge(t *testing.T) {
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })

	r := NewRaster(1, 2, color.NRGBA{A: 255})
	ink := color.NRGBA{R: 255, A: 255}
	r.Area([]float64{.5}, ink, .5)
	if got := ansi.Strip(r.Lines(false)[0]); got != "▂" {
		t.Fatalf("expected the fractional edge, got %q", got)
	}

	before := r.Lines(false)[0]
	r.Dot(0, 0, ink, 0)
	r.Dot(0, 1, color.NRGBA{G: 255}, 1)
	if got := r.Lines(false)[0]; got != before {
		t.Fatalf("transparent draws changed the edge: %q → %q", before, got)
	}

	r.Dot(0, 0, ink, 1)
	if got := ansi.Strip(r.Lines(false)[0]); got != "▀" {
		t.Fatalf("opaque draw did not replace the fractional edge: %q", got)
	}
}

func TestFractionalEdgeAndDither(t *testing.T) {
	bg:=color.NRGBA{A:255}
	ink:=color.NRGBA{R:100,G:150,B:200,A:255}
	r:=NewRaster(3,4,bg)
	r.Area([]float64{.65,.4,.25},ink,.5)
	if len(r.edges)!=3 {t.Fatal("missing fractional edges")}
	for _,e:=range r.edges {if e.eighths<1||e.eighths>8 {t.Fatal(e)}}
	r.Dither=true
	for _,line:=range r.Lines(true) {if utf8.RuneCountInString(line)!=3 {t.Fatal("width")}}
	r.Clear()
	if len(r.edges)!=0 {t.Fatal("stale edges")}
}
