package main

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestSceneWaitsForDrawableSize(t *testing.T) {
	for _, tc := range []struct {
		scene, cols, rows int
		sizeHint          string
	}{
		{1, 30, 10, "30 x 10"},
		{3, 30, 10, "30 x 10"},
		{4, 48, 24, "48 x 24"},
		{5, 48, 16, "48 x 16"},
	} {
		m := newModel()
		m.scene = tc.scene
		if m.Init() != nil || m.View() != "" {
			t.Fatalf("scene %d started before the terminal size was known", tc.scene)
		}
		for _, size := range []tea.WindowSizeMsg{
			{Width: 1, Height: 1},
			{Width: tc.cols - 1, Height: tc.rows},
			{Width: tc.cols, Height: tc.rows - 1},
		} {
			if _, cmd := m.Update(size); cmd != nil {
				t.Fatalf("scene %d scheduled below minimum size: %v", tc.scene, size)
			}
			view := m.View()
			if strings.Contains(view, "\n") || lipgloss.Width(view) > size.Width ||
				(size.Width > 16 && !strings.Contains(view, tc.sizeHint)) {
				t.Fatalf("scene %d invalid resize hint at %v: %q", tc.scene, size, view)
			}
		}

		full := tea.WindowSizeMsg{Width: tc.cols, Height: tc.rows}
		if _, cmd := m.Update(full); cmd == nil {
			t.Fatalf("scene %d did not start at its minimum size", tc.scene)
		}
		at := m.last.Add(frameInterval)
		m.Update(tea.WindowSizeMsg{Width: tc.cols, Height: tc.rows - 1})
		if _, cmd := m.Update(tickMsg(at)); cmd != nil || m.phase != 0 {
			t.Fatalf("scene %d advanced while hidden", tc.scene)
		}
		if _, cmd := m.Update(full); cmd == nil {
			t.Fatalf("scene %d did not resume when drawn again", tc.scene)
		}
	}
}

func TestDecorativeMotionPausesAndResumes(t *testing.T) {
	for _, key := range []tea.KeyMsg{{Type: tea.KeySpace}, {Type: tea.KeyRunes, Runes: []rune{'r'}}} {
		m := newModel()
		m.Update(tea.WindowSizeMsg{Width: 80, Height: 30})
		at := m.last.Add(frameInterval)
		m.Update(key)
		if _, cmd := m.Update(tickMsg(at)); cmd != nil || m.phase != 0 {
			t.Fatalf("%q did not freeze decorative motion", key.String())
		}
		if _, cmd := m.Update(key); cmd == nil {
			t.Fatalf("%q did not resume decorative motion", key.String())
		}
		if _, cmd := m.Update(tickMsg(m.last.Add(frameInterval))); cmd == nil || m.phase <= 0 {
			t.Fatalf("%q resumed without advancing the scene", key.String())
		}
	}
}

func TestSpringStopsSchedulingWhenSettled(t *testing.T) {
	m := newModel()
	m.scene = 2
	if _, cmd := m.Update(tea.WindowSizeMsg{Width: 80, Height: 30}); cmd != nil {
		t.Fatal("idle spring requested a frame")
	}
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRight}); cmd == nil {
		t.Fatal("retargeted spring did not start")
	}
	at := m.last
	for range int(3 * time.Second / frameInterval) {
		at = at.Add(frameInterval)
		if _, cmd := m.Update(tickMsg(at)); cmd == nil {
			if m.spring.Value != .85 || m.transition.Value != .85 {
				t.Fatal("spring stopped before showing the final values")
			}
			return
		}
	}
	t.Fatal("settled spring kept requesting frames")
}
