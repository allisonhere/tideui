// Package motion provides host-driven animation primitives for TideUI.
// It owns no timers, terminal output, or goroutines.
package motion

import (
	"image/color"
	"math"
	"time"
)

// Curve maps normalized elapsed time to normalized position.
type Curve func(float64) float64

func unit(x float64) float64 {
	if math.IsNaN(x) || x < 0 { return 0 }
	if x > 1 { return 1 }
	return x
}

// Linear moves at a constant speed.
func Linear(x float64) float64 { return unit(x) }

// EaseOut starts fast and slows into the target.
func EaseOut(x float64) float64 { x = 1-unit(x); return 1-x*x*x }

// EaseInOut starts and ends slowly.
func EaseInOut(x float64) float64 { x=unit(x); return x*x*(3-2*x) }

// Transition is an interruptible, duration-based scalar animation.
type Transition struct {
	Value, Target float64
	from float64
	elapsed, duration time.Duration
	curve Curve
	active bool
}

// NewTransition creates a transition at rest on initial. A nil curve is EaseOut,
// and a duration of zero or less jumps straight to each target.
func NewTransition(initial float64, duration time.Duration, curve Curve) *Transition {
	if curve == nil { curve = EaseOut }
	return &Transition{Value:initial, Target:initial, duration:duration, curve:curve}
}

// Active reports whether the transition is still moving.
func (t *Transition) Active() bool { return t.active }

// Snap jumps to value and stops there.
func (t *Transition) Snap(value float64) {
	t.Value, t.Target, t.from = value, value, value
	t.elapsed, t.active = 0, false
}

// To starts moving from the current value to target. The target it already has
// changes nothing.
func (t *Transition) To(target float64) {
	if target == t.Target { return }
	if t.duration <= 0 || target == t.Value { t.Snap(target); return }
	t.from, t.Target, t.elapsed, t.active = t.Value, target, 0, true
}
// Advance returns whether the animation needs another frame. Render even on
// the final call, when the exact target is reached.
func (t *Transition) Advance(dt time.Duration) bool {
	if !t.active || dt <= 0 { return t.active }
	if dt >= t.duration-t.elapsed { t.Snap(t.Target); return false }
	t.elapsed += dt
	p := t.curve(float64(t.elapsed)/float64(t.duration))
	t.Value = t.from + (t.Target-t.from)*p
	return true
}

// SpringOptions tune a damped harmonic oscillator in seconds. Values of zero or
// less use the defaults: stiffness 180, damping 24, mass 1, precision 0.001.
type SpringOptions struct { Stiffness, Damping, Mass, Precision float64 }

// Spring is an interruptible scalar animation that keeps its velocity when the
// target changes.
type Spring struct {
	Value, Target, Velocity float64
	options SpringOptions
	active bool
}

// NewSpring creates a spring at rest on initial.
func NewSpring(initial float64, o SpringOptions) *Spring {
	if o.Stiffness <= 0 { o.Stiffness = 180 }
	if o.Damping <= 0 { o.Damping = 24 }
	if o.Mass <= 0 { o.Mass = 1 }
	if o.Precision <= 0 { o.Precision = .001 }
	return &Spring{Value:initial,Target:initial,options:o}
}

// Active reports whether the spring is still moving.
func (s *Spring) Active() bool { return s.active }

// Snap jumps to value and stops there.
func (s *Spring) Snap(value float64) {
	s.Value, s.Target, s.Velocity, s.active = value, value, 0, false
}

// To starts moving toward target, keeping the current velocity.
func (s *Spring) To(target float64) {
	if target == s.Target { return }
	s.Target, s.active = target, true
}
// Advance integrates in small, bounded steps. Late terminal frames do not
// cause an unbounded catch-up loop. Retargeting preserves velocity.
func (s *Spring) Advance(dt time.Duration) bool {
	if !s.active || dt <= 0 { return s.active }
	remaining := math.Min(dt.Seconds(), .1)
	o := s.options
	// Scale integration step for stiff or low-mass springs.
	maxStep := math.Min(.005, math.Min(.15/math.Sqrt(o.Stiffness/o.Mass), .15*o.Mass/o.Damping))
	// Bound work even for pathological parameter values.
	if maxStep < .0001 { maxStep = .0001 }
	for remaining > 1e-10 {
		h := math.Min(remaining,maxStep)
		acc := (o.Stiffness*(s.Target-s.Value)-o.Damping*s.Velocity)/o.Mass
		s.Velocity += acc*h
		s.Value += s.Velocity*h
		remaining -= h
	}
	if math.IsNaN(s.Value) || math.IsInf(s.Value,0) || (math.Abs(s.Target-s.Value)<o.Precision && math.Abs(s.Velocity)<o.Precision) {
		s.Snap(s.Target)
	}
	return s.active
}

// Blend interpolates straight RGBA channels. Hosts can use semantic theme colors.
func Blend(a,b color.NRGBA, progress float64) color.NRGBA {
	p:=unit(progress)
	mix:=func(x,y uint8) uint8 { return uint8(math.Round(float64(x)+(float64(y)-float64(x))*p)) }
	return color.NRGBA{R:mix(a.R,b.R),G:mix(a.G,b.G),B:mix(a.B,b.B),A:mix(a.A,b.A)}
}
