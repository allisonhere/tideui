package motion

import (
	"image/color"
	"math"
	"testing"
	"time"
	"unicode/utf8"
)

func TestTransitionRetargetAndFinal(t *testing.T) {
	a:=NewTransition(0, time.Second, Linear)
	a.To(10)
	if !a.Advance(500*time.Millisecond) || a.Value!=5 { t.Fatal(a) }
	a.To(0)
	if a.Value!=5 { t.Fatal("retarget jumped") }
	if a.Advance(time.Second) || a.Value!=0 || a.Active() { t.Fatal(a) }
}
func TestImmediateAndNegativeDelta(t *testing.T) {
	a:=NewTransition(1,0,nil)
	a.To(2)
	if a.Active() || a.Value!=2 { t.Fatal(a) }
	b:=NewTransition(0,time.Second,nil)
	b.To(1)
	b.Advance(-time.Second)
	if b.Value!=0 || !b.Active() { t.Fatal(b) }
}
func TestSpringRetargetAndRest(t *testing.T) {
	s:=NewSpring(0,SpringOptions{})
	s.To(1)
	s.Advance(50*time.Millisecond)
	v,x:=s.Velocity,s.Value
	if v<=0 || x<=0 { t.Fatal(s) }
	s.To(0)
	if s.Velocity!=v || s.Value!=x { t.Fatal("retarget jumped") }
	for i:=0;i<600 && s.Active();i++ { s.Advance(16*time.Millisecond) }
	if s.Active() || s.Value!=0 || s.Velocity!=0 { t.Fatal(s) }
}
func TestSpringLongFrameAndSnap(t *testing.T) {
	s:=NewSpring(0,SpringOptions{})
	s.To(1)
	s.Advance(time.Hour)
	if math.IsNaN(s.Value) || math.Abs(s.Value)>2 { t.Fatal(s) }
	s.Snap(s.Target)
	if s.Active() || s.Value!=1 { t.Fatal(s) }
}
func TestBlend(t *testing.T) {
	a,b:=color.NRGBA{A:255},color.NRGBA{R:255,A:255}
	if Blend(a,b,.5).R!=128 || Blend(a,b,2)!=b || Blend(a,b,-1)!=a { t.Fatal("blend") }
}
func TestBrailleMapping(t *testing.T) {
	c:=NewCanvas(2,1)
	c.Set(0,0);c.Set(1,3);c.Set(-1,0);c.Set(4,4)
	if got:=c.Lines(false)[0];got!="⢁ " { t.Fatalf("got %q",got) }
	if utf8.RuneCountInString(c.Lines(true)[0])!=2 { t.Fatal("ascii width") }
	c.Clear()
	if c.Lines(false)[0]!="  " { t.Fatal("clear") }
}
func TestCanvasClippedLine(t *testing.T) {
	c:=NewCanvas(2,1)
	c.Line(-1000000,0,1000000,0)
	if c.Lines(false)[0]!="⠉⠉" { t.Fatal(c.Lines(false)) }
	c.Clear()
	c.Line(-2,-2,-1,-1)
	if c.Lines(false)[0]!="  " { t.Fatal("offscreen") }
	if len(NewCanvas(0,0).Lines(false))!=0 { t.Fatal("empty") }
}
